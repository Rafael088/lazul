package desktop

import (
	"sync"
	"time"

	"github.com/Rafael088/lazul/gestures"
	"github.com/Rafael088/lazul/proto/go/lazulv1"
)

// Agarre lleva agarrar y soltar entre equipos al modo táctil (cotejo-lxghe7):
// con el modo encendido, el puño sostenido sin dedo apoyado agarra la
// captura de esta pantalla y abrir la mano hacia un lado la suelta en el
// otro equipo (gestures.ClasificarAgarre). Los gestos van a AlGesto, que en
// la app es Nucleo.Disparar, como en el modo de transferencia. El gesto 4
// (mandar la app con la pinza arrastrada) no entra: en el modo táctil la
// pinza es el dedo apoyado.
type Agarre struct {
	Reg     *Registro
	AlGesto func(Disparo) // se llama sin el candado tomado; no debe bloquear
	Ajustes gestures.AjustesAgarre

	mu      sync.Mutex
	est     gestures.EstadoAgarre
	sesion  string
	act     int
	desde   time.Time
	pruebaA bool
}

func (a *Agarre) ajustes() gestures.AjustesAgarre {
	if a.Ajustes == (gestures.AjustesAgarre{}) {
		return gestures.AjustesAgarrePorDefecto
	}
	return a.Ajustes
}

// Agarrando dice si hay una captura agarrada esperando el soltar. Mientras
// tanto la app no toca con el panel ni cambia de pantalla con los tres dedos.
func (a *Agarre) Agarrando() bool {
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.est.Agarrando()
}

// EntradaAgarre es lo que la app sabe de un cuadro.
type EntradaAgarre struct {
	EnPanel     gestures.Cuadro // las manos que llegan al modo táctil
	Zona        gestures.Cuadro // las de delante del torso, aunque salgan del panel (para soltar)
	Encendido   bool            // el modo táctil está encendido (la L)
	DedoApoyado bool            // el táctil tiene un dedo apoyado
	Prueba      bool            // prueba de trabajo normal: se anota, no se manda
	Sesion      string
}

// Cuadro avanza el agarre y devuelve el gesto de este cuadro (AGARRAR,
// SOLTAR o GESTO_NINGUNO).
func (a *Agarre) Cuadro(in EntradaAgarre, ahora time.Time) gestures.Evento {
	a.mu.Lock()
	if a.sesion != in.Sesion {
		a.sesion, a.act = in.Sesion, 0
		a.est = gestures.NuevoEstadoAgarre(false, a.ajustes())
	}
	if !in.Encendido {
		if a.est.Agarrando() {
			a.cerrar(ahora, ActCancelada)
		}
		a.est = gestures.NuevoEstadoAgarre(false, a.ajustes())
		a.mu.Unlock()
		return gestures.Evento{}
	}
	c := in.EnPanel
	if a.est.Agarrando() {
		c = in.Zona
	}
	antes := a.est.Agarrando()
	var ev gestures.Evento
	a.est, ev = gestures.ClasificarAgarre(a.est, c, in.DedoApoyado)
	var disparo *Disparo
	switch ev.Gesto {
	case lazulv1.Gesto_GESTO_AGARRAR:
		a.act++
		a.desde, a.pruebaA = ahora, in.Prueba
	case lazulv1.Gesto_GESTO_SOLTAR:
	default:
		if antes && !a.est.Agarrando() {
			a.cerrar(ahora, ActCancelada) // abrió sin moverse a un lado o venció
		}
	}
	if ev.Gesto != lazulv1.Gesto_GESTO_NINGUNO {
		a.Reg.Anotar(Linea{T: ahora, Tipo: TipoGesto, Sesion: a.sesion, Gesto: nombreGesto(ev.Gesto),
			Direccion: nombreDir(ev.Direccion), Confianza: ev.Confianza, Modo: "tactil", Activacion: a.act, Prueba: a.pruebaA})
		disparo = &Disparo{Evento: ev, Activacion: a.act, Prueba: a.pruebaA, Sesion: a.sesion}
		if ev.Gesto == lazulv1.Gesto_GESTO_SOLTAR {
			a.cerrar(ahora, ActCaptura)
		}
	}
	al := a.AlGesto
	a.mu.Unlock()
	if disparo != nil && al != nil {
		al(*disparo)
	}
	return ev
}

// NombresEvento: el gesto y la dirección como los muestra la ventana
// ("AGARRAR", "SOLTAR" y "izquierda"…); "" sin gesto.
func NombresEvento(ev gestures.Evento) (gesto, direccion string) {
	if ev.Gesto == lazulv1.Gesto_GESTO_NINGUNO {
		return "", ""
	}
	return nombreGesto(ev.Gesto), nombreDir(ev.Direccion)
}

// cerrar anota cómo terminó el agarre (con el candado tomado). Va como línea
// de gesto y no de activación: las activaciones del modo táctil son las de
// la L (Resumir y Marcar las cuentan), y un agarre no es una de ellas.
func (a *Agarre) cerrar(ahora time.Time, res string) {
	a.Reg.Anotar(Linea{T: ahora, Tipo: TipoGesto, Sesion: a.sesion, Gesto: "AGARRAR", Modo: "tactil",
		Activacion: a.act, Resultado: res, Ms: ahora.Sub(a.desde).Milliseconds(), Prueba: a.pruebaA})
}

// Parar suelta lo agarrado sin mandarlo (la cámara se apagó).
func (a *Agarre) Parar(ahora time.Time) {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.est.Agarrando() {
		a.cerrar(ahora, ActInterrumpe)
	}
	a.est = gestures.NuevoEstadoAgarre(false, a.ajustes())
}
