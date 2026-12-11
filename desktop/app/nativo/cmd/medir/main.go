// medir corre el motor nativo de la app (MediaPipe Hands + Pose espaciada con
// la búsqueda de la segunda mano) sin ventana, sobre un clip en bucle a 30 fps
// o la cámara, y dice CPU (este proceso + ffmpeg, % de un núcleo), fps,
// inferencia y sockets abiertos. Es lo que hace `./dev app medir`.
//
//	medir [-clip prototipos/nativo/clips/mano-siempre.mkv] [-segundos 45] [-pose-cada 6] [-manos busca|dos]
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/Rafael088/lazul/desktop/app/nativo"
)

func cpuSeg(pid int) float64 {
	if pid <= 0 {
		return 0
	}
	b, err := os.ReadFile(fmt.Sprintf("/proc/%d/stat", pid))
	if err != nil {
		return 0
	}
	s := string(b)
	campos := strings.Fields(s[strings.LastIndexByte(s, ')')+1:])
	if len(campos) < 13 {
		return 0
	}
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

func redondear(x float64) float64 { return float64(int(x*10+0.5)) / 10 }

func main() {
	clip := flag.String("clip", "", "clip en bucle a 30 fps (vacío: la cámara)")
	dispositivo := flag.String("dispositivo", "/dev/video0", "cámara si no hay -clip")
	seg := flag.Float64("segundos", 45, "segundos medidos")
	calentar := flag.Float64("calentar", 5, "segundos antes de medir")
	poseCada := flag.Int("pose-cada", 0, "cada cuántos cuadros corre Pose (0: el de la app)")
	manos := flag.String("manos", nativo.ManosBusca, "busca | dos")
	hilos := flag.Int("hilos", 0, "cpu_num_threads de MediaPipe (0: el suyo)")
	presupuesto := flag.Float64("presupuesto", nativo.PresupuestoPorDefecto, "CPU media del proceso en núcleos; si se pasa, salta cuadros hasta 15/s (0: sin tope)")
	vendor := flag.String("vendor", "desktop/app/frontend/vendor", "carpeta de los modelos")
	flag.Parse()

	lib, err := nativo.Buscar()
	if err != nil {
		if r, e := filepath.Abs("desktop/app/lib/" + nativo.NombreBiblioteca); e == nil {
			if _, e := os.Stat(r); e == nil {
				lib, err = r, nil
			}
		}
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	mano, err1 := os.ReadFile(filepath.Join(*vendor, "hand_landmarker.task"))
	pose, err2 := os.ReadFile(filepath.Join(*vendor, "pose_landmarker_lite.task"))
	if err1 != nil || err2 != nil {
		fmt.Fprintln(os.Stderr, "faltan los modelos (desktop/app/traer-assets.sh)")
		os.Exit(1)
	}

	var mu sync.Mutex
	midiendo := false
	cuadros, conMano, poses, busquedas, manosSuma, saltados := 0, 0, 0, 0, 0, 0
	var manoMs, poseMs []float64
	m, err := nativo.Nuevo(nativo.Opciones{Biblioteca: lib, ModeloMano: mano, ModeloPose: pose, Manos: *manos,
		PoseCada: *poseCada, Hilos: *hilos, Presupuesto: *presupuesto, Dispositivo: *dispositivo, Clip: *clip,
		AlError: func(s string) { fmt.Fprintln(os.Stderr, "error:", s) },
		AlCuadro: func(c nativo.Cuadro) {
			mu.Lock()
			defer mu.Unlock()
			if !midiendo {
				return
			}
			cuadros++
			manosSuma += len(c.Manos)
			if len(c.Manos) > 0 {
				conMano++
			}
			manoMs = append(manoMs, c.ManoMs)
			if c.PoseMs > 0 {
				poses++
				poseMs = append(poseMs, c.PoseMs)
			}
			busquedas += c.Busquedas
			saltados += c.Saltados
		}})
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	pid := os.Getpid()
	if err := m.Encender(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	time.Sleep(time.Duration(*calentar * float64(time.Second)))
	ff := m.PID()
	mu.Lock()
	midiendo = true
	mu.Unlock()
	cpu0, t0 := cpuSeg(pid)+cpuSeg(ff), time.Now()
	socketsMax := 0
	for fin := t0.Add(time.Duration(*seg * float64(time.Second))); time.Now().Before(fin); {
		time.Sleep(200 * time.Millisecond)
		// Sockets de red: este proceso no tiene ninguno propio, así que
		// cualquiera es del motor (la telemetría de libmediapipe).
		socketsMax = max(socketsMax, nativo.Sockets(pid), nativo.Sockets(ff))
	}
	cpu1, pared := cpuSeg(pid)+cpuSeg(m.PID()), time.Since(t0).Seconds()
	// libmediapipe manda su telemetría al cerrar los detectores: también se
	// mira mientras cierra y 2 s después.
	cerrado := make(chan struct{})
	go func() { m.Cerrar(); close(cerrado) }()
	for fin := time.Now().Add(2 * time.Second); time.Now().Before(fin); time.Sleep(20 * time.Millisecond) {
		socketsMax = max(socketsMax, nativo.Sockets(pid))
	}
	<-cerrado
	mu.Lock()
	midiendo = false
	media := func(xs []float64) float64 {
		s := 0.0
		for _, x := range xs {
			s += x
		}
		if len(xs) == 0 {
			return 0
		}
		return s / float64(len(xs))
	}
	res := map[string]any{
		"tipo": "rendimiento", "motor": "nativo",
		"clip":     filepath.Base(*clip),
		"segundos": redondear(pared),
		"cpu_core": redondear((cpu1 - cpu0) / pared * 100),
		"fps":      redondear(float64(cuadros) / pared),
		"cuadros":  cuadros, "con_mano": conMano,
		"manos_media": float64(int(float64(manosSuma)/float64(max(cuadros, 1))*100)) / 100,
		"mano_ms":     redondear(media(manoMs)), "mano_ms_p50": redondear(percentil(manoMs, .5)), "mano_ms_p95": redondear(percentil(manoMs, .95)),
		"pose_ms": redondear(media(poseMs)), "pose_cada": redondear(float64(cuadros) / float64(max(poses, 1))),
		"modo_manos": *manos, "busquedas": busquedas, "sockets": socketsMax,
		"presupuesto": *presupuesto, "saltados": saltados,
	}
	mu.Unlock()
	j, _ := json.Marshal(res)
	fmt.Println(string(j))
	if socketsMax > 0 {
		fmt.Fprintln(os.Stderr, "FALLA: el motor abrió sockets")
		os.Exit(1)
	}
}
