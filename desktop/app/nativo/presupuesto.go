package nativo

import "time"

// PresupuestoPorDefecto es la CPU que puede gastar el proceso de Lazul con el
// motor nativo, en fracción de un núcleo. Con ffmpeg (~13 %) y la webview
// (~5 %) aparte, el total queda por debajo de un núcleo (criterio 5 de
// dec-uaex). Con el escritorio quieto el motor gasta menos y no salta nada.
//
// Por qué hace falta (cotejo-x0vidr): cuando Hyprland redibuja (la iGPU a
// ~1200 MHz: un video, el aura, una animación), la misma inferencia de un
// solo hilo tarda casi el doble (mano de 9 a 17–34 ms) aunque la CPU siga a
// 3–3,8 GHz: la iGPU comparte la caché y la memoria con la CPU. Sin tope, la
// app pasaba de un núcleo justo cuando se usa.
const PresupuestoPorDefecto = 0.65

// fpsMinimo: aunque se pase del presupuesto, nunca baja de 15 cuadros/s
// (cada ~66 ms entra uno), para que el puntero no vaya a saltos.
const intervaloMaximo = 66 * time.Millisecond

// Cuánto crédito se puede acumular (ráfaga) o deber, en segundos de CPU.
const (
	creditoMaximo = 0.15
	creditoMinimo = -0.5
)

// limitador decide si un cuadro se salta para que la CPU del proceso no pase
// de tasa núcleos de media. Es un cubo de fichas: cada segundo de pared suma
// tasa segundos de CPU y cada segundo de CPU gastado (todo el proceso) resta
// uno. Con crédito negativo el cuadro se salta, salvo que el último que pasó
// sea de hace intervaloMaximo o más. Puro: el reloj y la CPU los da quien llama.
type limitador struct {
	tasa     float64 // núcleos; <= 0 desactiva
	credito  float64
	iniciado bool
	tPrev    time.Time
	cpuPrev  float64
	ultimo   time.Time
}

// saltar recibe la hora y la CPU acumulada del proceso (en segundos) al
// llegar un cuadro, y dice si hay que saltarlo.
func (l *limitador) saltar(ahora time.Time, cpu float64) bool {
	if l.tasa <= 0 {
		return false
	}
	if !l.iniciado {
		l.iniciado, l.tPrev, l.cpuPrev, l.ultimo = true, ahora, cpu, ahora
		return false
	}
	l.credito += ahora.Sub(l.tPrev).Seconds()*l.tasa - (cpu - l.cpuPrev)
	l.tPrev, l.cpuPrev = ahora, cpu
	l.credito = min(creditoMaximo, max(creditoMinimo, l.credito))
	if l.credito >= 0 || ahora.Sub(l.ultimo) >= intervaloMaximo {
		l.ultimo = ahora
		return false
	}
	return true
}
