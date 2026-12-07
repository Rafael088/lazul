//go:build linux && cgo

package nativo

// Con la librería de verdad (si está: desktop/app/traer-mediapipe.sh). Corre
// dentro de ./dev check; sin la librería o sin los modelos se omite.

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"
)

func bibliotecaDePrueba(t *testing.T) string {
	t.Helper()
	if r := os.Getenv("LAZUL_MEDIAPIPE"); r != "" {
		return r
	}
	r, _ := filepath.Abs(filepath.Join("..", "lib", NombreBiblioteca))
	if _, err := os.Stat(r); err != nil {
		t.Skip("sin libmediapipe (desktop/app/traer-mediapipe.sh)")
	}
	return r
}

func modelosDePrueba(t *testing.T) (mano, pose []byte) {
	t.Helper()
	vendor := filepath.Join("..", "frontend", "vendor")
	mano, err1 := os.ReadFile(filepath.Join(vendor, "hand_landmarker.task"))
	pose, err2 := os.ReadFile(filepath.Join(vendor, "pose_landmarker_lite.task"))
	if err1 != nil || err2 != nil {
		t.Skip("sin los modelos (desktop/app/traer-assets.sh)")
	}
	return mano, pose
}

// cuadrosDelClip: los primeros n cuadros de prototipos/nativo/clips/mano-siempre.mkv
// (no se versiona: mano en todos los cuadros). nil si no está.
func cuadrosDelClip(t *testing.T, n int) [][]byte {
	t.Helper()
	clip := filepath.Join("..", "..", "..", "prototipos", "nativo", "clips", "mano-siempre.mkv")
	if _, err := os.Stat(clip); err != nil {
		return nil
	}
	if _, err := exec.LookPath("ffmpeg"); err != nil {
		return nil
	}
	out, err := exec.Command("ffmpeg", "-hide_banner", "-loglevel", "error", "-nostdin", "-i", clip, "-frames:v", strconv.Itoa(n),
		"-s", "640x480", "-pix_fmt", "rgb24", "-f", "rawvideo", "-").Output()
	if err != nil {
		t.Fatalf("ffmpeg: %v", err)
	}
	var cs [][]byte
	for tam := Ancho * Alto * 3; len(out) >= tam; out = out[tam:] {
		cs = append(cs, out[:tam])
	}
	return cs
}

// El video y los puntos nunca salen del equipo: libmediapipe trae la URL de
// telemetría play.googleapis.com/log y no puede abrir ni un socket.
func TestMediaPipeNativoSinRed(t *testing.T) {
	lib := bibliotecaDePrueba(t)
	mano, pose := modelosDePrueba(t)
	pid := os.Getpid()
	antes := Sockets(pid)
	if antes < 0 {
		t.Fatal("no se pudo leer /proc/self/fd")
	}
	m, err := abrirModelos(opcionesModelos{biblioteca: lib, mano: mano, pose: pose})
	if err != nil {
		t.Fatal(err)
	}
	defer m.cerrar()
	p := nuevoProcesador(m, false, 0)
	cuadros := cuadrosDelClip(t, 90)
	clip := len(cuadros) > 0
	if !clip {
		gris := bytes.Repeat([]byte{90}, Ancho*Alto*3)
		for range 60 {
			cuadros = append(cuadros, gris)
		}
	}
	conMano, poses := 0, 0
	for i, rgb := range cuadros {
		c, err := p.paso(rgb, int64(i*33))
		if err != nil {
			t.Fatalf("cuadro %d: %v", i, err)
		}
		if len(c.Manos) > 0 {
			conMano++
		}
		if c.PoseMs > 0 {
			poses++
		}
		if s := Sockets(pid); s > antes {
			t.Fatalf("cuadro %d: el proceso abrió %d socket(s)", i, s-antes)
		}
	}
	time.Sleep(time.Second)
	if s := Sockets(pid); s > antes {
		t.Fatalf("al terminar: el proceso abrió %d socket(s)", s-antes)
	}
	if clip && conMano < len(cuadros)*8/10 {
		t.Fatalf("la mano solo en %d de %d cuadros del clip (mano en todos)", conMano, len(cuadros))
	}
	t.Logf("%d cuadros (clip %v), mano en %d, Pose %d veces, sin sockets", len(cuadros), clip, conMano, poses)
}

// El motor completo sobre el clip: ffmpeg, encender, la vista, apagar y volver
// a encender sin que se mezclen los cuadros.
func TestMediaPipeNativoMotorConClip(t *testing.T) {
	lib := bibliotecaDePrueba(t)
	mano, pose := modelosDePrueba(t)
	clip, _ := filepath.Abs(filepath.Join("..", "..", "..", "prototipos", "nativo", "clips", "mano-siempre.mkv"))
	if _, err := os.Stat(clip); err != nil {
		t.Skip("sin el clip mano-siempre.mkv")
	}
	llegan := make(chan Cuadro, 1000)
	m, err := Nuevo(Opciones{Biblioteca: lib, ModeloMano: mano, ModeloPose: pose, Clip: clip,
		AlCuadro: func(c Cuadro) { llegan <- c }, AlError: func(s string) { t.Log("aviso:", s) }})
	if err != nil {
		t.Fatal(err)
	}
	defer m.Cerrar()
	esperar := func(n int) []Cuadro {
		var cs []Cuadro
		limite := time.After(15 * time.Second)
		for len(cs) < n {
			select {
			case c := <-llegan:
				cs = append(cs, c)
			case <-limite:
				t.Fatalf("solo llegaron %d cuadros de %d", len(cs), n)
			}
		}
		return cs
	}
	for vuelta := range 2 {
		if err := m.Encender(); err != nil {
			t.Fatal(err)
		}
		cs := esperar(30)
		conMano := 0
		for i, c := range cs {
			if len(c.Manos) > 0 {
				conMano++
			}
			if i > 0 && c.TMs <= cs[i-1].TMs {
				t.Fatalf("vuelta %d: el tiempo no avanza (%d → %d)", vuelta, cs[i-1].TMs, c.TMs)
			}
		}
		if conMano < 24 {
			t.Fatalf("vuelta %d: mano en %d de 30", vuelta, conMano)
		}
		rec := httptest.NewRecorder()
		m.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/camara/cuadro?despues=0", nil))
		if rec.Code != http.StatusOK || !strings.Contains(rec.Header().Get("X-Puntos"), `"manos":[{`) {
			t.Fatalf("vuelta %d: vista %d %q", vuelta, rec.Code, rec.Header().Get("X-Puntos"))
		}
		m.Apagar()
		time.Sleep(200 * time.Millisecond)
		for len(llegan) > 0 {
			<-llegan
		}
	}
	if s := Sockets(os.Getpid()); s > 0 {
		t.Fatalf("%d socket(s) abiertos", s)
	}
}
