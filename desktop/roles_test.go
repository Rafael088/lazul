package desktop

import (
	"testing"

	"github.com/Rafael088/lazul/gestures"
)

func manoLado(derecha bool, x float32) gestures.Mano {
	var m gestures.Mano
	m.Derecha = derecha
	for i := range m.Puntos {
		m.Puntos[i] = gestures.Punto{X: x, Y: .5}
	}
	return m
}

func cuadroManos(t int64, manos ...gestures.Mano) gestures.Cuadro {
	return gestures.Cuadro{TMs: t, Aspecto: 16.0 / 9, Manos: manos}
}

func ladoDe(c gestures.Cuadro) string {
	if len(c.Manos) == 0 {
		return "-"
	}
	if c.Manos[0].Derecha {
		return "der"
	}
	return "izq"
}

func TestRepartoPrimeraManoEsRaton(t *testing.T) {
	var r RepartoManos
	izq, der := manoLado(false, .3), manoLado(true, .7)
	pasos := []struct {
		c             gestures.Cuadro
		raton, tactil string
	}{
		{cuadroManos(0, izq), "izq", "-"},          // la primera en llegar es el ratón
		{cuadroManos(33, izq, der), "izq", "der"},  // la segunda, el táctil
		{cuadroManos(66, der, izq), "izq", "der"},  // el orden del detector no cambia los papeles
		{cuadroManos(99, der), "-", "der"},         // la ratón falta un momento: conserva el papel
		{cuadroManos(132, izq, der), "izq", "der"}, // y vuelve a su papel
	}
	for i, p := range pasos {
		ra, ta := r.Repartir(p.c)
		if ladoDe(ra) != p.raton || ladoDe(ta) != p.tactil {
			t.Fatalf("paso %d: ratón %s táctil %s, quería %s %s", i, ladoDe(ra), ladoDe(ta), p.raton, p.tactil)
		}
	}
}

func TestRepartoSeVaElRatonYLaOtraTomaElCursor(t *testing.T) {
	var r RepartoManos
	izq, der := manoLado(false, .3), manoLado(true, .7)
	r.Repartir(cuadroManos(0, der))
	r.Repartir(cuadroManos(33, der, izq)) // der ratón, izq táctil
	ra, ta := r.Repartir(cuadroManos(600, izq))
	if ladoDe(ra) != "izq" || ladoDe(ta) != "-" {
		t.Fatalf("tras irse la ratón: ratón %s táctil %s", ladoDe(ra), ladoDe(ta))
	}
	// Vuelve la derecha: ahora es la segunda, así que es el táctil.
	ra, ta = r.Repartir(cuadroManos(633, izq, der))
	if ladoDe(ra) != "izq" || ladoDe(ta) != "der" {
		t.Fatalf("al volver: ratón %s táctil %s", ladoDe(ra), ladoDe(ta))
	}
}

func TestRepartoSinManosOlvidaTodo(t *testing.T) {
	var r RepartoManos
	r.Repartir(cuadroManos(0, manoLado(true, .5)))
	r.Repartir(cuadroManos(1000))
	ra, ta := r.Papeles()
	if ra != nil || ta != nil {
		t.Fatalf("sin manos 1 s siguen los papeles: %v %v", ra, ta)
	}
	c, _ := r.Repartir(cuadroManos(1033, manoLado(false, .5)))
	if ladoDe(c) != "izq" {
		t.Fatalf("la nueva primera mano no es el ratón: %s", ladoDe(c))
	}
}
