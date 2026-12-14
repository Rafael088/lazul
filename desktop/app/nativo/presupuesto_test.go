package nativo

import (
	"testing"
	"time"
)

// simular pasa n segundos de cámara a 30 cuadros/s por el limitador; cada
// cuadro que pasa cuesta costo segundos de CPU y el resto del proceso gasta
// fondo núcleos. Devuelve los cuadros procesados por segundo y la CPU media.
func simular(tasa, costo, fondo float64, segundos int) (fps, cpu float64) {
	l := limitador{tasa: tasa}
	t0 := time.Unix(1000, 0)
	var gastado float64
	procesados := 0
	n := segundos * 30
	for i := 0; i < n; i++ {
		ahora := t0.Add(time.Duration(i) * time.Second / 30)
		gastado += fondo / 30
		if !l.saltar(ahora, gastado) {
			procesados++
			gastado += costo
		}
	}
	return float64(procesados) / float64(segundos), gastado / float64(segundos)
}

func TestPresupuestoQuietoNoSalta(t *testing.T) {
	// Escritorio quieto: mano 9 ms + Pose, ~35 % de núcleo. Nada se salta.
	fps, cpu := simular(PresupuestoPorDefecto, .012, .05, 20)
	if fps < 29.9 {
		t.Fatalf("con la CPU dentro del presupuesto saltó cuadros: %.1f cuadros/s (CPU %.2f)", fps, cpu)
	}
}

func TestPresupuestoFrenadoNoPasaDelTope(t *testing.T) {
	// Escritorio redibujando: 30 ms por cuadro (sin tope, 95 % de núcleo).
	fps, cpu := simular(PresupuestoPorDefecto, .030, .05, 20)
	if cpu > PresupuestoPorDefecto+.02 {
		t.Fatalf("CPU %.2f núcleos, por encima del presupuesto %.2f", cpu, PresupuestoPorDefecto)
	}
	if fps < 15 || fps > 29 {
		t.Fatalf("%.1f cuadros/s: debería saltar algunos sin bajar de 15", fps)
	}
}

func TestPresupuestoNuncaBajaDe15(t *testing.T) {
	// Tan lento que ni a 15/s cabe: se queda en 15 (el puntero no va a saltos).
	fps, _ := simular(PresupuestoPorDefecto, .080, .05, 20)
	if fps < 14.9 {
		t.Fatalf("%.1f cuadros/s: bajó del mínimo de 15", fps)
	}
}

func TestPresupuestoCeroNoLimita(t *testing.T) {
	fps, _ := simular(0, .080, .05, 5)
	if fps < 29.9 {
		t.Fatalf("sin presupuesto saltó cuadros: %.1f", fps)
	}
}
