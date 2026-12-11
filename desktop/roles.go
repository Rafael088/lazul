package desktop

import "github.com/Rafael088/lazul/gestures"

// RepartoManos da un papel a cada mano (prototipo de dos manos, 11-dic): la
// primera que aparece es el ratón (cursor y botón) y la segunda, el táctil.
// Hyprland no deja dos dedos táctiles en dos ventanas a la vez, pero sí un
// dedo y el ratón (docs/informes/2026-12-11-dos-manos.md).
//
// Las manos se reconocen por su clave (lado y orden entre las de ese lado),
// la misma que usa Panel.Filtrar; el seguimiento ya fija el lado de cada una.
// Una mano que falta más de OlvidoMs pierde su papel. Si se va la mano ratón
// y queda la táctil, la táctil pasa a ser el ratón: con una sola mano a la
// vista siempre se maneja el cursor.
type RepartoManos struct {
	OlvidoMs int64

	raton, tactil       *gestures.ClaveMano
	vistoRaton, vistoTa int64
}

const olvidoManoMs = 400

// Repartir separa el cuadro en el de la mano ratón y el de la mano táctil.
// Las manos sin papel (una tercera) no van a ninguno.
func (r *RepartoManos) Repartir(c gestures.Cuadro) (raton, tactil gestures.Cuadro) {
	olvido := r.OlvidoMs
	if olvido <= 0 {
		olvido = olvidoManoMs
	}
	raton, tactil = c, c
	raton.Manos, tactil.Manos = nil, nil

	claves := make([]gestures.ClaveMano, len(c.Manos))
	vistos := map[bool]int{}
	presente := map[gestures.ClaveMano]int{}
	for i, m := range c.Manos {
		k := gestures.ClaveMano{Derecha: m.Derecha, N: vistos[m.Derecha]}
		vistos[m.Derecha]++
		claves[i] = k
		presente[k] = i
	}
	esta := func(k *gestures.ClaveMano) bool {
		if k == nil {
			return false
		}
		_, ok := presente[*k]
		return ok
	}
	if esta(r.raton) {
		r.vistoRaton = c.TMs
	} else if r.raton != nil && c.TMs-r.vistoRaton > olvido {
		r.raton = nil
	}
	if esta(r.tactil) {
		r.vistoTa = c.TMs
	} else if r.tactil != nil && c.TMs-r.vistoTa > olvido {
		r.tactil = nil
	}
	if r.raton == nil && r.tactil != nil {
		// La mano ratón se fue: la que queda maneja el cursor.
		r.raton, r.vistoRaton, r.tactil = r.tactil, r.vistoTa, nil
	}
	for i := range claves {
		k := claves[i]
		if (r.raton != nil && k == *r.raton) || (r.tactil != nil && k == *r.tactil) {
			continue
		}
		switch {
		case r.raton == nil:
			r.raton, r.vistoRaton = &k, c.TMs
		case r.tactil == nil:
			r.tactil, r.vistoTa = &k, c.TMs
		}
	}
	if r.raton != nil {
		if i, ok := presente[*r.raton]; ok {
			raton.Manos = []gestures.Mano{c.Manos[i]}
		}
	}
	if r.tactil != nil {
		if i, ok := presente[*r.tactil]; ok {
			tactil.Manos = []gestures.Mano{c.Manos[i]}
		}
	}
	return raton, tactil
}

// Papeles dice qué clave tiene cada papel, para el registro y la vista.
func (r *RepartoManos) Papeles() (raton, tactil *gestures.ClaveMano) {
	return r.raton, r.tactil
}
