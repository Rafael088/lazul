//go:build linux && cgo

package nativo

// libmediapipe se carga con dlopen al arrancar, no se enlaza: así la app (y la
// CI) compila sin la librería, que no se versiona, y si falta se vuelve a la
// webview. Las funciones se buscan con dlsym y se llaman por punteros.

/*
#cgo LDFLAGS: -ldl
#include <dlfcn.h>
#include <stdlib.h>
#include "mp.h"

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
