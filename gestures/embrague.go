package gestures

import (
	"math"
	"sort"
)

// Embrague (modelo de manipulación directa, dec-fa72): el pellizco pulgar-
// índice es el botón del ratón. Mientras está cerrado se agarra; al abrirlo
// se suelta, así el regreso de la mano no cuenta como parte del arrastre.
//
// Tres reglas salen de las tomas reales de fixtures/pellizco:
//
//   - El pellizco solo cuenta si empieza dentro del panel calibrado. En 38 s
//     de movimiento normal hubo 16 pellizcos involuntarios y los 16 empezaron
//     fuera; uno que empieza fuera y entra se ignora hasta soltarlo.
//   - El pellizco parpadea: 29 veces se abrió uno o dos cuadros en medio de un
//     arrastre a 15 fps. Para soltar se exigen 3 cuadros abiertos y 250 ms
//     (las dos cosas: a fps bajos manda el tiempo y a fps altos, los cuadros),
//     así un parpadeo no corta el arrastre. Para apoyar, dos niveles
//     (cotejo-lgbapm): un pellizco muy cerrado (por debajo de UmbralFirme)
//     apoya desde el primer cuadro, para que cuente el tap rápido; uno tibio
//     espera 3 cuadros cerrados seguidos, porque un cierre tibio de uno o dos
//     cuadros es el parpadeo y no un toque. Y el dedo cae en el ancla, donde
//     apuntaba la mano abierta (cotejo-uy84og).
//   - Un puño no apoya (cotejo-lxghe7): al cerrar la mano para agarrar la
//     captura (agarre.go), el pulgar pasa por la punta del índice y el dedo
//     apoyado bloqueaba el agarre. Sin esto salían 22 de 34 agarres reales,
//     5 con un dedo apoyado antes; con esto, 27 y 3. Las 145 tomas de
//     fixtures/pellizco dan la misma PRECISIÓN, TEMBLOR y RETRASO.
//     Tampoco apoya la mano que se está cerrando (cerrandoPuno): en las
//     tomas de fixtures/pellizco el pellizco que toca lleva al menos uno de
//     medio, anular o meñique estirado (69 de 70 apoyos, avance ≥ 0,60
//     palmas), y los apoyos al cerrar el puño de fixtures/gestos los llevan
//     todos recogidos (≤ 0,47; 12 de 12). En vivo, el 10-dic, cada agarre
//     tocaba antes de agarrar.
//   - Un solo dedo a la vez: mientras una mano pellizca, la otra no se
//     arma (sin zoom de dos manos, decisión del dueño del 23-nov). Al
//     soltar, el pellizco que se movió es un arrastre en el eje que más
//     se movió.
//
// La apertura y el estado de cada mano salen de MedidorPellizco (pellizco.go):
// aquí no se duplica el umbral ni la histéresis.

// FaseEmbrague es lo que ve el aura: la mano está fuera del panel, dentro sin
// agarrar, o agarrando (el botón virtual está pulsado).
type FaseEmbrague string

const (
	EmbragueFuera     FaseEmbrague = "fuera"
	EmbragueDentro    FaseEmbrague = "dentro"
	EmbragueAgarrando FaseEmbrague = "agarrando"
)

// DireccionArrastre es el eje dominante del desplazamiento agarrado.
type DireccionArrastre string

const (
	ArrastreArriba    DireccionArrastre = "arriba"
	ArrastreAbajo     DireccionArrastre = "abajo"
	ArrastreIzquierda DireccionArrastre = "izquierda"
	ArrastreDerecha   DireccionArrastre = "derecha"
)

// AjustesEmbrague reúne los umbrales del embrague. CuadrosParaSoltar y
// MsParaSoltar se exigen juntos: el que tarde más decide, así el parpadeo no
// corta el arrastre ni con fps altos ni con fps bajos.
type AjustesEmbrague struct {
	Pellizco          AjustesPellizco
	CuadrosParaSoltar int
	MsParaSoltar      int64
	// CuadrosParaApoyar es cuántos cuadros seguidos tiene que estar cerrado
	// un pellizco tibio que empezó dentro para armarse: un cierre de un solo
	// cuadro (el parpadeo) no apoya el dedo. Uno por debajo de
	// Pellizco.UmbralFirme apoya sin esperar.
	CuadrosParaApoyar int
	// MsAncla: el dedo cae donde estaba el puntero en el último cuadro con
	// la mano abierta, si fue hace como mucho este tiempo. Cerrar el
	// pellizco mueve la palma y el puntero; sin ancla, el dedo cae donde
	// quedó la palma al cerrar y no donde se apuntaba. 0 lo apaga.
	MsAncla         int64
	DistanciaMinima float64 // en unidades del panel (0 a 1)
}

var AjustesEmbraguePorDefecto = AjustesEmbrague{
	Pellizco:          AjustesPellizcoPorDefecto,
	CuadrosParaSoltar: 3,
	MsParaSoltar:      250,
	CuadrosParaApoyar: 3,
	MsAncla:           400,
	// Un arrastre tiene que mover al menos un 15 % del panel: así un
	// pellizco involuntario que apenas se desplaza no cuenta.
	DistanciaMinima: 0.15,
}

// Arrastre es un pellizco que se movió y se soltó.
type Arrastre struct {
	Direccion DireccionArrastre `json:"direccion"`
	Distancia float64           `json:"distancia"`
	DX        float64           `json:"dx"`
	DY        float64           `json:"dy"`
}

// ManoArmada es una mano con el pellizco agarrado en este cuadro. Clave la
// identifica entre cuadros (el lado y, si hay dos del mismo lado, el orden),
// así que la misma clave en dos resultados es la misma mano; X e Y son su
// posición en el panel (puede salirse del rectángulo mientras el pellizco
// sigue armado).
type ManoArmada struct {
	Clave ClaveMano `json:"clave"`
	X     float64   `json:"x"`
	Y     float64   `json:"y"`
}

// ResultadoEmbrague es el estado de un cuadro y los gestos que terminaron en
// él.
type ResultadoEmbrague struct {
	TMs      int64        `json:"t_ms"`
	Fase     FaseEmbrague `json:"fase"`
	Dentro   bool         `json:"dentro"`
	TienePos bool         `json:"tiene_pos"`
	// ManosArmadas es cuántas manos tienen el pellizco agarrado: 0 o 1. Con
	// una, el dedo virtual (o el botón de respaldo) está apoyado.
	ManosArmadas int `json:"manos_armadas"`
	// Armadas es cada una de esas manos con su clave y su posición, ordenadas
	// por clave para que el orden no cambie entre cuadros. ToquesDe las usa
	// para mantener un dedo por mano.
	Armadas  []ManoArmada `json:"armadas,omitempty"`
	X        float64      `json:"x"`
	Y        float64      `json:"y"`
	Arrastre *Arrastre    `json:"arrastre,omitempty"`
}

// estadoManoEmbrague sigue una mano entre cuadros. La clave es la misma que
// usa MedidorPellizco (lado y orden), así la histéresis y el embrague hablan
// de la misma mano.
type estadoManoEmbrague struct {
	clave         ClaveMano
	cerrada       bool
	armada        bool // el pellizco empezó dentro del panel
	pendiente     bool // empezó dentro y espera CuadrosParaApoyar
	cerrados      int  // cuadros seguidos cerrado
	inicio        PuntoPanel
	ultima        PuntoPanel
	inicioGesto   PuntoPanel
	ultimaGesto   PuntoPanel
	tienePos      bool
	abiertos      int
	ultimoCerrado int64
	// ancla: posición con la mano abierta del todo y su tiempo; desfase:
	// lo que se suma a la palma mientras el dedo está apoyado.
	ancla    PuntoPanel
	tAncla   int64
	hayAncla bool
	desfase  PuntoPanel
}

// MedidorEmbrague convierte los cuadros de la cámara en fase y arrastres. Es puro respecto de la cámara: la misma entrada da la misma salida.
type MedidorEmbrague struct {
	Calibracion CalibracionPanel
	Ajustes     AjustesEmbrague

	pellizco *MedidorPellizco
	manos    map[ClaveMano]*estadoManoEmbrague
	panel    map[ClaveMano]*MapeadorPanel
}

// NuevoMedidorEmbrague arranca con la calibración del panel.
// Los umbrales del pellizco salen de la calibración (los del dueño si se
// midieron).
func NuevoMedidorEmbrague(c CalibracionPanel) *MedidorEmbrague {
	aj := AjustesEmbraguePorDefecto
	aj.Pellizco = c.AjustesPellizco()
	return NuevoMedidorEmbragueCon(c, aj)
}

func NuevoMedidorEmbragueCon(c CalibracionPanel, aj AjustesEmbrague) *MedidorEmbrague {
	if aj == (AjustesEmbrague{}) {
		aj = AjustesEmbraguePorDefecto
	}
	return &MedidorEmbrague{
		Calibracion: c,
		Ajustes:     aj,
		pellizco:    NuevoMedidorPellizco(aj.Pellizco),
		manos:       map[ClaveMano]*estadoManoEmbrague{},
		panel:       map[ClaveMano]*MapeadorPanel{},
	}
}

type manoMedida struct {
	clave      ClaveMano
	estado     EstadoPellizco
	pos        PuntoPanel
	gesto      PuntoPanel
	dentro     bool
	dentroReal bool
	ok         bool
	// puno: la mano es un puño (PosePuno) o se está cerrando en uno (medio,
	// anular y meñique sin estirar). Un pellizco que espera apoyar no se arma
	// así: al cerrar la mano para agarrar (agarre.go) el pulgar pasa por la
	// punta del índice y apoyaba un dedo sin querer.
	puno bool
}

// Cuadro avanza el embrague con las manos de un cuadro. Devuelve la fase y
// los gestos que terminan en este cuadro.
func (m *MedidorEmbrague) Cuadro(c Cuadro) ResultadoEmbrague {
	estados := m.pellizco.Cuadro(c.Manos, c.Aspecto)

	vistos := map[bool]int{}
	medidas := make([]manoMedida, len(c.Manos))
	presentes := make(map[ClaveMano]bool, len(c.Manos))
	for i, mano := range c.Manos {
		clave := ClaveMano{Derecha: mano.Derecha, N: vistos[mano.Derecha]}
		vistos[mano.Derecha]++
		presentes[clave] = true
		md := manoMedida{clave: clave, estado: estados[i], puno: cerrandoPuno(medir(mano, c.Aspecto))}
		if muestra, ok := MuestraPanelDe(mano, c.Aspecto); ok {
			mapa := m.panel[clave]
			if mapa == nil {
				mapa = NuevoMapeadorPanel(m.Calibracion)
				m.panel[clave] = mapa
			}
			md.pos, md.gesto, md.dentro = mapa.mapear(muestra)
			_, md.dentroReal = m.Calibracion.Mapear(muestra)
			md.ok = true
		}
		medidas[i] = md
	}

	var soltadas []*estadoManoEmbrague
	for _, md := range medidas {
		if est := m.actualizar(md, c.TMs); est != nil {
			soltadas = append(soltadas, est)
		}
	}
	// Una mano que desaparece cuenta como cuadro abierto: si se va y vuelve
	// enseguida con el pellizco cerrado, el arrastre sigue; si no vuelve, el
	// botón se suelta para que no quede pulsado.
	for clave, est := range m.manos {
		if !presentes[clave] {
			delete(m.panel, clave)
			if soltada := m.abrir(est, c.TMs); soltada != nil {
				soltadas = append(soltadas, soltada)
			}
		}
	}

	armadas := make([]*estadoManoEmbrague, 0, 2)
	for _, est := range m.manos {
		if est.armada {
			armadas = append(armadas, est)
		}
	}
	// m.manos es un mapa: sin ordenar, dos manos que empiezan a la vez
	// cambiarían de orden entre cuadros (y de ranura en ToquesDe).
	sort.Slice(armadas, func(i, j int) bool {
		return antesQue(armadas[i].clave, armadas[j].clave)
	})

	r := ResultadoEmbrague{TMs: c.TMs, ManosArmadas: len(armadas)}
	for _, est := range armadas {
		r.Armadas = append(r.Armadas, ManoArmada{
			Clave: est.clave,
			X:     est.ultima.X + est.desfase.X,
			Y:     est.ultima.Y + est.desfase.Y,
		})
	}
	for _, est := range soltadas {
		if a := m.arrastreDe(est); a != nil && r.Arrastre == nil {
			r.Arrastre = a
		}
	}

	m.completarResultado(medidas, armadas, &r)
	return r
}

// actualizar aplica el cuadro a una mano presente. Devuelve la mano si el
// pellizco acaba de soltarse.
func (m *MedidorEmbrague) actualizar(md manoMedida, t int64) *estadoManoEmbrague {
	est := m.manos[md.clave]
	if est == nil {
		est = &estadoManoEmbrague{clave: md.clave}
		m.manos[md.clave] = est
	}
	if md.estado.Cerrado {
		if !est.cerrada {
			// Empieza un pellizco. Solo se arma si empieza dentro del panel;
			// si empieza fuera, se queda sin agarrar hasta que se suelte.
			est.cerrada = true
			est.abiertos = 0
			est.cerrados = 0
			// Con otra mano ya agarrando tampoco: un solo dedo a la vez.
			est.pendiente = !est.armada && md.dentroReal && !m.otraArmada(est.clave)
		}
		est.cerrados++
		if est.pendiente && m.otraArmada(est.clave) {
			// Las dos empezaron a la vez: gana la que se armó primero.
			est.pendiente = false
		}
		if est.pendiente && md.puno {
			// Un puño no apoya: se vuelven a contar los cuadros cerrados.
			// Con el dedo ya apoyado no cambia nada (el arrastre sigue
			// aunque el índice se doble).
			est.cerrados = 0
		}
		if est.pendiente && !md.puno && (est.cerrados >= m.Ajustes.CuadrosParaApoyar || m.firme(md.estado)) {
			est.pendiente = false
			est.armada = true
			est.inicio = md.pos
			est.ultima = md.pos
			est.inicioGesto = md.gesto
			est.ultimaGesto = md.gesto
			est.tienePos = md.ok
			est.desfase = PuntoPanel{}
			if md.ok && m.anclaVigente(est, t) {
				est.desfase = PuntoPanel{X: est.ancla.X - md.pos.X, Y: est.ancla.Y - md.pos.Y}
			}
		}
		if est.armada && md.ok {
			est.ultima = md.pos
			est.ultimaGesto = md.gesto
			est.tienePos = true
		}
		est.ultimoCerrado = t
		return nil
	}

	// La mano está abierta (o trae una apertura suficiente para la
	// histéresis): cuenta para soltar, pero no borra la posición del último
	// cuadro agarrado, que es la que cierra el arrastre.
	if md.ok && md.dentro && float64(md.estado.Apertura) >= m.Ajustes.Pellizco.UmbralAbrir {
		est.ancla, est.tAncla, est.hayAncla = md.pos, t, true
	}
	est.cerrada = false
	est.pendiente = false
	return m.abrir(est, t)
}

// otraArmada dice si alguna mano distinta de clave tiene el pellizco agarrado.
func (m *MedidorEmbrague) otraArmada(clave ClaveMano) bool {
	for c, est := range m.manos {
		if c != clave && est.armada {
			return true
		}
	}
	return false
}

// firme dice si el pellizco está tan cerrado que apoya sin esperar a
// CuadrosParaApoyar: el tap rápido dura uno o dos cuadros (~66 ms a 30 fps,
// ~130 ms a 15 fps) y con tres no llegaba a contar.
func (m *MedidorEmbrague) firme(e EstadoPellizco) bool {
	f := m.Ajustes.Pellizco.UmbralFirme
	return f > 0 && float64(e.Apertura) < f
}

// anclaVigente dice si la mano tiene un ancla reciente (MsAncla).
func (m *MedidorEmbrague) anclaVigente(est *estadoManoEmbrague, t int64) bool {
	return m.Ajustes.MsAncla > 0 && est.hayAncla && t-est.tAncla <= m.Ajustes.MsAncla
}

// abrir suma un cuadro abierto y suelta cuando se cumplen los dos umbrales.
func (m *MedidorEmbrague) abrir(est *estadoManoEmbrague, t int64) *estadoManoEmbrague {
	if !est.armada {
		return nil
	}
	est.abiertos++
	if est.abiertos < m.Ajustes.CuadrosParaSoltar || t-est.ultimoCerrado < m.Ajustes.MsParaSoltar {
		return nil
	}
	est.armada = false
	est.cerrada = false
	est.abiertos = 0
	return est
}

// antesQue ordena las claves: primero la izquierda de la persona y, dentro
// del mismo lado, por orden de aparición.
func antesQue(a, b ClaveMano) bool {
	if a.Derecha != b.Derecha {
		return !a.Derecha
	}
	return a.N < b.N
}

// arrastreDe clasifica el desplazamiento agarrado de una mano soltada.
func (m *MedidorEmbrague) arrastreDe(est *estadoManoEmbrague) *Arrastre {
	if !est.tienePos {
		return nil
	}
	dx := est.ultimaGesto.X - est.inicioGesto.X
	dy := est.ultimaGesto.Y - est.inicioGesto.Y
	d := math.Hypot(dx, dy)
	if d < m.Ajustes.DistanciaMinima {
		return nil
	}
	a := &Arrastre{Distancia: d, DX: dx, DY: dy}
	if math.Abs(dx) >= math.Abs(dy) {
		if dx > 0 {
			a.Direccion = ArrastreDerecha
		} else {
			a.Direccion = ArrastreIzquierda
		}
	} else {
		if dy > 0 {
			a.Direccion = ArrastreAbajo
		} else {
			a.Direccion = ArrastreArriba
		}
	}
	return a
}

// completarResultado elige la mano del puntero (la que agarra, si hay una) y
// deja la fase que lee el aura.
func (m *MedidorEmbrague) completarResultado(medidas []manoMedida, armadas []*estadoManoEmbrague, r *ResultadoEmbrague) {
	var elegida *manoMedida
	var desfase PuntoPanel
	for i := range medidas {
		if elegida == nil {
			elegida = &medidas[i]
		}
		for _, est := range armadas {
			if est.clave == medidas[i].clave {
				elegida = &medidas[i]
				desfase = est.desfase
			}
		}
	}
	if elegida != nil {
		r.Dentro = elegida.dentro
		if elegida.ok {
			// Agarrando, el puntero es el dedo: palma más el desfase del ancla.
			r.TienePos, r.X, r.Y = true, elegida.pos.X+desfase.X, elegida.pos.Y+desfase.Y
			// Cerrando el pellizco (ya no abierta del todo y sin armar), el
			// puntero se queda en el ancla: lo que se mueve la palma al
			// cerrar no mueve lo que la persona apuntó.
			if est := m.manos[elegida.clave]; est != nil && len(armadas) == 0 && m.anclaVigente(est, r.TMs) &&
				float64(elegida.estado.Apertura) < m.Ajustes.Pellizco.UmbralAbrir {
				r.X, r.Y = est.ancla.X, est.ancla.Y
			}
		}
	} else if len(armadas) == 1 && armadas[0].tienePos {
		// La mano que agarra desapareció: el puntero se queda donde estaba y
		// el botón sigue pulsado hasta que se cumpla el soltar.
		a := armadas[0]
		r.TienePos, r.X, r.Y = true, a.ultima.X+a.desfase.X, a.ultima.Y+a.desfase.Y
	}
	if len(armadas) > 0 {
		r.Fase = EmbragueAgarrando
	} else if r.Dentro {
		r.Fase = EmbragueDentro
	} else {
		r.Fase = EmbragueFuera
	}
}

// Parar suelta todo y olvida las manos: se usa al apagar la cámara o al
// recalibrar, para no dejar el botón pulsado.
func (m *MedidorEmbrague) Parar() {
	m.pellizco = NuevoMedidorPellizco(m.Ajustes.Pellizco)
	m.manos = map[ClaveMano]*estadoManoEmbrague{}
	m.panel = map[ClaveMano]*MapeadorPanel{}
}

// cerrandoPuno: la mano es un puño o va hacia uno, porque ni el medio, ni el
// anular, ni el meñique están estirados. El pellizco del táctil se hace con
// alguno de ellos estirado (como el «OK»); al cerrar la mano, ninguno.
func cerrandoPuno(r rasgos) bool {
	if r.pose == PosePuno {
		return true
	}
	return r.ext[1] <= dedoEstirado && r.ext[2] <= dedoEstirado && r.ext[3] <= dedoEstirado
}
