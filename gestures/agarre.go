package gestures

import "github.com/Rafael088/lazul/proto/go/lazulv1"

// Agarrar y soltar dentro del modo táctil (cotejo-lxghe7). En el modo de
// transferencia el puño agarra a los 150 ms porque antes hubo una L que abre
// una ventana de 5 s (dec-rwrs). En el modo táctil no hay esa ventana: el
// modo queda encendido y el pellizco toca, y al pellizcar con el índice
// doblado MediaPipe lee un puño. Por eso aquí el puño agarra solo si:
//
//   - se sostiene SostenerPuno (800 ms) con al menos ConfianzaPuno de los
//     cuadros en puño, y
//   - no hay ningún dedo del táctil apoyado mientras tanto: un puño con el
//     dedo apoyado es un pellizco que se cerró, no un agarre. Los cuadros con
//     el dedo apoyado no cuentan para el sostén.
//
// Medido con ./dev replay -agarre sobre fixtures/gestos y fixtures/pellizco
// (docs/informes/2026-12-08-agarrar-en-tactil.md). Soltar es el de dec-rwrs
// (abrir la mano moviéndola a un lado) y lo hace Clasificar en Agarrando,
// con los mismos ajustes, así se mide y se comporta igual en los dos modos.

// AjustesAgarre son los del agarre del modo táctil.
type AjustesAgarre struct {
	SostenerPuno  int64   // ms que se sostiene el puño sin dedo apoyado
	ConfianzaPuno float64 // fracción mínima de cuadros en puño dentro del sostén
	Gracia        int64   // un hueco así no rompe el sostén
	// Soltar son los ajustes de Clasificar en Agarrando: VentanaSoltar,
	// UmbralSoltar, TiempoAgarrando y Gracia.
	Soltar Ajustes
}

// AjustesAgarrePorDefecto: 800 ms es el primer sostén con 0 agarres falsos y
// el mismo número de aciertos que 700 (con 600 agarraba un movimiento normal).
var AjustesAgarrePorDefecto = AjustesAgarre{
	SostenerPuno:  800,
	ConfianzaPuno: confianzaPuno,
	Gracia:        250,
	Soltar:        AjustesPorDefecto,
}

// EstadoAgarre es lo que recuerda el agarre entre cuadros. Es un valor, como
// Estado y EstadoTactil.
type EstadoAgarre struct {
	aj        AjustesAgarre
	puno      sosten
	bloqueado bool // tras agarrar, el puño tiene que deshacerse para volver a contar
	agarrando bool
	soltar    Estado
}

// NuevoEstadoAgarre arranca sin nada agarrado, o agarrando (para reproducir
// las tomas de SOLTAR, que empiezan con el puño ya hecho).
func NuevoEstadoAgarre(agarrando bool, aj AjustesAgarre) EstadoAgarre {
	e := EstadoAgarre{aj: aj}
	if agarrando {
		e.agarrando, e.bloqueado = true, true
		e.soltar = NuevoEstado(ModoAgarrando, e.ajustes().Soltar)
	}
	return e
}

func (e EstadoAgarre) ajustes() AjustesAgarre {
	if e.aj == (AjustesAgarre{}) {
		return AjustesAgarrePorDefecto
	}
	return e.aj
}

// Agarrando dice si hay una captura agarrada esperando el soltar.
func (e EstadoAgarre) Agarrando() bool { return e.agarrando }

// Cancelar suelta lo agarrado sin mandarlo (se apagó el modo o la cámara).
func (e EstadoAgarre) Cancelar() EstadoAgarre {
	e.agarrando = false
	e.puno = sosten{}
	return e
}

// ClasificarAgarre avanza un cuadro. c son las manos que llegan al modo
// táctil (dentro del panel); mientras se agarra, conviene pasar también las
// que salen del panel por un lado, porque soltar es mover la mano hacia el
// otro equipo. dedoApoyado dice si el táctil tiene un dedo apoyado en este
// cuadro. Devuelve AGARRAR, SOLTAR (con su dirección) o GESTO_NINGUNO; si el
// agarre vence o se abre la mano sin moverla, Agarrando pasa a false sin
// evento.
func ClasificarAgarre(e EstadoAgarre, c Cuadro, dedoApoyado bool) (EstadoAgarre, Evento) {
	aj := e.ajustes()
	if e.agarrando {
		var ev Evento
		e.soltar, ev = Clasificar(e.soltar, c)
		if ev.Gesto == lazulv1.Gesto_GESTO_SOLTAR || e.soltar.Modo() != ModoAgarrando {
			e.agarrando = false
			e.puno = sosten{}
		}
		return e, ev
	}
	esPuno := false
	if len(c.Manos) > 0 {
		esPuno = PoseDe(c.Manos[0], c.Aspecto) == PosePuno && !dedoApoyado
	}
	e.puno = e.puno.avanzar(esPuno, c.TMs, aj.Gracia)
	if !e.puno.activo {
		e.bloqueado = false
		return e, Evento{}
	}
	if e.bloqueado || !e.puno.listo(esPuno, aj.SostenerPuno) || float64(e.puno.confianza()) < aj.ConfianzaPuno {
		return e, Evento{}
	}
	ev := Evento{Gesto: lazulv1.Gesto_GESTO_AGARRAR, Confianza: e.puno.confianza()}
	e.bloqueado, e.agarrando = true, true
	e.soltar = NuevoEstado(ModoAgarrando, aj.Soltar)
	return e, ev
}
