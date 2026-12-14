// Package nativo corre MediaPipe Hands + Pose dentro del proceso de Lazul, en
// Linux (dec-st4s): en WebKitGTK la inferencia y pasar el cuadro a la página
// costaban más de un núcleo con la mano en el panel; libmediapipe (la API en C
// de MediaPipe Tasks) llamada desde Go gasta la mitad. La cámara sigue por
// ffmpeg (dec-7tgj), que ahora entrega el cuadro ya decodificado en RGB.
//
// El Motor es otra fuente de cuadros para el mismo recorrido de la app
// (filtro de torso → Pantallas → Panel → Tactil): entrega gestures.Cuadro con
// las métricas que antes mandaba la página. Sigue una mano y busca la segunda
// cada ~0,5 s (desktop.SeguirCuadro, como seguimiento.mjs) y corre Pose
// espaciada. La webview queda para el indicador y, si se abre, la vista de la
// cámara, que pide el último cuadro como JPEG por /camara/cuadro.
//
// Los cuadros solo viven en memoria. libmediapipe trae la URL de telemetría
// play.googleapis.com/log: una prueba (red_test.go) vigila que no abra sockets.
package nativo

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"image"
	"image/jpeg"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/Rafael088/lazul/desktop"
	"github.com/Rafael088/lazul/gestures"
)

// Tamaño del cuadro: la cámara se pide a 640×480, como en la webview.
const (
	Ancho   = 640
	Alto    = 480
	aspecto = float32(Ancho) / Alto
)

// PoseCadaPorDefecto: cada cuántos cuadros corre Pose. Solo confirma que hay
// una persona y dónde está su torso, que cambia despacio; entre medias se
// reutiliza la última. En CPU pesa casi como la mano (LEEME de
// prototipos/nativo), así que va más espaciada que en la webview (3).
const PoseCadaPorDefecto = 6

// Valores de Opciones.Manos (los mismos de -manos y seguimiento.mjs).
const (
	ManosBusca = "busca" // sigue una y busca la segunda cada ~0,5 s
	ManosDos   = "dos"   // siempre num_hands 2
)

// NombreBiblioteca es el archivo de libmediapipe junto al ejecutable.
const NombreBiblioteca = "libmediapipe.so"

// ErrNoDisponible: este sistema no tiene motor nativo.
var ErrNoDisponible = errors.New("MediaPipe nativo solo está en Linux con cgo")

// Buscar devuelve dónde está libmediapipe: $LAZUL_MEDIAPIPE, o junto al
// ejecutable (libmediapipe.so o lib/libmediapipe.so).
func Buscar() (string, error) {
	if r := os.Getenv("LAZUL_MEDIAPIPE"); r != "" {
		if _, err := os.Stat(r); err != nil {
			return "", fmt.Errorf("LAZUL_MEDIAPIPE: %w", err)
		}
		return r, nil
	}
	exe, err := os.Executable()
	if err != nil {
		return "", err
	}
	if e, err := filepath.EvalSymlinks(exe); err == nil {
		exe = e
	}
	dir := filepath.Dir(exe)
	for _, r := range []string{filepath.Join(dir, NombreBiblioteca), filepath.Join(dir, "lib", NombreBiblioteca)} {
		if _, err := os.Stat(r); err == nil {
			return r, nil
		}
	}
	return "", fmt.Errorf("no está %s junto al ejecutable (desktop/app/traer-mediapipe.sh la trae)", NombreBiblioteca)
}

type opcionesModelos struct {
	biblioteca string
	mano, pose []byte
	soloDos    bool
	hilos      int
}

// modelos son los detectores sobre la imagen del cuadro actual (en Linux,
// libmediapipe; en las pruebas, uno falso).
type modelos interface {
	imagen(rgb []byte) error
	manosUna(ts int64) ([]gestures.Mano, error)
	manosDos(ts int64) ([]gestures.Mano, error)
	manosBusca() ([]gestures.Mano, error)
	cuerpo(ts int64) (*gestures.Cuerpo, error)
	cerrar()
}

// Cuadro es lo que el motor entrega por cada cuadro de la cámara.
type Cuadro struct {
	gestures.Cuadro
	ManoMs    float64 // inferencia de manos en este cuadro (todos los detectores)
	PoseMs    float64 // > 0 solo si Pose corrió en este cuadro
	Busquedas int     // búsquedas de la segunda mano en este cuadro
	Saltados  int     // cuadros de la cámara saltados por el presupuesto antes de este
}

// procesador pasa un cuadro RGB por los detectores. No es seguro usarlo desde
// varias gorrutinas.
type procesador struct {
	m          modelos
	soloDos    bool
	poseCada   int
	seg        desktop.EstadoSeguimiento
	conocidas  []desktop.ManoConocida
	ultimaPose *gestures.Cuerpo
	hayPose    bool
	sinPose    int
}

func nuevoProcesador(m modelos, soloDos bool, poseCada int) *procesador {
	if poseCada < 1 {
		poseCada = PoseCadaPorDefecto
	}
	p := &procesador{m: m, soloDos: soloDos, poseCada: poseCada}
	p.reiniciar()
	return p
}

// reiniciar: al encender la cámara el seguimiento empieza de cero.
func (p *procesador) reiniciar() {
	p.seg, p.conocidas = desktop.NuevoSeguimiento(), nil
	p.ultimaPose, p.hayPose, p.sinPose = nil, false, 0
}

func msDesde(t time.Time) float64 { return float64(time.Since(t).Microseconds()) / 1000 }

func (p *procesador) paso(rgb []byte, t int64) (Cuadro, error) {
	if err := p.m.imagen(rgb); err != nil {
		return Cuadro{}, err
	}
	c := Cuadro{Cuadro: gestures.Cuadro{TMs: t, Aspecto: aspecto}}
	ini := time.Now()
	var manos []gestures.Mano
	var fallo error
	if p.soloDos {
		manos, fallo = p.m.manosDos(t)
	} else {
		correr := func(f func() ([]gestures.Mano, error)) func() []gestures.Mano {
			return func() []gestures.Mano {
				ms, err := f()
				if err != nil && fallo == nil {
					fallo = err
				}
				return ms
			}
		}
		var buscada bool
		p.seg, manos, buscada = desktop.SeguirCuadro(p.seg, float64(t), aspecto, desktop.DetectoresManos{
			Una:   correr(func() ([]gestures.Mano, error) { return p.m.manosUna(t) }),
			Dos:   correr(func() ([]gestures.Mano, error) { return p.m.manosDos(t) }),
			Busca: correr(p.m.manosBusca),
		})
		if buscada {
			c.Busquedas = 1
		}
		p.conocidas, manos = desktop.IdentificarManos(p.conocidas, manos, float64(t), aspecto)
	}
	if fallo != nil {
		return Cuadro{}, fallo
	}
	c.ManoMs = msDesde(ini)
	c.Manos = manos

	p.sinPose++
	if !p.hayPose || p.sinPose >= p.poseCada {
		ini := time.Now()
		cuerpo, err := p.m.cuerpo(t)
		if err != nil {
			return Cuadro{}, err
		}
		p.ultimaPose, p.hayPose, p.sinPose = cuerpo, true, 0
		c.PoseMs = max(msDesde(ini), 0.001)
	}
	c.Cuerpo = p.ultimaPose
	return c, nil
}

// Opciones del motor.
type Opciones struct {
	Biblioteca string // ruta de libmediapipe (ver Buscar)
	ModeloMano []byte // hand_landmarker.task
	ModeloPose []byte // pose_landmarker_lite.task
	Manos      string // ManosBusca (por defecto) o ManosDos
	PoseCada   int    // 0: PoseCadaPorDefecto
	Hilos      int    // cpu_num_threads de MediaPipe (0: el suyo)
	// Presupuesto: CPU media que puede gastar el proceso, en núcleos
	// (PresupuestoPorDefecto en la app). Si se pasa, se saltan cuadros hasta
	// un mínimo de 15/s. 0: sin tope.
	Presupuesto float64
	Dispositivo string // cámara V4L2 (por defecto /dev/video0)
	// Clip, si no está vacío, se lee en bucle a su ritmo (30 fps) en vez de la
	// cámara: sirve para medir sin nadie delante.
	Clip string
	// AlCuadro recibe cada cuadro procesado, en orden, desde una sola gorrutina.
	AlCuadro func(Cuadro)
	// AlError recibe los fallos de la cámara o de la inferencia.
	AlError func(string)
}

// Motor: ffmpeg da los cuadros, una gorrutina los pasa por MediaPipe.
type Motor struct {
	o    Opciones
	proc *procesador
	ini  time.Time

	trabajo sync.Mutex // una sola gorrutina usa proc a la vez

	mu         sync.Mutex
	cond       *sync.Cond
	cmd        *exec.Cmd
	gen        int
	cerrado    bool
	error      string
	marco      []byte // último cuadro de ffmpeg
	seqMarco   int
	vistaHasta time.Time // la página pidió cuadros hace poco: publicarlos
	vista      []byte
	vistaPts   []byte
	vistaSeq   int
}

// Nuevo carga libmediapipe y crea los detectores (tarda menos de un segundo).
func Nuevo(o Opciones) (*Motor, error) {
	if o.Manos == "" {
		o.Manos = ManosBusca
	}
	if o.Manos != ManosBusca && o.Manos != ManosDos {
		return nil, fmt.Errorf("manos: %q no es busca ni dos", o.Manos)
	}
	if o.Dispositivo == "" {
		o.Dispositivo = "/dev/video0"
	}
	if len(o.ModeloMano) == 0 || len(o.ModeloPose) == 0 {
		return nil, errors.New("faltan los modelos de mano o de Pose (desktop/app/traer-assets.sh)")
	}
	m, err := abrirModelos(opcionesModelos{biblioteca: o.Biblioteca, mano: o.ModeloMano, pose: o.ModeloPose,
		soloDos: o.Manos == ManosDos, hilos: o.Hilos})
	if err != nil {
		return nil, err
	}
	mo := &Motor{o: o, proc: nuevoProcesador(m, o.Manos == ManosDos, o.PoseCada), ini: time.Now()}
	mo.cond = sync.NewCond(&mo.mu)
	return mo, nil
}

// PoseCada dice cada cuántos cuadros corre Pose.
func (m *Motor) PoseCada() int { return m.proc.poseCada }

// Encender arranca ffmpeg y la inferencia.
func (m *Motor) Encender() error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.cerrado {
		return errors.New("el motor ya se cerró")
	}
	if m.cmd != nil {
		return nil
	}
	if _, err := exec.LookPath("ffmpeg"); err != nil {
		m.error = "falta ffmpeg (instálalo con el gestor de paquetes)"
		return errors.New(m.error)
	}
	var entrada []string
	if m.o.Clip != "" {
		entrada = []string{"-re", "-stream_loop", "-1", "-i", m.o.Clip}
	} else {
		// Con poca luz muchas webcams bajan a 15 fps (exposure_dynamic_framerate):
		// mejor imagen más oscura a 30 (ver captura.go).
		if _, err := exec.LookPath("v4l2-ctl"); err == nil {
			_ = exec.Command("v4l2-ctl", "-d", m.o.Dispositivo, "-c", "exposure_dynamic_framerate=0").Run()
		}
		entrada = []string{"-f", "v4l2", "-input_format", "mjpeg", "-video_size", fmt.Sprintf("%dx%d", Ancho, Alto),
			"-framerate", "30", "-i", m.o.Dispositivo}
	}
	args := append([]string{"-hide_banner", "-loglevel", "error", "-nostdin"}, entrada...)
	args = append(args, "-an", "-s", fmt.Sprintf("%dx%d", Ancho, Alto), "-pix_fmt", "rgb24", "-f", "rawvideo", "-")
	cmd := exec.Command("ffmpeg", args...)
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	out, err := cmd.StdoutPipe()
	if err == nil {
		err = cmd.Start()
	}
	if err != nil {
		m.error = err.Error()
		return err
	}
	m.cmd, m.error, m.seqMarco = cmd, "", 0
	m.gen++
	go m.leer(out, cmd, &stderr, m.gen)
	go m.trabajar(m.gen)
	return nil
}

// Apagar cierra ffmpeg; la inferencia para al terminar el cuadro en curso.
func (m *Motor) Apagar() {
	m.mu.Lock()
	cmd := m.cmd
	m.cmd = nil
	m.gen++
	m.error = "cámara apagada"
	m.cond.Broadcast()
	m.mu.Unlock()
	if cmd != nil && cmd.Process != nil {
		_ = cmd.Process.Kill()
		_ = cmd.Wait()
	}
}

// Cerrar apaga y suelta los detectores.
func (m *Motor) Cerrar() {
	m.Apagar()
	m.mu.Lock()
	m.cerrado = true
	m.mu.Unlock()
	m.trabajo.Lock()
	defer m.trabajo.Unlock()
	if m.proc.m != nil {
		m.proc.m.cerrar()
		m.proc.m = nil
	}
}

// PID de ffmpeg (0 si no corre), para medir su CPU.
func (m *Motor) PID() int {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.cmd == nil || m.cmd.Process == nil {
		return 0
	}
	return m.cmd.Process.Pid
}

func (m *Motor) avisar(s string) {
	if m.o.AlError != nil {
		m.o.AlError(s)
	}
}

func (m *Motor) leer(r io.Reader, cmd *exec.Cmd, stderr *bytes.Buffer, gen int) {
	sig := make([]byte, Ancho*Alto*3)
	for {
		if _, err := io.ReadFull(r, sig); err != nil {
			m.mu.Lock()
			propio := m.gen == gen && m.cmd == cmd
			if propio {
				m.error = "la cámara se cerró (¿la usa otra app?): " + strings.TrimSpace(stderr.String())
				m.cmd = nil
			}
			e := m.error
			m.cond.Broadcast()
			m.mu.Unlock()
			if propio {
				m.avisar(e)
			}
			return
		}
		m.mu.Lock()
		if m.gen != gen {
			m.mu.Unlock()
			return
		}
		m.marco, sig = sig, m.marco
		if sig == nil {
			sig = make([]byte, Ancho*Alto*3)
		}
		m.seqMarco++
		m.cond.Broadcast()
		m.mu.Unlock()
	}
}

func (m *Motor) trabajar(gen int) {
	// MediaPipe se llama siempre desde el mismo hilo del sistema.
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	m.trabajo.Lock()
	defer m.trabajo.Unlock()
	if m.proc.m == nil {
		return
	}
	m.proc.reiniciar()
	buf := make([]byte, Ancho*Alto*3)
	visto, avisado := 0, false
	lim := limitador{tasa: m.o.Presupuesto}
	saltados := 0
	for {
		m.mu.Lock()
		for m.gen == gen && m.seqMarco <= visto {
			m.cond.Wait()
		}
		if m.gen != gen {
			m.mu.Unlock()
			return
		}
		// Si la inferencia se atrasa, se salta a lo último: nunca se acumula retraso.
		visto = m.seqMarco
		if cpu, ok := cpuProceso(); ok && lim.saltar(time.Now(), cpu) {
			m.mu.Unlock()
			saltados++
			continue
		}
		copy(buf, m.marco)
		m.mu.Unlock()

		c, err := m.proc.paso(buf, time.Since(m.ini).Milliseconds())
		if err != nil {
			if !avisado {
				avisado = true
				m.avisar("MediaPipe nativo: " + err.Error())
			}
			continue
		}
		c.Saltados, saltados = saltados, 0
		m.publicarVista(buf, c)
		if m.o.AlCuadro != nil {
			m.o.AlCuadro(c)
		}
	}
}

// Lo que la vista de cámara pinta encima del cuadro (el formato de la página).
type puntosVista struct {
	Manos  []manoVista  `json:"manos"`
	Cuerpo *cuerpoVista `json:"cuerpo"`
}
type manoVista struct {
	Derecha bool         `json:"derecha"`
	P       [][3]float32 `json:"p"`
}
type cuerpoVista struct {
	P [][4]float32 `json:"p"`
}

func (m *Motor) publicarVista(rgb []byte, c Cuadro) {
	m.mu.Lock()
	quiere := time.Now().Before(m.vistaHasta)
	m.mu.Unlock()
	if !quiere {
		return
	}
	pv := puntosVista{Manos: []manoVista{}}
	for _, mano := range c.Manos {
		mv := manoVista{Derecha: mano.Derecha, P: make([][3]float32, len(mano.Puntos))}
		for i, p := range mano.Puntos {
			mv.P[i] = [3]float32{p.X, p.Y, p.Z}
		}
		pv.Manos = append(pv.Manos, mv)
	}
	if c.Cuerpo != nil {
		pv.Cuerpo = &cuerpoVista{P: make([][4]float32, len(c.Cuerpo.Puntos))}
		for i, p := range c.Cuerpo.Puntos {
			pv.Cuerpo.P[i] = [4]float32{p.X, p.Y, p.Z, p.Visibilidad}
		}
	}
	pts, _ := json.Marshal(pv)
	m.mu.Lock()
	m.vista = append(m.vista[:0], rgb...)
	m.vistaPts = pts
	m.vistaSeq++
	m.cond.Broadcast()
	m.mu.Unlock()
}

// ServeHTTP: GET /camara/cuadro?despues=N espera al primer cuadro con seq > N
// y lo da como JPEG, con los puntos en la cabecera X-Puntos. Solo lo pide la
// vista de cámara; mientras nadie lo pide, no se codifica nada.
func (m *Motor) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/camara/cuadro" {
		http.NotFound(w, r)
		return
	}
	despues, _ := strconv.Atoi(r.URL.Query().Get("despues"))
	listo := make(chan struct{})
	defer close(listo)
	go func() {
		select {
		case <-listo:
		case <-time.After(5 * time.Second):
			m.mu.Lock()
			m.cond.Broadcast()
			m.mu.Unlock()
		}
	}()
	ini := time.Now()
	m.mu.Lock()
	m.vistaHasta = ini.Add(2 * time.Second)
	for m.vistaSeq <= despues && m.cmd != nil && time.Since(ini) < 5*time.Second {
		m.cond.Wait()
	}
	if m.vistaSeq <= despues || m.vista == nil {
		e := m.error
		if e == "" {
			e = "la cámara no da cuadros"
		}
		m.mu.Unlock()
		http.Error(w, e, http.StatusServiceUnavailable)
		return
	}
	rgb := append([]byte(nil), m.vista...)
	pts, seq := m.vistaPts, m.vistaSeq
	m.mu.Unlock()
	b, err := jpegDe(rgb)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "image/jpeg")
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("X-Seq", strconv.Itoa(seq))
	w.Header().Set("X-Puntos", string(pts))
	_, _ = w.Write(b)
}

func jpegDe(rgb []byte) ([]byte, error) {
	img := image.NewRGBA(image.Rect(0, 0, Ancho, Alto))
	for i, j := 0, 0; i+2 < len(rgb) && j+3 < len(img.Pix); i, j = i+3, j+4 {
		img.Pix[j], img.Pix[j+1], img.Pix[j+2], img.Pix[j+3] = rgb[i], rgb[i+1], rgb[i+2], 255
	}
	var b bytes.Buffer
	if err := jpeg.Encode(&b, img, &jpeg.Options{Quality: 75}); err != nil {
		return nil, err
	}
	return b.Bytes(), nil
}
