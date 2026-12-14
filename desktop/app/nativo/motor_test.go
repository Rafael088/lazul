package nativo

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"os/exec"
	"sync"
	"testing"

	"github.com/Rafael088/lazul/gestures"
)

// modelosFalsos: una mano siempre a la vista y, desde el cuadro `segundaDesde`,
// otra; cuenta cuántas veces corre cada detector.
type modelosFalsos struct {
	segundaDesde              int
	cuadro                    int
	nUna, nDos, nBusca, nPose int
	fallarPose                bool
}

func manoFalsa(x float32, derecha bool) gestures.Mano {
	m := gestures.Mano{Derecha: derecha}
	for i := range m.Puntos {
		y := float32(0.44)
		if i == 0 {
			y = 0.56
		}
		m.Puntos[i] = gestures.Punto{X: x, Y: y}
	}
	return m
}

func (f *modelosFalsos) escena() []gestures.Mano {
	ms := []gestures.Mano{manoFalsa(0.3, true)}
	if f.segundaDesde > 0 && f.cuadro >= f.segundaDesde {
		ms = append(ms, manoFalsa(0.7, false))
	}
	return ms
}

func (f *modelosFalsos) imagen(rgb []byte) error {
	if len(rgb) != Ancho*Alto*3 {
		return errors.New("tamaño")
	}
	f.cuadro++
	return nil
}
func (f *modelosFalsos) manosUna(int64) ([]gestures.Mano, error) {
	f.nUna++
	return f.escena()[:1], nil
}
func (f *modelosFalsos) manosDos(int64) ([]gestures.Mano, error) { f.nDos++; return f.escena(), nil }
func (f *modelosFalsos) manosBusca() ([]gestures.Mano, error)    { f.nBusca++; return f.escena(), nil }
func (f *modelosFalsos) cuerpo(int64) (*gestures.Cuerpo, error) {
	f.nPose++
	if f.fallarPose {
		return nil, errors.New("pose rota")
	}
	return &gestures.Cuerpo{}, nil
}
func (f *modelosFalsos) cerrar() {}

func TestProcesadorPoseEspaciadaYBusqueda(t *testing.T) {
	f := &modelosFalsos{}
	p := nuevoProcesador(f, false, 0)
	rgb := make([]byte, Ancho*Alto*3)
	poses, busquedas := 0, 0
	for i := range 300 {
		c, err := p.paso(rgb, int64(i*33))
		if err != nil {
			t.Fatal(err)
		}
		if len(c.Manos) != 1 || c.Cuerpo == nil || c.Aspecto != aspecto {
			t.Fatalf("cuadro %d: %d manos, cuerpo %v", i, len(c.Manos), c.Cuerpo != nil)
		}
		if c.PoseMs > 0 {
			poses++
		}
		busquedas += c.Busquedas
	}
	if want := 300 / PoseCadaPorDefecto; poses != want || f.nPose != want {
		t.Fatalf("Pose corrió %d veces (%d), quería %d", poses, f.nPose, want)
	}
	if f.nUna != 300 || f.nDos != 0 || busquedas != f.nBusca || busquedas < 18 || busquedas > 25 {
		t.Fatalf("una %d, dos %d, búsquedas %d (%d)", f.nUna, f.nDos, busquedas, f.nBusca)
	}
}

func TestProcesadorSigueLaSegundaYFijaElLado(t *testing.T) {
	f := &modelosFalsos{segundaDesde: 30}
	p := nuevoProcesador(f, false, 3)
	rgb := make([]byte, Ancho*Alto*3)
	var c Cuadro
	var err error
	for i := range 60 {
		if c, err = p.paso(rgb, int64(i*33)); err != nil {
			t.Fatal(err)
		}
	}
	if len(c.Manos) != 2 || !c.Manos[0].Derecha || c.Manos[1].Derecha {
		t.Fatalf("manos %d, quería la derecha primero y la izquierda después", len(c.Manos))
	}
}

func TestProcesadorDosSiempre(t *testing.T) {
	f := &modelosFalsos{}
	p := nuevoProcesador(f, true, 0)
	rgb := make([]byte, Ancho*Alto*3)
	for i := range 30 {
		if _, err := p.paso(rgb, int64(i*33)); err != nil {
			t.Fatal(err)
		}
	}
	if f.nDos != 30 || f.nUna != 0 || f.nBusca != 0 {
		t.Fatalf("una %d dos %d busca %d", f.nUna, f.nDos, f.nBusca)
	}
}

func TestProcesadorFalloDePose(t *testing.T) {
	p := nuevoProcesador(&modelosFalsos{fallarPose: true}, false, 0)
	if _, err := p.paso(make([]byte, Ancho*Alto*3), 0); err == nil {
		t.Fatal("el fallo de Pose tenía que llegar")
	}
}

func TestVistaSinCamara(t *testing.T) {
	m := &Motor{proc: nuevoProcesador(&modelosFalsos{}, false, 0)}
	m.cond = sync.NewCond(&m.mu)
	rec := httptest.NewRecorder()
	m.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/camara/cuadro?despues=0", nil))
	if rec.Code != http.StatusServiceUnavailable {
		t.Fatalf("código %d", rec.Code)
	}
	rec = httptest.NewRecorder()
	m.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/otra", nil))
	if rec.Code != http.StatusNotFound {
		t.Fatalf("código %d", rec.Code)
	}
}

func TestVistaPublicaJPEGYPuntos(t *testing.T) {
	m := &Motor{proc: nuevoProcesador(&modelosFalsos{}, false, 0)}
	m.cond = sync.NewCond(&m.mu)
	rgb := make([]byte, Ancho*Alto*3)
	c := Cuadro{Cuadro: gestures.Cuadro{Manos: []gestures.Mano{manoFalsa(0.3, true)}, Cuerpo: &gestures.Cuerpo{}}}
	m.publicarVista(rgb, c)
	if m.vistaSeq != 0 {
		t.Fatal("sin nadie mirando no se publica")
	}
	m.cmd = &exec.Cmd{} // la cámara «encendida»: la petición espera el cuadro
	// La página pide: desde ahí se publica.
	done := make(chan *httptest.ResponseRecorder)
	go func() {
		rec := httptest.NewRecorder()
		m.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/camara/cuadro?despues=0", nil))
		done <- rec
	}()
	for {
		m.mu.Lock()
		pidio := !m.vistaHasta.IsZero()
		m.mu.Unlock()
		if pidio {
			break
		}
	}
	m.publicarVista(rgb, c)
	rec := <-done
	if rec.Code != http.StatusOK || rec.Header().Get("Content-Type") != "image/jpeg" || rec.Header().Get("X-Seq") != "1" {
		t.Fatalf("código %d, cabeceras %v", rec.Code, rec.Header())
	}
	if pts := rec.Header().Get("X-Puntos"); len(pts) < 100 || pts[0] != '{' {
		t.Fatalf("X-Puntos %q", pts)
	}
	if b := rec.Body.Bytes(); len(b) < 100 || b[0] != 0xFF || b[1] != 0xD8 {
		t.Fatal("no es un JPEG")
	}
}
