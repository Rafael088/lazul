//go:build linux && cgo

package nativo

// libmediapipe se carga con dlopen al arrancar, no se enlaza: así la app (y la
// CI) compila sin la librería, que no se versiona, y si falta se vuelve a la
// webview. Las funciones se buscan con dlsym y se llaman por punteros.

/*
#cgo LDFLAGS: -ldl
#define _GNU_SOURCE
#include <dlfcn.h>
#include <link.h>
#include <netdb.h>
#include <stdint.h>
#include <stdlib.h>
#include <string.h>
#include <sys/mman.h>
#include <unistd.h>
#include "mp.h"

// Telemetría: libmediapipe trae un cliente HTTP (curl dentro de la librería)
// que al cerrar los detectores manda estadísticas de uso a
// https://play.googleapis.com/log (visto el 08-dic: 3-5 conexiones TCP a
// 172.217.x.x:443). Lazul promete que nada sale del equipo, así que se le
// corta el nombre: la única función de red que la librería pide a libc es
// getaddrinfo, y en su tabla GOT se cambia por una que siempre falla. Solo
// afecta a libmediapipe: el resto del proceso resuelve como siempre.
static int mp_sin_dns(const char* n, const char* s, const struct addrinfo* h, struct addrinfo** r) {
	(void)n; (void)s; (void)h;
	if (r) *r = NULL;
	return EAI_FAIL;
}

struct mp_relro { uintptr_t base, ini, fin; };

static int mp_buscar_relro(struct dl_phdr_info* info, size_t tam, void* datos) {
	(void)tam;
	struct mp_relro* r = datos;
	if ((uintptr_t)info->dlpi_addr != r->base) return 0;
	for (int i = 0; i < info->dlpi_phnum; i++) {
		if (info->dlpi_phdr[i].p_type == PT_GNU_RELRO) {
			r->ini = r->base + info->dlpi_phdr[i].p_vaddr;
			r->fin = r->ini + info->dlpi_phdr[i].p_memsz;
		}
	}
	return 1;
}

#if defined(__x86_64__)
#define MP_SLOT R_X86_64_JUMP_SLOT
#define MP_DAT R_X86_64_GLOB_DAT
#elif defined(__aarch64__)
#define MP_SLOT R_AARCH64_JUMP_SLOT
#define MP_DAT R_AARCH64_GLOB_DAT
#endif

// mp_sin_red devuelve cuántas entradas de getaddrinfo cambió (0: ninguna,
// y entonces la telemetría no queda cortada).
static int mp_sin_red(void* h) {
#if defined(MP_SLOT)
	struct link_map* lm = NULL;
	if (dlinfo(h, RTLD_DI_LINKMAP, &lm) != 0 || lm == NULL) return 0;
	uintptr_t base = lm->l_addr;
	ElfW(Sym)* sym = NULL;
	const char* str = NULL;
	ElfW(Rela)* tablas[2] = {NULL, NULL};
	size_t tams[2] = {0, 0};
	for (ElfW(Dyn)* d = lm->l_ld; d->d_tag != DT_NULL; d++) {
		// glibc ya suma la base a estos punteros en casi todas las
		// arquitecturas; si no, se suma aquí.
		uintptr_t p = d->d_un.d_ptr;
		if (p < base) p += base;
		switch (d->d_tag) {
		case DT_SYMTAB: sym = (ElfW(Sym)*)p; break;
		case DT_STRTAB: str = (const char*)p; break;
		case DT_JMPREL: tablas[0] = (ElfW(Rela)*)p; break;
		case DT_PLTRELSZ: tams[0] = d->d_un.d_val; break;
		case DT_RELA: tablas[1] = (ElfW(Rela)*)p; break;
		case DT_RELASZ: tams[1] = d->d_un.d_val; break;
		}
	}
	if (sym == NULL || str == NULL) return 0;
	struct mp_relro relro = {base, 0, 0};
	dl_iterate_phdr(mp_buscar_relro, &relro);
	long pagina = sysconf(_SC_PAGESIZE);
	int n = 0;
	for (int t = 0; t < 2; t++) {
		if (tablas[t] == NULL) continue;
		for (size_t i = 0; i < tams[t] / sizeof(ElfW(Rela)); i++) {
			ElfW(Rela)* r = &tablas[t][i];
			unsigned tipo = ELF64_R_TYPE(r->r_info);
			if (tipo != MP_SLOT && tipo != MP_DAT) continue;
			if (strcmp(str + sym[ELF64_R_SYM(r->r_info)].st_name, "getaddrinfo") != 0) continue;
			uintptr_t dir = base + r->r_offset;
			void* ini = (void*)(dir & ~(uintptr_t)(pagina - 1));
			if (mprotect(ini, (size_t)pagina, PROT_READ | PROT_WRITE) != 0) return 0;
			*(void**)dir = (void*)mp_sin_dns;
			if (dir >= relro.ini && dir < relro.fin) mprotect(ini, (size_t)pagina, PROT_READ);
			n++;
		}
	}
	return n;
#else
	(void)h;
	return 0;
#endif
}

static void* mp_lib;
static int (*f_img_crear)(int, int, int, const uint8_t*, int, void**, char**);
static void (*f_img_liberar)(void*);
static void (*f_err_liberar)(char*);
static int (*f_mano_crear)(MpHandLandmarkerOptions*, void**, char**);
static int (*f_mano_video)(void*, void*, void*, int64_t, MpHandLandmarkerResult*, char**);
static int (*f_mano_imagen)(void*, void*, void*, MpHandLandmarkerResult*, char**);
static void (*f_mano_soltar)(MpHandLandmarkerResult*);
static int (*f_mano_cerrar)(void*, char**);
static int (*f_pose_crear)(MpPoseLandmarkerOptions*, void**, char**);
static int (*f_pose_video)(void*, void*, void*, int64_t, MpPoseLandmarkerResult*, char**);
static void (*f_pose_soltar)(MpPoseLandmarkerResult*);
static int (*f_pose_cerrar)(void*, char**);

#define BUSCAR(v, n) do { *(void**)(&v) = dlsym(h, n); if (!v) { dlclose(h); return "falta el símbolo " n; } } while (0)

static const char* mp_cargar(const char* ruta) {
	if (mp_lib) return NULL;
	void* h = dlopen(ruta, RTLD_NOW | RTLD_LOCAL);
	if (!h) return dlerror();
	// Sin cortar la telemetría no se usa: mejor la webview que mandar nada fuera.
	if (mp_sin_red(h) == 0) { dlclose(h); return "no se pudo cortar su telemetría (getaddrinfo)"; }
	BUSCAR(f_img_crear, "MpImageCreateFromUint8Data");
	BUSCAR(f_img_liberar, "MpImageFree");
	BUSCAR(f_err_liberar, "MpErrorFree");
	BUSCAR(f_mano_crear, "MpHandLandmarkerCreate");
	BUSCAR(f_mano_video, "MpHandLandmarkerDetectForVideo");
	BUSCAR(f_mano_imagen, "MpHandLandmarkerDetectImage");
	BUSCAR(f_mano_soltar, "MpHandLandmarkerCloseResult");
	BUSCAR(f_mano_cerrar, "MpHandLandmarkerClose");
	BUSCAR(f_pose_crear, "MpPoseLandmarkerCreate");
	BUSCAR(f_pose_video, "MpPoseLandmarkerDetectForVideo");
	BUSCAR(f_pose_soltar, "MpPoseLandmarkerCloseResult");
	BUSCAR(f_pose_cerrar, "MpPoseLandmarkerClose");
	mp_lib = h;
	return NULL;
}

static void mp_err_liberar(char* e) { if (e) f_err_liberar(e); }
static int mp_img_crear(int w, int h, const uint8_t* d, int n, void** o, char** e) { return f_img_crear(MP_SRGB, w, h, d, n, o, e); }
static void mp_img_liberar(void* i) { f_img_liberar(i); }
static int mp_mano_crear(MpHandLandmarkerOptions* o, void** h, char** e) { return f_mano_crear(o, h, e); }
static int mp_mano_video(void* h, void* i, int64_t ts, MpHandLandmarkerResult* r, char** e) { return f_mano_video(h, i, NULL, ts, r, e); }
static int mp_mano_imagen(void* h, void* i, MpHandLandmarkerResult* r, char** e) { return f_mano_imagen(h, i, NULL, r, e); }
static void mp_mano_soltar(MpHandLandmarkerResult* r) { f_mano_soltar(r); }
static int mp_mano_cerrar(void* h, char** e) { return f_mano_cerrar(h, e); }
static int mp_pose_crear(MpPoseLandmarkerOptions* o, void** h, char** e) { return f_pose_crear(o, h, e); }
static int mp_pose_video(void* h, void* i, int64_t ts, MpPoseLandmarkerResult* r, char** e) { return f_pose_video(h, i, NULL, ts, r, e); }
static void mp_pose_soltar(MpPoseLandmarkerResult* r) { f_pose_soltar(r); }
static int mp_pose_cerrar(void* h, char** e) { return f_pose_cerrar(h, e); }
*/
import "C"

import (
	"errors"
	"fmt"
	"sync"
	"unsafe"

	"github.com/Rafael088/lazul/gestures"
)

var muCarga sync.Mutex

func cargar(ruta string) error {
	muCarga.Lock()
	defer muCarga.Unlock()
	cr := C.CString(ruta)
	defer C.free(unsafe.Pointer(cr))
	if e := C.mp_cargar(cr); e != nil {
		return fmt.Errorf("libmediapipe: %s", C.GoString(e))
	}
	return nil
}

func errorMP(que string, e *C.char) error {
	if e == nil {
		return fmt.Errorf("%s: falló sin mensaje", que)
	}
	defer C.mp_err_liberar(e)
	return fmt.Errorf("%s: %s", que, C.GoString(e))
}

// detector es un Hand o Pose Landmarker con su modelo en memoria de C.
type detector struct {
	h      unsafe.Pointer
	modelo unsafe.Pointer
	ultimo int64 // último ts en VIDEO: tiene que crecer siempre
}

func baseOpciones(modelo unsafe.Pointer, n int, hilos int) C.MpBaseOptions {
	var b C.MpBaseOptions
	b.model_asset_buffer = (*C.char)(modelo)
	b.model_asset_buffer_count = C.uint(n)
	b.delegate = 1 // CPU: el paquete de PyPI y el equipo sin NVIDIA (dec-st4s)
	b.cpu_num_threads = C.int(hilos)
	return b
}

func nuevaMano(modelo []byte, modo, manos, hilos int) (*detector, error) {
	d := &detector{modelo: C.CBytes(modelo), ultimo: -1}
	var o C.MpHandLandmarkerOptions
	o.base_options = baseOpciones(d.modelo, len(modelo), hilos)
	o.running_mode = C.int(modo)
	o.num_hands = C.int(manos)
	o.min_hand_detection_confidence = 0.5
	o.min_hand_presence_confidence = 0.5
	o.min_tracking_confidence = 0.5
	var e *C.char
	if C.mp_mano_crear(&o, &d.h, &e) != 0 {
		C.free(d.modelo)
		return nil, errorMP("crear Hand Landmarker", e)
	}
	return d, nil
}

func nuevaPose(modelo []byte, hilos int) (*detector, error) {
	d := &detector{modelo: C.CBytes(modelo), ultimo: -1}
	var o C.MpPoseLandmarkerOptions
	o.base_options = baseOpciones(d.modelo, len(modelo), hilos)
	o.running_mode = C.MP_VIDEO
	o.num_poses = 1
	o.min_pose_detection_confidence = 0.5
	o.min_pose_presence_confidence = 0.5
	o.min_tracking_confidence = 0.5
	var e *C.char
	if C.mp_pose_crear(&o, &d.h, &e) != 0 {
		C.free(d.modelo)
		return nil, errorMP("crear Pose Landmarker", e)
	}
	return d, nil
}

func (d *detector) ts(t int64) C.int64_t {
	if t <= d.ultimo {
		t = d.ultimo + 1
	}
	d.ultimo = t
	return C.int64_t(t)
}

func manosDe(r *C.MpHandLandmarkerResult) []gestures.Mano {
	n := int(r.hand_landmarks_count)
	if n == 0 || r.hand_landmarks == nil {
		return nil
	}
	lms := unsafe.Slice(r.hand_landmarks, n)
	var lados []C.MpCategories
	if r.handedness != nil {
		lados = unsafe.Slice(r.handedness, int(r.handedness_count))
	}
	manos := make([]gestures.Mano, 0, n)
	for i := range lms {
		if int(lms[i].landmarks_count) != gestures.NumPuntos {
			continue
		}
		var m gestures.Mano
		for j, p := range unsafe.Slice(lms[i].landmarks, gestures.NumPuntos) {
			m.Puntos[j] = gestures.Punto{X: float32(p.x), Y: float32(p.y), Z: float32(p.z)}
		}
		if i < len(lados) && lados[i].categories_count > 0 && lados[i].categories != nil {
			c := unsafe.Slice(lados[i].categories, int(lados[i].categories_count))[0]
			m.Derecha = c.category_name != nil && C.GoString(c.category_name) == "Right"
		}
		manos = append(manos, m)
	}
	return manos
}

// modelosMP son los detectores de un motor sobre la imagen del cuadro actual.
type modelosMP struct {
	una, dos, busca, pose *detector
	rgb                   unsafe.Pointer // cuadro en memoria de C (Ancho×Alto×3)
	img                   unsafe.Pointer // MpImage del cuadro actual
}

func abrirModelos(o opcionesModelos) (modelos, error) {
	if err := cargar(o.biblioteca); err != nil {
		return nil, err
	}
	m := &modelosMP{rgb: C.malloc(C.size_t(Ancho * Alto * 3))}
	var err error
	if m.dos, err = nuevaMano(o.mano, C.MP_VIDEO, 2, o.hilos); err == nil && !o.soloDos {
		if m.una, err = nuevaMano(o.mano, C.MP_VIDEO, 1, o.hilos); err == nil {
			m.busca, err = nuevaMano(o.mano, C.MP_IMAGEN, 2, o.hilos)
		}
	}
	if err == nil {
		m.pose, err = nuevaPose(o.pose, o.hilos)
	}
	if err != nil {
		m.cerrar()
		return nil, err
	}
	return m, nil
}

func (m *modelosMP) imagen(rgb []byte) error {
	if len(rgb) != Ancho*Alto*3 {
		return fmt.Errorf("cuadro de %d bytes, quería %d", len(rgb), Ancho*Alto*3)
	}
	if m.img != nil {
		C.mp_img_liberar(m.img)
		m.img = nil
	}
	copy(unsafe.Slice((*byte)(m.rgb), len(rgb)), rgb)
	var e *C.char
	if C.mp_img_crear(Ancho, Alto, (*C.uint8_t)(m.rgb), C.int(len(rgb)), &m.img, &e) != 0 {
		m.img = nil
		return errorMP("imagen", e)
	}
	return nil
}

var errSinImagen = errors.New("no hay imagen")

func (m *modelosMP) manoVideo(d *detector, ts int64) ([]gestures.Mano, error) {
	if m.img == nil {
		return nil, errSinImagen
	}
	var r C.MpHandLandmarkerResult
	var e *C.char
	if C.mp_mano_video(d.h, m.img, d.ts(ts), &r, &e) != 0 {
		return nil, errorMP("Hand Landmarker", e)
	}
	defer C.mp_mano_soltar(&r)
	return manosDe(&r), nil
}

func (m *modelosMP) manosUna(ts int64) ([]gestures.Mano, error) { return m.manoVideo(m.una, ts) }
func (m *modelosMP) manosDos(ts int64) ([]gestures.Mano, error) { return m.manoVideo(m.dos, ts) }

func (m *modelosMP) manosBusca() ([]gestures.Mano, error) {
	if m.img == nil {
		return nil, errSinImagen
	}
	var r C.MpHandLandmarkerResult
	var e *C.char
	if C.mp_mano_imagen(m.busca.h, m.img, &r, &e) != 0 {
		return nil, errorMP("Hand Landmarker (búsqueda)", e)
	}
	defer C.mp_mano_soltar(&r)
	return manosDe(&r), nil
}

func (m *modelosMP) cuerpo(ts int64) (*gestures.Cuerpo, error) {
	if m.img == nil {
		return nil, errSinImagen
	}
	var r C.MpPoseLandmarkerResult
	var e *C.char
	if C.mp_pose_video(m.pose.h, m.img, m.pose.ts(ts), &r, &e) != 0 {
		return nil, errorMP("Pose Landmarker", e)
	}
	defer C.mp_pose_soltar(&r)
	if r.pose_landmarks_count == 0 || r.pose_landmarks == nil {
		return nil, nil
	}
	lm := unsafe.Slice(r.pose_landmarks, int(r.pose_landmarks_count))[0]
	if int(lm.landmarks_count) != gestures.NumPuntosCuerpo {
		return nil, nil
	}
	c := &gestures.Cuerpo{}
	for i, p := range unsafe.Slice(lm.landmarks, gestures.NumPuntosCuerpo) {
		v := float32(1)
		if p.has_visibility {
			v = float32(p.visibility)
		}
		c.Puntos[i] = gestures.PuntoCuerpo{X: float32(p.x), Y: float32(p.y), Z: float32(p.z), Visibilidad: v}
	}
	return c, nil
}

func (m *modelosMP) cerrar() {
	for _, d := range []*detector{m.una, m.dos, m.busca} {
		if d != nil {
			var e *C.char
			if C.mp_mano_cerrar(d.h, &e) != 0 {
				C.mp_err_liberar(e)
			}
			C.free(d.modelo)
		}
	}
	if m.pose != nil {
		var e *C.char
		if C.mp_pose_cerrar(m.pose.h, &e) != 0 {
			C.mp_err_liberar(e)
		}
		C.free(m.pose.modelo)
	}
	m.una, m.dos, m.busca, m.pose = nil, nil, nil, nil
	if m.img != nil {
		C.mp_img_liberar(m.img)
		m.img = nil
	}
	if m.rgb != nil {
		C.free(m.rgb)
		m.rgb = nil
	}
}
