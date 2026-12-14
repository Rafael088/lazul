package desktop

// Las mismas pruebas de desktop/app/frontend/seguimiento.test.mjs.

import (
	"math"
	"testing"

	"github.com/Rafael088/lazul/gestures"
)

const aspectoPrueba = float32(4.0 / 3)

func manoEn(x float64, derecha bool, y ...float64) gestures.Mano {
	yy := 0.5
	if len(y) > 0 {
		yy = y[0]
	}
	m := gestures.Mano{Derecha: derecha}
	for i := range m.Puntos {
		py := yy - 0.06
		if i == 0 {
			py = yy + 0.06
		}
		m.Puntos[i] = gestures.Punto{X: float32(x), Y: float32(py)}
	}
	return m
}

func xDe(m gestures.Mano) float32 { return m.Puntos[0].X }

// camaraFalsa: escena son las manos a la vista. `una` sigue la primera que
// vio hasta perderla, como MediaPipe con num_hands 1.
type camaraFalsa struct {
	fps, frio, preferida int
	estado               EstadoSeguimiento
	conocidas            []ManoConocida
	seguida              *float32
	dosFrio, i           int
	nUna, nDos, nBusca   int
}

type pasoFalso struct {
	t       float64
	manos   []gestures.Mano
	fase    string
	buscada bool
}

func nuevaCamaraFalsa(fps, frio int) *camaraFalsa {
	return &camaraFalsa{fps: fps, frio: frio, estado: NuevoSeguimiento()}
}

func (c *camaraFalsa) paso(escena ...gestures.Mano) pasoFalso {
	t := float64(c.i) * 1000 / float64(c.fps)
	c.i++
	if c.estado.Fase == FaseUna {
		c.dosFrio = c.frio
	}
	e, manos, buscada := SeguirCuadro(c.estado, t, aspectoPrueba, DetectoresManos{
		Una: func() []gestures.Mano {
			c.nUna++
			var elegida *gestures.Mano
			if c.seguida != nil {
				for i := range escena {
					if math.Abs(float64(xDe(escena[i])-*c.seguida)) < 0.1 {
						elegida = &escena[i]
						break
					}
				}
			}
			if elegida == nil && len(escena) > 0 {
				elegida = &escena[min(c.preferida, len(escena)-1)]
			}
			if elegida == nil {
				c.seguida = nil
				return nil
			}
			x := xDe(*elegida)
			c.seguida = &x
			return []gestures.Mano{*elegida}
		},
		// Orden contrario al de `una`, para que lo arregle la identidad.
		Dos: func() []gestures.Mano {
			c.nDos++
			frio := c.dosFrio > 0
			c.dosFrio--
			if frio {
				return append([]gestures.Mano(nil), escena[:min(1, len(escena))]...)
			}
			r := make([]gestures.Mano, 0, len(escena))
			for i := len(escena) - 1; i >= 0; i-- {
				r = append(r, escena[i])
			}
			return r
		},
		Busca: func() []gestures.Mano { c.nBusca++; return append([]gestures.Mano(nil), escena...) },
	})
	c.estado = e
	var id []gestures.Mano
	c.conocidas, id = IdentificarManos(c.conocidas, manos, t, aspectoPrueba)
	return pasoFalso{t: t, manos: id, fase: e.Fase, buscada: buscada}
}

func lados(ms []gestures.Mano) []bool {
	r := make([]bool, len(ms))
	for i, m := range ms {
		r[i] = m.Derecha
	}
	return r
}

func igualesBool(a, b []bool) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

func TestSeguimientoCeroManos(t *testing.T) {
	c := nuevaCamaraFalsa(30, 0)
	for range 300 {
		if n := len(c.paso().manos); n != 0 {
			t.Fatalf("manos %d", n)
		}
	}
	if c.nUna != 300 || c.nDos != 0 || c.nBusca != 0 {
		t.Fatalf("una %d dos %d busca %d", c.nUna, c.nDos, c.nBusca)
	}
}

func TestSeguimientoUnaManoBuscaDosVecesPorSegundo(t *testing.T) {
	c := nuevaCamaraFalsa(30, 0)
	for range 300 {
		if n := len(c.paso(manoEn(0.4, true)).manos); n != 1 {
			t.Fatalf("manos %d", n)
		}
	}
	if c.nUna != 300 || c.nDos != 0 || c.nBusca < 18 || c.nBusca > 25 {
		t.Fatalf("una %d dos %d busca %d", c.nUna, c.nDos, c.nBusca)
	}
}

func TestSeguimientoSegundaManoEnMedioSegundo(t *testing.T) {
	for _, fps := range []int{20, 25, 30} {
		for _, frio := range []int{0, 1} {
			for antes := 20; antes < 40; antes++ {
				c := nuevaCamaraFalsa(fps, frio)
				for range antes {
					c.paso(manoEn(0.3, true))
				}
				tarda := -1.0
				for i := range fps {
					if len(c.paso(manoEn(0.3, true), manoEn(0.7, false)).manos) == 2 {
						tarda = float64(i) * 1000 / float64(fps)
						break
					}
				}
				if tarda < 0 || tarda > 500.01 {
					t.Fatalf("fps %d frío %d cuadro %d: %v", fps, frio, antes, tarda)
				}
			}
		}
	}
}

func TestSeguimientoDosQueSubenJuntas(t *testing.T) {
	c := nuevaCamaraFalsa(30, 1)
	for range 10 {
		c.paso()
	}
	var ns []int
	for range 3 {
		ns = append(ns, len(c.paso(manoEn(0.3, true), manoEn(0.7, false)).manos))
	}
	if ns[0] != 1 || ns[1] != 1 || ns[2] != 2 {
		t.Fatalf("manos por cuadro %v, quería [1 1 2]", ns)
	}
}

func TestSeguimientoConDosNoBusca(t *testing.T) {
	c := nuevaCamaraFalsa(30, 0)
	for range 5 {
		c.paso(manoEn(0.3, true), manoEn(0.7, false))
	}
	una, dos, busca := c.nUna, c.nDos, c.nBusca
	for range 300 {
		if n := len(c.paso(manoEn(0.3, true), manoEn(0.7, false)).manos); n != 2 {
			t.Fatalf("manos %d", n)
		}
	}
	if c.nUna != una || c.nBusca != busca || c.nDos != dos+300 {
		t.Fatalf("una %d→%d dos %d→%d busca %d→%d", una, c.nUna, dos, c.nDos, busca, c.nBusca)
	}
}

func TestSeguimientoSegundaSeVa(t *testing.T) {
	c := nuevaCamaraFalsa(30, 0)
	for range 5 {
		c.paso(manoEn(0.3, true), manoEn(0.7, false))
	}
	vuelta := -1.0
	for i := range 60 {
		r := c.paso(manoEn(0.7, false))
		if !igualesBool(lados(r.manos), []bool{false}) {
			t.Fatalf("cuadro %d: lados %v", i, lados(r.manos))
		}
		if r.fase == FaseUna && vuelta < 0 {
			vuelta = float64(i) * 1000 / 30
		}
	}
	if vuelta < SalidaMs || vuelta > SalidaMs+100 {
		t.Fatalf("volvió a los %v ms", vuelta)
	}
}

func TestSeguimientoParpadeoDeLaSegunda(t *testing.T) {
	c := nuevaCamaraFalsa(30, 0)
	for range 5 {
		c.paso(manoEn(0.3, true), manoEn(0.7, false))
	}
	for i := range 300 {
		var r pasoFalso
		if i%20 < 10 {
			r = c.paso(manoEn(0.3, true))
		} else {
			r = c.paso(manoEn(0.3, true), manoEn(0.7, false))
		}
		if r.fase != FaseDos {
			t.Fatalf("cuadro %d: fase %s", i, r.fase)
		}
	}
}

func TestSeguimientoParpadeoDeLaUnica(t *testing.T) {
	c := nuevaCamaraFalsa(30, 0)
	for i := range 300 {
		if i%2 == 1 {
			c.paso()
		} else {
			c.paso(manoEn(0.4, true))
		}
	}
	if float64(c.nBusca) > 10000/BuscaMinMs+1 || c.nDos != 0 {
		t.Fatalf("busca %d dos %d", c.nBusca, c.nDos)
	}
}

func TestSeguimientoPerderLaPrimeraConDos(t *testing.T) {
	c := nuevaCamaraFalsa(30, 0)
	for range 5 {
		c.paso(manoEn(0.3, true), manoEn(0.7, false))
	}
	for i := range 90 {
		if l := lados(c.paso(manoEn(0.7, false)).manos); !igualesBool(l, []bool{false}) {
			t.Fatalf("cuadro %d: %v", i, l)
		}
	}
}

func TestSeguimientoPerderLaUnica(t *testing.T) {
	c := nuevaCamaraFalsa(30, 0)
	for range 20 {
		c.paso(manoEn(0.2, true))
	}
	if l := lados(c.paso(manoEn(0.8, false)).manos); !igualesBool(l, []bool{false}) {
		t.Fatalf("lados %v", l)
	}
}

func TestSeguimientoPerderLaPrimeraEnElRelevo(t *testing.T) {
	e := NuevoSeguimiento()
	e.Fase, e.Desde = FaseEntrando, 100
	if _, dos := AvanzarSeguimiento(e, 133, Visto{Una: 0, Dos: 1, Busca: NoCorrio}); !dos {
		t.Fatal("tenía que mandar `dos`")
	}
}

func TestSeguimientoSeVanLasDos(t *testing.T) {
	c := nuevaCamaraFalsa(30, 0)
	for range 5 {
		c.paso(manoEn(0.3, true), manoEn(0.7, false))
	}
	var r pasoFalso
	for range 40 {
		r = c.paso()
	}
	if r.fase != FaseUna {
		t.Fatalf("fase %s", r.fase)
	}
	if !c.paso(manoEn(0.5, true)).buscada {
		t.Fatal("tenía que buscar enseguida")
	}
}

func TestSeguimientoRelevoQueNoCuaja(t *testing.T) {
	e := NuevoSeguimiento()
	e.Fase = FaseEntrando
	e, _ = AvanzarSeguimiento(e, 200, Visto{Una: 1, Dos: 1, Busca: NoCorrio})
	if e.Fase != FaseUna {
		t.Fatalf("fase %s", e.Fase)
	}
	e.Fase, e.Desde = FaseSaliendo, 0
	e2, dos := AvanzarSeguimiento(e, 200, Visto{Una: 1, Dos: 1, Busca: NoCorrio})
	if e2.Fase != FaseDos || !dos {
		t.Fatalf("fase %s, dos %v", e2.Fase, dos)
	}
}

func TestSeguimientoAlSalir(t *testing.T) {
	e := NuevoSeguimiento()
	e.Fase = FaseSaliendo
	if una, dos := e.Detectores(); !una || !dos {
		t.Fatal("saliendo corren los dos")
	}
	if _, dos := AvanzarSeguimiento(e, 33, Visto{Una: 1, Dos: 1, Busca: NoCorrio}); !dos {
		t.Fatal("tenía que mandar `dos`")
	}
	if e2, _ := AvanzarSeguimiento(e, 33, Visto{Una: 1, Dos: 2, Busca: NoCorrio}); e2.Fase != FaseDos {
		t.Fatalf("fase %s", e2.Fase)
	}
	if e.DebeBuscar(9999, 1) {
		t.Fatal("saliendo no busca")
	}
}

func TestSeguimientoApuntarQuieto(t *testing.T) {
	for antes := 20; antes < 40; antes++ {
		c := nuevaCamaraFalsa(30, 0)
		for range antes {
			c.paso(manoEn(0.15, false))
		}
		tarda := -1.0
		for i := range 90 {
			r := c.paso(manoEn(0.15, false), manoEn(0.6+float64(i)*0.003, true))
			if r.manos[0].Derecha {
				t.Fatalf("cuadro %d+%d: la que llega robó el puntero", antes, i)
			}
			if len(r.manos) == 2 && tarda < 0 {
				tarda = float64(i) * 1000 / 30
			}
		}
		if tarda < 0 || tarda > 500.01 {
			t.Fatalf("cuadro %d: %v", antes, tarda)
		}
	}
}

func TestSeguimientoManoFantasma(t *testing.T) {
	for _, dura := range []int{1, 3, 30} {
		var previas []ManoConocida
		for i := range 100 {
			ms := []gestures.Mano{manoEn(0.3+float64(i)*0.0002, true)}
			if i >= 40 && i < 40+dura {
				ms = append(ms, manoEn(0.75, false))
			}
			var r []gestures.Mano
			previas, r = IdentificarManos(previas, ms, float64(i*33), aspectoPrueba)
			if !r[0].Derecha {
				t.Fatalf("dura %d, cuadro %d", dura, i)
			}
		}
	}
}

func TestSeguimientoLaPrimeraSeVa(t *testing.T) {
	c := nuevaCamaraFalsa(30, 0)
	for range 20 {
		c.paso(manoEn(0.15, false), manoEn(0.7, true))
	}
	for i := range 15 {
		if !c.paso(manoEn(0.7, true)).manos[0].Derecha {
			t.Fatalf("sola, cuadro %d", i)
		}
	}
	for i := range 60 {
		if !c.paso(manoEn(0.15, false), manoEn(0.7, true)).manos[0].Derecha {
			t.Fatalf("vuelve, cuadro %d", i)
		}
	}
}

func TestSeguimientoDosALaVezConservanElOrden(t *testing.T) {
	c, r := IdentificarManos(nil, []gestures.Mano{manoEn(0.8, false), manoEn(0.2, true)}, 0, aspectoPrueba)
	if !igualesBool(lados(r), []bool{false, true}) {
		t.Fatalf("%v", lados(r))
	}
	_, r = IdentificarManos(c, []gestures.Mano{manoEn(0.2, true), manoEn(0.8, false)}, 33, aspectoPrueba)
	if !igualesBool(lados(r), []bool{false, true}) {
		t.Fatalf("%v", lados(r))
	}
}

func TestSeguimientoEnMovimientoConservaElPuntero(t *testing.T) {
	c := nuevaCamaraFalsa(30, 0)
	var r pasoFalso
	for i := range 100 {
		a := manoEn(0.3+0.15*math.Sin(float64(i)/5), true)
		if i < 40 {
			r = c.paso(a)
		} else {
			r = c.paso(a, manoEn(0.85, false))
		}
		if !r.manos[0].Derecha {
			t.Fatalf("cuadro %d", i)
		}
	}
	if len(r.manos) != 2 {
		t.Fatalf("manos %d", len(r.manos))
	}
}

func TestSeguimientoElCambioNoCortaUnArrastre(t *testing.T) {
	c := nuevaCamaraFalsa(30, 1)
	for i := range 180 {
		// `una` y `dos` pueden dar otro lado para la misma mano.
		x := float32(0.25 + 0.1*math.Sin(float64(i)/10))
		a := manoEn(float64(x), i < 30 || i%7 != 0)
		var r pasoFalso
		if i >= 30 && i < 90 {
			r = c.paso(a, manoEn(0.8, false))
		} else {
			r = c.paso(a)
		}
		var suya []gestures.Mano
		for _, m := range r.manos {
			if xDe(m) == a.Puntos[0].X {
				suya = append(suya, m)
			}
		}
		if len(suya) != 1 || !suya[0].Derecha {
			t.Fatalf("cuadro %d: %d manos suyas", i, len(suya))
		}
	}
}

func TestSeguimientoMismoLadoNoIntercambia(t *testing.T) {
	a, b := manoEn(0.25, true), manoEn(0.75, true)
	clave := func(ms []gestures.Mano, x float32) bool {
		for _, m := range ms {
			if xDe(m) == x {
				return m.Derecha
			}
		}
		t.Fatalf("no está la mano en %v", x)
		return false
	}
	c, r := IdentificarManos(nil, []gestures.Mano{a}, 0, aspectoPrueba)
	c, r = IdentificarManos(c, []gestures.Mano{b, a}, 33, aspectoPrueba)
	if !clave(r, 0.25) || clave(r, 0.75) {
		t.Fatal("33")
	}
	c, r = IdentificarManos(c, []gestures.Mano{a, b}, 66, aspectoPrueba)
	if !clave(r, 0.25) || clave(r, 0.75) {
		t.Fatal("66")
	}
	c, r = IdentificarManos(c, []gestures.Mano{b}, 99, aspectoPrueba)
	if clave(r, 0.75) {
		t.Fatal("99")
	}
	_, r = IdentificarManos(c, []gestures.Mano{b, a}, 165, aspectoPrueba)
	if !clave(r, 0.25) || clave(r, 0.75) {
		t.Fatal("165")
	}
}

func TestSeguimientoLaMemoriaCaduca(t *testing.T) {
	c, _ := IdentificarManos(nil, []gestures.Mano{manoEn(0.4, true)}, 0, aspectoPrueba)
	if _, r := IdentificarManos(c, []gestures.Mano{manoEn(0.4, false)}, 200, aspectoPrueba); !r[0].Derecha {
		t.Fatal("a los 200 ms todavía la recuerda")
	}
	if _, r := IdentificarManos(c, []gestures.Mano{manoEn(0.4, false)}, 300, aspectoPrueba); r[0].Derecha {
		t.Fatal("a los 300 ms ya la olvidó")
	}
}
