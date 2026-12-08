package gestures

import (
	"sort"
	"strings"

	"github.com/Rafael088/lazul/proto/go/lazulv1"
)

// Medición del agarre del modo táctil: cada toma pasa por lo mismo que en la
// app con el modo encendido (filtro del panel, embrague y ClasificarAgarre).
// Las tomas de fixtures/pellizco traen su panel; las de fixtures/gestos no,
// y se les pone uno de casi toda la imagen (panelToda) a la profundidad
// mediana de la propia toma: así el embrague apoya el dedo en sus pinzas como
// lo haría en la app.

// panelToda: el panel que se supone en una toma sin calibrar.
var panelToda = Panel{X0: 0.05, Y0: 0.05, X1: 0.95, Y1: 0.95}

// CalibracionAgarre es la calibración con que se reproduce una toma para el
// agarre: la suya si la trae, la de panelToda si no.
func CalibracionAgarre(g Grabacion, tamano float64) (CalibracionPanel, error) {
	if g.Cabecera.Panel == nil {
		p := panelToda
		g.Cabecera.Panel = &p
		if g.Cabecera.Ancho <= 0 || g.Cabecera.Alto <= 0 {
			g.Cabecera.Ancho, g.Cabecera.Alto = 640, 480
		}
		tamano = TamanoMedianoPellizco([]Grabacion{g})
	}
	return CalibracionDeToma(g, tamano)
}

// PasoAgarre es lo que pasa en un cuadro de la reproducción.
type PasoAgarre struct {
	Evento      Evento
	DedoApoyado bool
}

// ReproducirAgarre pasa g como la app: el embrague ve las manos del panel y
// dice si hay un dedo apoyado; ClasificarAgarre recibe las manos del panel y,
// agarrando, las de toda la imagen. f se llama en cada cuadro (puede ser nil).
func ReproducirAgarre(g Grabacion, cal CalibracionPanel, aj AjustesAgarre, f func(Cuadro, PasoAgarre)) []Evento {
	filtro := filtroPanelApp{cal: cal}
	med := NuevoMedidorEmbrague(cal)
	e := NuevoEstadoAgarre(g.Esperado == lazulv1.Gesto_GESTO_SOLTAR, aj)
	var evs []Evento
	for _, c := range g.Cuadros {
		enPanel := filtro.cuadro(c)
		r := med.Cuadro(enPanel)
		apoyado := r.ManosArmadas > 0
		entrada := enPanel
		if e.Agarrando() {
			entrada = c
		}
		var ev Evento
		e, ev = ClasificarAgarre(e, entrada, apoyado)
		if ev.Gesto != lazulv1.Gesto_GESTO_NINGUNO {
			evs = append(evs, ev)
		}
		if f != nil {
			f(c, PasoAgarre{Evento: ev, DedoApoyado: apoyado})
		}
	}
	return evs
}

// ResultadoAgarre de una toma.
type ResultadoAgarre struct {
	Archivo  string
	Esperado lazulv1.Gesto // AGARRAR, SOLTAR o NINGUNO (el resto de tomas)
	Emitidos []lazulv1.Gesto
	// ToqueAntes: en una toma de AGARRAR, el táctil apoyó un dedo antes del
	// agarre (al cerrar la mano, el pulgar pasó por la punta del índice).
	ToqueAntes bool
}

// Acierto: el gesto esperado una sola vez y nada más; sin gesto, nada.
func (r ResultadoAgarre) Acierto() bool {
	if r.Esperado == lazulv1.Gesto_GESTO_NINGUNO {
		return len(r.Emitidos) == 0
	}
	return len(r.Emitidos) == 1 && r.Emitidos[0] == r.Esperado
}

// MedicionAgarre suma una carpeta de tomas.
type MedicionAgarre struct {
	Agarrar, Soltar [2]int // aciertos, tomas
	ToqueAntes      int    // tomas de AGARRAR con un dedo apoyado antes del agarre
	Negativas       int    // tomas que no piden agarrar ni soltar
	Falsos          int    // agarres o soltares en esas tomas
	// PorClase: falsos y tomas por clase (el gesto de la toma, su clase de
	// negativo o su toma táctil).
	PorClase map[string][2]int
}

func claseAgarre(g Grabacion) string {
	switch {
	case g.Cabecera.Toma != "":
		return g.Cabecera.Toma
	case g.Esperado != lazulv1.Gesto_GESTO_NINGUNO:
		return strings.ToLower(strings.TrimPrefix(g.Esperado.String(), "GESTO_"))
	case g.Cabecera.Negativo != "":
		return g.Cabecera.Negativo
	}
	return "otro"
}

// MedirAgarre reproduce cada toma con el agarre del modo táctil.
func MedirAgarre(gs []Grabacion, aj AjustesAgarre) (MedicionAgarre, []ResultadoAgarre, error) {
	m := MedicionAgarre{PorClase: map[string][2]int{}}
	tam := TamanoMedianoPellizco(gs)
	var rs []ResultadoAgarre
	for _, g := range gs {
		cal, err := CalibracionAgarre(g, tam)
		if err != nil {
			return m, nil, err
		}
		r := ResultadoAgarre{Archivo: g.Archivo, Esperado: g.Esperado}
		if r.Esperado != lazulv1.Gesto_GESTO_AGARRAR && r.Esperado != lazulv1.Gesto_GESTO_SOLTAR {
			r.Esperado = lazulv1.Gesto_GESTO_NINGUNO
		}
		apoyo := false
		for _, ev := range ReproducirAgarre(g, cal, aj, func(_ Cuadro, p PasoAgarre) {
			if p.Evento.Gesto == lazulv1.Gesto_GESTO_AGARRAR && apoyo && r.Esperado == lazulv1.Gesto_GESTO_AGARRAR {
				r.ToqueAntes = true
			}
			if p.DedoApoyado {
				apoyo = true
			}
		}) {
			r.Emitidos = append(r.Emitidos, ev.Gesto)
		}
		switch r.Esperado {
		case lazulv1.Gesto_GESTO_AGARRAR:
			m.Agarrar[1]++
			if r.Acierto() {
				m.Agarrar[0]++
			}
			if r.ToqueAntes {
				m.ToqueAntes++
			}
		case lazulv1.Gesto_GESTO_SOLTAR:
			m.Soltar[1]++
			if r.Acierto() {
				m.Soltar[0]++
			}
		default:
			m.Negativas++
			m.Falsos += len(r.Emitidos)
			c := m.PorClase[claseAgarre(g)]
			c[0] += len(r.Emitidos)
			c[1]++
			m.PorClase[claseAgarre(g)] = c
		}
		rs = append(rs, r)
	}
	sort.Slice(rs, func(i, j int) bool { return rs[i].Archivo < rs[j].Archivo })
	return m, rs, nil
}
