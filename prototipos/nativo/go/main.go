// Prototipo: MediaPipe Hands en Go, sin webview, llamando a libmediapipe (API en C).
// Mide CPU (este proceso + ffmpeg) y fps con la webcam, como el banco web de prototipos/camara.
//
//	go build -o medir . && ./medir -segundos 60 -hilos 0 -xnnpack=false
package main

/*
#cgo CFLAGS: -I${SRCDIR}
#cgo LDFLAGS: -L${SRCDIR}/lib -lmediapipe -Wl,-rpath,${SRCDIR}/lib
#include <stdlib.h>
#include "mp.h"
void MpErrorFree(char* err);
*/
import "C"

import (
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"
	"unsafe"
)

const ancho, alto = 640, 480

func errorC(e *C.char) error {
	if e == nil {
		return fmt.Errorf("falló sin mensaje")
	}
	defer C.MpErrorFree(e)
	return fmt.Errorf("%s", C.GoString(e))
}

type Mano struct{ h unsafe.Pointer }

func NuevaMano(modelo string, manos, hilos int, xnnpack bool) (*Mano, error) {
	var o C.MpHandLandmarkerOptions
	ruta := C.CString(modelo)
	defer C.free(unsafe.Pointer(ruta))
	o.base_options.model_asset_path = ruta
	o.base_options.delegate = 1
	o.base_options.cpu_num_threads = C.int(hilos)
	o.base_options.cpu_use_xnnpack = C.bool(xnnpack)
	o.running_mode = 2
	o.num_hands = C.int(manos)
	o.min_hand_detection_confidence = 0.5
	o.min_hand_presence_confidence = 0.5
	o.min_tracking_confidence = 0.5
	var h unsafe.Pointer
	var e *C.char
	if C.MpHandLandmarkerCreate(&o, &h, &e) != 0 {
		return nil, errorC(e)
	}
	return &Mano{h}, nil
}

// Detectar devuelve cuántas manos vio y la punta del índice de la primera (x, y normalizados).
func (m *Mano) Detectar(rgb []byte, ts int64) (int, [2]float32, error) {
	var img unsafe.Pointer
	var e *C.char
	if C.MpImageCreateFromUint8Data(1, ancho, alto, (*C.uint8_t)(unsafe.Pointer(&rgb[0])), C.int(len(rgb)), &img, &e) != 0 {
		return 0, [2]float32{}, errorC(e)
	}
	defer C.MpImageFree(img)
	var r C.MpHandLandmarkerResult
	if C.MpHandLandmarkerDetectForVideo(m.h, img, nil, C.int64_t(ts), &r, &e) != 0 {
		return 0, [2]float32{}, errorC(e)
	}
	defer C.MpHandLandmarkerCloseResult(&r)
	n := int(r.hand_landmarks_count)
	var punta [2]float32
	if n > 0 {
		manos := unsafe.Slice(r.hand_landmarks, n)
		if manos[0].landmarks_count > 8 {
			p := unsafe.Slice(manos[0].landmarks, manos[0].landmarks_count)[8]
			punta = [2]float32{float32(p.x), float32(p.y)}
		}
	}
	return n, punta, nil
}

func cpuSeg(pid int) float64 {
	b, err := os.ReadFile(fmt.Sprintf("/proc/%d/stat", pid))
	if err != nil {
		return 0
	}
	s := string(b)
	campos := strings.Fields(s[strings.LastIndexByte(s, ')')+1:])
	u, _ := strconv.ParseFloat(campos[11], 64)
	k, _ := strconv.ParseFloat(campos[12], 64)
	return (u + k) / 100 // SC_CLK_TCK = 100 en Linux
}

func percentil(xs []float64, p float64) float64 {
	if len(xs) == 0 {
		return 0
	}
	c := append([]float64(nil), xs...)
	sort.Float64s(c)
	return c[min(len(c)-1, int(float64(len(c))*p))]
}

func main() {
	seg := flag.Float64("segundos", 60, "segundos medidos")
	calentar := flag.Float64("calentar", 5, "segundos antes de medir")
	manos := flag.Int("manos", 1, "num_hands")
	hilos := flag.Int("hilos", 0, "cpu_num_threads (0 = por defecto)")
	xnn := flag.Bool("xnnpack", false, "cpu_use_xnnpack")
	disp := flag.String("dispositivo", "/dev/video0", "")
	archivo := flag.String("archivo", "", "clip MJPEG grabado (se reproduce a 30 fps en bucle) en vez de la cámara")
	salida := flag.String("salida", "", "JSON de resultado")
	flag.Parse()

	exe, _ := os.Executable()
	modelo := filepath.Join(filepath.Dir(exe), "..", "..", "..", "desktop", "app", "frontend", "vendor", "hand_landmarker.task")
	m, err := NuevaMano(modelo, *manos, *hilos, *xnn)
	if err != nil {
		fmt.Fprintln(os.Stderr, "crear:", err)
		os.Exit(1)
	}
	entrada := []string{"-f", "v4l2", "-input_format", "mjpeg", "-video_size", fmt.Sprintf("%dx%d", ancho, alto), "-framerate", "30", "-i", *disp}
	if *archivo != "" {
		entrada = []string{"-re", "-stream_loop", "-1", "-i", *archivo}
	} else {
		_ = exec.Command("v4l2-ctl", "-d", *disp, "-c", "exposure_dynamic_framerate=0").Run()
	}
	args := append([]string{"-hide_banner", "-loglevel", "error"}, entrada...)
	ff := exec.Command("ffmpeg", append(args, "-pix_fmt", "rgb24", "-f", "rawvideo", "-")...)
	ff.Stderr = os.Stderr
	out, _ := ff.StdoutPipe()
	if err := ff.Start(); err != nil {
		fmt.Fprintln(os.Stderr, "ffmpeg:", err)
		os.Exit(1)
	}
	defer ff.Process.Kill()

	buf := make([]byte, ancho*alto*3)
	ini := time.Now()
	desde := ini.Add(time.Duration(*calentar * float64(time.Second)))
	hasta := desde.Add(time.Duration(*seg * float64(time.Second)))
	var cpu0 float64
	var t0 time.Time
	midiendo := false
	cuadros, conMano := 0, 0
	var ms []float64
	for {
		if _, err := io.ReadFull(out, buf); err != nil {
			fmt.Fprintln(os.Stderr, "lectura:", err)
			break
		}
		ahora := time.Now()
		if !midiendo && ahora.After(desde) {
			midiendo, t0 = true, ahora
			cpu0 = cpuSeg(os.Getpid()) + cpuSeg(ff.Process.Pid)
		}
		if ahora.After(hasta) {
			break
		}
		t := time.Now()
		n, _, err := m.Detectar(buf, ahora.Sub(ini).Milliseconds())
		if err != nil {
			fmt.Fprintln(os.Stderr, "detectar:", err)
			os.Exit(1)
		}
		if midiendo {
			cuadros++
			ms = append(ms, float64(time.Since(t).Microseconds())/1000)
			if n > 0 {
				conMano++
			}
		}
	}
	pared := time.Since(t0).Seconds()
	cpu := (cpuSeg(os.Getpid()) + cpuSeg(ff.Process.Pid) - cpu0) / pared * 100
	media := 0.0
	for _, v := range ms {
		media += v
	}
	if len(ms) > 0 {
		media /= float64(len(ms))
	}
	res := map[string]any{
		"config":           map[string]any{"segundos": *seg, "manos": *manos, "hilos": *hilos, "xnnpack": *xnn, "archivo": filepath.Base(*archivo)},
		"fecha":            time.Now().Format(time.RFC3339),
		"cpu_pct_nucleo":   float64(int(cpu*10)) / 10,
		"fps":              float64(int(float64(cuadros)/pared*100)) / 100,
		"cuadros":          cuadros,
		"cuadros_con_mano": conMano,
		"mano_ms":          map[string]float64{"media": media, "p50": percentil(ms, .5), "p95": percentil(ms, .95)},
	}
	j, _ := json.Marshal(res)
	fmt.Println(string(j))
	if *salida != "" {
		_ = os.MkdirAll(filepath.Dir(*salida), 0o755)
		_ = os.WriteFile(*salida, j, 0o644)
	}
}
