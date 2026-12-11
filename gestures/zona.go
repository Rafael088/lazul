package gestures

import "math"

// visibilidadTorsoMin evita que una conjetura de Pose abra el control. El
// modelo entrega 0..1; 0,5 conserva oclusiones leves y rechaza puntos que no
// está viendo de forma fiable.
const visibilidadTorsoMin = .5

type punto2 struct{ x, y float64 }

// centroPalma usa solo muñeca y nudillos. Las puntas pueden estar sobre la
// cabeza o señalando fuera aunque la palma siga delante del torso.
func centroPalma(m Mano) punto2 {
	indices := [...]int{Muneca, IndiceMCP, MedioMCP, AnularMCP, MeniqueMCP}
	var p punto2
	for _, i := range indices {
		p.x += float64(m.Puntos[i].X)
		p.y += float64(m.Puntos[i].Y)
	}
	p.x /= float64(len(indices))
	p.y /= float64(len(indices))
	return p
}

// largoTorso es cuánto baja el torso desde los hombros, en anchos de hombro,
// cuando Pose no ve las caderas (sentado frente al PC las tapa el escritorio
// o quedan fuera de cuadro). Un adulto mide de hombros a cadera ~1,25 veces
// el ancho de hombros.
const largoTorso = 1.25

func puntosTorso(c *Cuerpo) ([4]punto2, bool) { return puntosTorsoAspecto(c, 0) }

// puntosTorsoAspecto da el cuadrilátero hombros-caderas. Si las caderas no
// son fiables pero los dos hombros sí, las estima bajando desde los hombros
// en perpendicular, con el aspecto de la imagen para que el ángulo recto sea
// en píxeles (4:3 si no se sabe).
func puntosTorsoAspecto(c *Cuerpo, aspecto float32) ([4]punto2, bool) {
	var q [4]punto2
	if c == nil {
		return q, false
	}
	fiable := func(i int) (punto2, bool) {
		p := c.Puntos[i]
		if p.Visibilidad < visibilidadTorsoMin || p.X < 0 || p.X > 1 || p.Y < 0 || p.Y > 1 {
			return punto2{}, false
		}
		return punto2{float64(p.X), float64(p.Y)}, true
	}
	hi, ok1 := fiable(HombroIzquierdo)
	hd, ok2 := fiable(HombroDerecho)
	if !ok1 || !ok2 {
		return q, false
	}
	// El orden dibuja el cuadrilátero: hombro izq. → hombro der. → cadera
	// der. → cadera izq. Funciona igual si la imagen está espejada.
	cd, ok3 := fiable(CaderaDerecha)
	ci, ok4 := fiable(CaderaIzquierda)
	if ok3 && ok4 {
		return [4]punto2{hi, hd, cd, ci}, true
	}
	a := float64(aspecto)
	if a <= 0 {
		a = 4.0 / 3.0
	}
	// En píxeles (x por el aspecto), la perpendicular a los hombros que
	// apunta hacia abajo de la imagen.
	wx, wy := (hd.x-hi.x)*a, hd.y-hi.y
	nx, ny := -wy, wx
	if ny < 0 {
		nx, ny = -nx, -ny
	}
	nx, ny = nx*largoTorso/a, ny*largoTorso
	return [4]punto2{hi, hd, {hd.x + nx, hd.y + ny}, {hi.x + nx, hi.y + ny}}, true
}

// TorsoFiable permite distinguir «Pose no encontró un cuerpo» de «sí hay
// cuerpo pero la mano está fuera» al registrar una evitada.
func TorsoFiable(c *Cuerpo) bool {
	_, ok := puntosTorso(c)
	return ok
}

func cruz(a, b, p punto2) float64 {
	return (b.x-a.x)*(p.y-a.y) - (b.y-a.y)*(p.x-a.x)
}

// dentroConvexo acepta puntos en el borde y cuadriláteros vistos en sentido
// horario o antihorario.
func dentroConvexo(p punto2, q [4]punto2) bool {
	var signo int
	for i := range q {
		z := cruz(q[i], q[(i+1)%len(q)], p)
		if z > 1e-9 {
			if signo < 0 {
				return false
			}
			signo = 1
		} else if z < -1e-9 {
			if signo > 0 {
				return false
			}
			signo = -1
		}
	}
	return signo != 0
}

// ManoDelanteDelTorso dice si el centro de la palma cae en el cuadrilátero
// hombros-caderas. Pose y Hand usan el mismo fotograma y coordenadas 0..1,
// así que no hay que transformar ni comparar sus escalas Z incompatibles.
func ManoDelanteDelTorso(m Mano, cuerpo *Cuerpo) bool {
	torso, ok := puntosTorso(cuerpo)
	return ok && dentroConvexo(centroPalma(m), torso)
}

// FiltrarPorTorso devuelve una copia superficial del cuadro que conserva
// solo las manos delante del torso y cuántas rechazó. Sin caderas fiables
// (sentado), el torso se estima desde los hombros. Si Pose no ve los dos
// hombros, rechaza todas las manos: una pérdida de Pose no puede activar nada.
func FiltrarPorTorso(c Cuadro) (Cuadro, int) {
	filtrado := c
	filtrado.Manos = make([]Mano, 0, len(c.Manos))
	torso, ok := puntosTorsoAspecto(c.Cuerpo, c.Aspecto)
	for _, mano := range c.Manos {
		if ok && dentroConvexo(centroPalma(mano), torso) {
			filtrado.Manos = append(filtrado.Manos, mano)
		}
	}
	return filtrado, len(c.Manos) - len(filtrado.Manos)
}

// La cara: MediaPipe Hands confunde a veces la barbilla o la mandíbula con
// una mano y, si cae dentro del panel, movía el puntero (10-dic). La zona va
// de oreja a oreja y de la nariz hacia arriba hasta la barbilla, que Pose no
// da: se estima bajando desde la boca barbillaBajoBoca veces lo que hay de la
// nariz a la boca (en una cara la boca queda a un tercio de la nariz a la
// barbilla, o sea 2 veces; con margen, 2,5).
const (
	barbillaBajoBoca = 2.5
	// margenCara ensancha la zona por cada lado, en anchos de cara (de oreja
	// a oreja): la mandíbula sobresale un poco de las orejas al girar.
	margenCara = 0.1
	// caraSinOrejas: sin las dos orejas, el ancho de la cara se toma como
	// esta fracción del ancho de hombros.
	caraSinOrejas = 0.45
)

// zonaCara da el rectángulo de la cara en coordenadas de la imagen. Exige la
// nariz y la boca fiables; sin ellas no hay zona y no se descarta nada.
func zonaCara(c *Cuerpo) (min, max punto2, ok bool) {
	if c == nil {
		return min, max, false
	}
	fiable := func(i int) (punto2, bool) {
		p := c.Puntos[i]
		if p.Visibilidad < visibilidadTorsoMin {
			return punto2{}, false
		}
		return punto2{float64(p.X), float64(p.Y)}, true
	}
	nariz, ok1 := fiable(Nariz)
	bi, ok2 := fiable(BocaIzquierda)
	bd, ok3 := fiable(BocaDerecha)
	if !ok1 || !ok2 || !ok3 {
		return min, max, false
	}
	bocaY := (bi.y + bd.y) / 2
	bajada := bocaY - nariz.y
	if bajada <= 0 {
		return min, max, false
	}
	var izq, der float64
	oi, ok4 := fiable(OrejaIzquierda)
	od, ok5 := fiable(OrejaDerecha)
	switch {
	case ok4 && ok5:
		izq, der = math.Min(oi.x, od.x), math.Max(oi.x, od.x)
	default:
		hi, ok6 := fiable(HombroIzquierdo)
		hd, ok7 := fiable(HombroDerecho)
		if !ok6 || !ok7 {
			return min, max, false
		}
		medio := math.Abs(hd.x-hi.x) * caraSinOrejas / 2
		izq, der = nariz.x-medio, nariz.x+medio
	}
	m := (der - izq) * margenCara
	return punto2{izq - m, nariz.y - bajada}, punto2{der + m, bocaY + barbillaBajoBoca*bajada}, true
}

// FiltroCara quita las manos que aparecen sobre la cara (la barbilla tomada
// por una mano) sin perder la mano de verdad que pasa por delante: una mano
// en la zona de la cara cuenta si sigue a una mano aceptada hace poco (a
// menos de radioSeguirCara, una por una), porque venía de fuera. La barbilla
// nace dentro de la zona y no sigue a ninguna. Una mano que aparece delante
// de la cara cuenta en cuanto sale de ella.
type FiltroCara struct {
	previas []palmaSeguida // palmas aceptadas en el último cuadro con manos
	tPrevio int64
}

// palmaSeguida: dónde estaba una palma aceptada y cuánto se movió en el
// cuadro anterior, para buscarla donde va a estar (al cruzar por encima de la
// barbilla, la más cercana a la posición vieja puede ser la barbilla).
type palmaSeguida struct{ p, v punto2 }

const (
	// radioSeguirCara: cuánto puede moverse la palma entre dos cuadros y
	// seguir siendo la misma mano (en unidades de la imagen; a 15 fps un
	// barrido rápido mueve ~0,1).
	radioSeguirCara = 0.15
	// msSeguirCara: una mano que se pierde uno o dos cuadros sigue valiendo
	// como «venía de fuera».
	msSeguirCara = 300
)

// Cuadro filtra c y dice cuántas manos quitó.
func (f *FiltroCara) Cuadro(c Cuadro) (Cuadro, int) {
	if c.TMs-f.tPrevio > msSeguirCara {
		f.previas = nil
	}
	min, max, hayCara := zonaCara(c.Cuerpo)
	palmas := make([]punto2, len(c.Manos))
	for i, m := range c.Manos {
		palmas[i] = centroPalma(m)
	}
	// Cada palma previa justifica a una sola mano: la más cercana primero.
	sigue := make([]bool, len(c.Manos))
	de := make([]int, len(c.Manos)) // qué palma previa sigue cada mano
	usada := make([]bool, len(f.previas))
	for {
		mejor, mi, pj := radioSeguirCara, -1, -1
		for i, p := range palmas {
			if sigue[i] {
				continue
			}
			for j, q := range f.previas {
				if d := math.Hypot(p.x-q.p.x-q.v.x, p.y-q.p.y-q.v.y); !usada[j] && d <= mejor {
					mejor, mi, pj = d, i, j
				}
			}
		}
		if mi < 0 {
			break
		}
		sigue[mi], usada[pj] = true, true
		de[mi] = pj
	}
	filtrado := c
	filtrado.Manos = make([]Mano, 0, len(c.Manos))
	var aceptadas []palmaSeguida
	for i, m := range c.Manos {
		p := palmas[i]
		enCara := hayCara && p.x >= min.x && p.x <= max.x && p.y >= min.y && p.y <= max.y
		if enCara && !sigue[i] {
			continue
		}
		filtrado.Manos = append(filtrado.Manos, m)
		ps := palmaSeguida{p: p}
		if sigue[i] {
			q := f.previas[de[i]].p
			ps.v = punto2{p.x - q.x, p.y - q.y}
		}
		aceptadas = append(aceptadas, ps)
	}
	if len(c.Manos) > 0 {
		f.previas, f.tPrevio = aceptadas, c.TMs
	}
	return filtrado, len(c.Manos) - len(filtrado.Manos)
}
