package desktop

// Seguimiento de manos del motor nativo de Linux (dec-st4s): el mismo que
// desktop/app/frontend/seguimiento.mjs hace en la webview (Windows), en Go.
// Si se cambia uno, se cambia el otro (las pruebas son las mismas).
//
// Seguir una mano y buscar la segunda de vez en cuando, en lugar de correr la
// detección de palma en cada cuadro (cotejo-cb8m9r). MediaPipe en VIDEO solo
// se ahorra la palma cuando ya sigue num_hands manos, así que hay tres
// detectores fijos:
//
//	una   VIDEO, 1 mano: el de casi todos los cuadros.
//	dos   VIDEO, 2 manos: mientras hay dos a la vista.
//	busca IMAGE, 2 manos: la búsqueda. No usa `dos` porque, al correr salteado,
//	      su recorte anterior está viejo y ocupa uno de los dos cupos.
//
// Al cambiar, el que entra corre junto al que sale hasta que ve lo mismo;
// hasta entonces manda el que sale. Todo es puro: el estado entra y sale y los
// detectores se inyectan. Los tiempos van en ms.

import (
	"math"
	"sort"

	"github.com/Rafael088/lazul/gestures"
)

const (
	// BuscaMs: 433 y no 500 porque la mano puede aparecer justo después de
	// una búsqueda y el cambio tarda uno o dos cuadros más. El total queda en
	// 500 ms entre 20 y 30 fps.
	BuscaMs = 433.0
	// BuscaMinMs: una mano recién vista busca enseguida (dos manos que suben
	// juntas), pero un parpadeo no puede convertirse en una búsqueda por cuadro.
	BuscaMinMs = 130.0
	// SalidaMs: histéresis, tiempo seguido sin la segunda mano para volver a
	// seguir una.
	SalidaMs = 1000.0
	// RelevoMs: si el detector que entra no ve lo mismo en este plazo, no se
	// cambia.
	RelevoMs = 200.0
	// MemoriaManoMs: lo mismo que el embrague aguanta una mano perdida antes
	// de soltar.
	MemoriaManoMs = 250.0
	cercaPalmas   = 2.5
)

// Fases del seguimiento.
const (
	FaseUna      = "una"
	FaseEntrando = "entrando"
	FaseDos      = "dos"
	FaseSaliendo = "saliendo"
)

// EstadoSeguimiento es el estado entre cuadros.
type EstadoSeguimiento struct {
	Fase        string
	Desde       float64
	SinSegunda  float64
	conSinSeg   bool
	Habia       bool
	UltimaBusca float64
}

// NuevoSeguimiento es el estado al encender la cámara.
func NuevoSeguimiento() EstadoSeguimiento {
	return EstadoSeguimiento{Fase: FaseUna, UltimaBusca: math.Inf(-1)}
}

// Detectores dice qué detectores de vídeo corren en este cuadro.
func (e EstadoSeguimiento) Detectores() (una, dos bool) {
	return e.Fase != FaseDos, e.Fase != FaseUna
}

// DebeBuscar: si toca correr la búsqueda de la segunda mano.
func (e EstadoSeguimiento) DebeBuscar(t float64, manosUna int) bool {
	if e.Fase != FaseUna || manosUna < 1 {
		return false
	}
	espera := BuscaMinMs
	if e.Habia {
		espera = BuscaMs
	}
	return t-e.UltimaBusca >= espera
}

// Visto: cuántas manos dio cada detector que corrió (-1 si no corrió) y, al
// salir de dos, si `una` sigue la misma mano que `dos`.
type Visto struct {
	Una, Dos, Busca int
	Misma           bool
}

// NoCorrio marca en Visto un detector que no corrió.
const NoCorrio = -1

// AvanzarSeguimiento devuelve el estado siguiente y si las manos que van al
// recorrido son las de `dos` (si no, las de `una`).
func AvanzarSeguimiento(estado EstadoSeguimiento, t float64, v Visto) (EstadoSeguimiento, bool) {
	e := estado
	usarDos := false
	if v.Busca >= 0 {
		e.UltimaBusca = t
	}
	switch e.Fase {
	case FaseUna:
		if v.Busca >= 2 {
			e.Fase, e.Desde = FaseEntrando, t
		}
	case FaseEntrando:
		if v.Dos >= 2 {
			e.Fase, e.conSinSeg = FaseDos, false
			usarDos = true
		} else {
			if v.Una == 0 && v.Dos > 0 {
				usarDos = true // la primera se perdió en el relevo
			}
			if t-e.Desde >= RelevoMs {
				e.Fase = FaseUna
			}
		}
	default:
		usarDos = true
		switch {
		case v.Dos >= 2:
			e.Fase, e.conSinSeg = FaseDos, false
		case e.Fase == FaseDos:
			if !e.conSinSeg {
				e.SinSegunda, e.conSinSeg = t, true
			}
			if t-e.SinSegunda >= SalidaMs {
				if v.Dos == 0 {
					e.Fase = FaseUna // no hay seguimiento que perder
				} else {
					e.Fase, e.Desde = FaseSaliendo, t
				}
			}
		case v.Dos == 0 || (v.Una == 1 && v.Misma):
			e.Fase = FaseUna
			if v.Una == 1 {
				usarDos = false
			}
			// La búsqueda que sigue cuenta desde el cambio: `dos` acaba de mirar.
			e.UltimaBusca = t
		case t-e.Desde >= RelevoMs:
			e.Fase, e.SinSegunda, e.conSinSeg = FaseDos, t, true
		}
	}
	n := v.Una
	if usarDos {
		n = v.Dos
	}
	e.Habia = n > 0
	return e, usarDos
}

// DetectoresManos corre cada detector sobre el cuadro actual.
type DetectoresManos struct {
	Una, Dos, Busca func() []gestures.Mano
}

// SeguirCuadro hace un cuadro completo: corre lo que toca y elige las manos.
func SeguirCuadro(estado EstadoSeguimiento, t float64, aspecto float32, d DetectoresManos) (EstadoSeguimiento, []gestures.Mano, bool) {
	tocaUna, tocaDos := estado.Detectores()
	var una, dos, busca []gestures.Mano
	v := Visto{Una: NoCorrio, Dos: NoCorrio, Busca: NoCorrio}
	if tocaUna {
		una = d.Una()
		v.Una = len(una)
	}
	if tocaDos {
		dos = d.Dos()
		v.Dos = len(dos)
	}
	buscada := false
	if tocaUna && estado.DebeBuscar(t, len(una)) {
		busca = d.Busca()
		v.Busca = len(busca)
		buscada = true
	}
	v.Misma = estado.Fase == FaseSaliendo && len(una) == 1 && len(dos) == 1 && MismaMano(una[0], dos[0], aspecto)
	e, usarDos := AvanzarSeguimiento(estado, t, v)
	if usarDos {
		return e, dos, buscada
	}
	return e, una, buscada
}

type medida struct{ x, y, tam float64 }

func medir(m gestures.Mano, aspecto float32) medida {
	asp := float64(aspecto)
	a, b := m.Puntos[gestures.Muneca], m.Puntos[gestures.MedioMCP]
	tam := math.Hypot(float64(b.X-a.X)*asp, float64(b.Y-a.Y))
	return medida{x: float64(a.X+b.X) / 2 * asp, y: float64(a.Y+b.Y) / 2, tam: math.Max(tam, 0.05)}
}

func separadas(a, b medida) float64 {
	return math.Hypot(a.x-b.x, a.y-b.y) / math.Max(a.tam, b.tam)
}

// MismaMano: si dos detecciones son la misma mano (a menos de una palma).
func MismaMano(a, b gestures.Mano, aspecto float32) bool {
	return separadas(medir(a, aspecto), medir(b, aspecto)) < 1
}

// ManoConocida es la identidad de una mano entre cuadros.
type ManoConocida struct {
	Derecha bool
	Rango   int
	medida
	T float64
}

// IdentificarManos: Go reconoce cada mano por (lado, orden entre las de ese
// lado) y de ahí salen la histéresis del pellizco y la ranura del dedo. Dos
// detectores pueden dar otro lado u otro orden para la misma mano, así que el
// lado se fija al nacer la mano, nunca se repite en un cuadro y se conserva
// por cercanía. La primera mano es la que lee la L y mueve el puntero: una que
// llega va siempre detrás, aunque la que estaba esté quieta. previas es lo que
// devolvió la llamada anterior (nil al empezar).
func IdentificarManos(previas []ManoConocida, manos []gestures.Mano, t float64, aspecto float32) ([]ManoConocida, []gestures.Mano) {
	var vivas []ManoConocida
	for _, c := range previas {
		if t-c.T <= MemoriaManoMs {
			vivas = append(vivas, c)
		}
	}
	type vista struct {
		m      gestures.Mano
		medida medida
		conId  bool
		id     ManoConocida
	}
	vistas := make([]*vista, len(manos))
	for i, m := range manos {
		vistas[i] = &vista{m: m, medida: medir(m, aspecto)}
	}
	type par struct {
		v     *vista
		c     int
		costo float64
	}
	var pares []par
	for _, v := range vistas {
		for ci, c := range vivas {
			d := separadas(v.medida, c.medida)
			// El lado solo desempata cuando las manos se cruzan.
			if d <= cercaPalmas {
				costo := d
				if v.m.Derecha != c.Derecha {
					costo += 0.5
				}
				pares = append(pares, par{v, ci, costo})
			}
		}
	}
	sort.SliceStable(pares, func(i, j int) bool { return pares[i].costo < pares[j].costo })

	usadas := map[int]bool{}
	var presentes []*vista
	for _, p := range pares {
		if p.v.conId || usadas[p.c] {
			continue
		}
		usadas[p.c] = true
		p.v.conId = true
		p.v.id = ManoConocida{Derecha: vivas[p.c].Derecha, Rango: vivas[p.c].Rango}
		presentes = append(presentes, p.v)
	}
	siguiente := 0
	for _, c := range vivas {
		siguiente = max(siguiente, c.Rango+1)
	}
	for _, v := range vistas {
		if v.conId {
			continue
		}
		derecha := v.m.Derecha
		for _, o := range presentes {
			if o.id.Derecha == v.m.Derecha {
				derecha = !v.m.Derecha
				break
			}
		}
		v.conId = true
		v.id = ManoConocida{Derecha: derecha, Rango: siguiente}
		siguiente++
		presentes = append(presentes, v)
	}
	sort.SliceStable(presentes, func(i, j int) bool { return presentes[i].id.Rango < presentes[j].id.Rango })

	conocidas := make([]ManoConocida, 0, len(presentes)+len(vivas))
	salida := make([]gestures.Mano, 0, len(presentes))
	for _, v := range presentes {
		conocidas = append(conocidas, ManoConocida{Derecha: v.id.Derecha, Rango: v.id.Rango, medida: v.medida, T: t})
		m := v.m
		m.Derecha = v.id.Derecha
		salida = append(salida, m)
	}
	for _, c := range vivas {
		ya := false
		for _, o := range conocidas {
			if o.Derecha == c.Derecha {
				ya = true
				break
			}
		}
		if !ya {
			conocidas = append(conocidas, c)
		}
	}
	return conocidas, salida
}
