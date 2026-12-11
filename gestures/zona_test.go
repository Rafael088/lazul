package gestures

import "testing"

func cuerpoPrueba() *Cuerpo {
	var c Cuerpo
	for _, p := range []struct {
		i    int
		x, y float32
	}{
		{HombroIzquierdo, .30, .25},
		{HombroDerecho, .70, .25},
		{CaderaIzquierda, .35, .75},
		{CaderaDerecha, .65, .75},
	} {
		c.Puntos[p.i] = PuntoCuerpo{X: p.x, Y: p.y, Visibilidad: .99}
	}
	return &c
}

func manoEn(x, y float32) Mano {
	var m Mano
	for _, i := range []int{Muneca, IndiceMCP, MedioMCP, AnularMCP, MeniqueMCP} {
		m.Puntos[i] = Punto{X: x, Y: y}
	}
	return m
}

func TestFiltrarPorTorsoSoloDejaLaPalmaDelante(t *testing.T) {
	c := Cuadro{Aspecto: 4.0 / 3.0, Cuerpo: cuerpoPrueba(), Manos: []Mano{
		manoEn(.50, .50), // delante del torso
		manoEn(.50, .10), // rascándose la cabeza
		manoEn(.90, .45), // señalando a un lado
		manoEn(.50, .90), // brazo abajo
	}}
	filtrado, rechazadas := FiltrarPorTorso(c)
	if len(filtrado.Manos) != 1 || rechazadas != 3 {
		t.Fatalf("manos dentro %d, rechazadas %d", len(filtrado.Manos), rechazadas)
	}
	if filtrado.Manos[0].Puntos[Muneca].Y != .50 {
		t.Fatalf("dejó la mano equivocada: %+v", filtrado.Manos[0])
	}
}

func TestFiltrarPorTorsoFallaCerradoSinPoseFiable(t *testing.T) {
	c := Cuadro{Manos: []Mano{manoEn(.5, .5)}}
	if filtrado, rechazadas := FiltrarPorTorso(c); len(filtrado.Manos) != 0 || rechazadas != 1 {
		t.Fatalf("sin cuerpo: manos %d, rechazadas %d", len(filtrado.Manos), rechazadas)
	}

	c.Cuerpo = cuerpoPrueba()
	c.Cuerpo.Puntos[HombroIzquierdo].Visibilidad = .2
	if filtrado, rechazadas := FiltrarPorTorso(c); len(filtrado.Manos) != 0 || rechazadas != 1 {
		t.Fatalf("pose dudosa: manos %d, rechazadas %d", len(filtrado.Manos), rechazadas)
	}
}

// Sentado frente al PC, Pose no ve las caderas: el torso se estima bajando
// desde los hombros y sigue rechazando la cabeza, los lados y el regazo.
func TestFiltrarPorTorsoSentadoSinCaderas(t *testing.T) {
	c := Cuadro{Aspecto: 4.0 / 3.0, Cuerpo: cuerpoPrueba(), Manos: []Mano{
		manoEn(.50, .60), // delante del pecho
		manoEn(.50, .10), // rascándose la cabeza
		manoEn(.90, .45), // señalando a un lado
		manoEn(.50, .98), // sobre el regazo, bajo el torso estimado
	}}
	c.Cuerpo.Puntos[CaderaIzquierda].Visibilidad = .1
	c.Cuerpo.Puntos[CaderaDerecha].Y = 1.3 // fuera de cuadro
	filtrado, rechazadas := FiltrarPorTorso(c)
	if len(filtrado.Manos) != 1 || rechazadas != 3 || filtrado.Manos[0].Puntos[Muneca].Y != .60 {
		t.Fatalf("manos dentro %d, rechazadas %d: %+v", len(filtrado.Manos), rechazadas, filtrado.Manos)
	}
	if !TorsoFiable(c.Cuerpo) {
		t.Fatal("con los dos hombros el torso debe ser fiable")
	}
}

// cuerpoConCara: hombros en y=.40 (x .35–.65), nariz en (.50,.20), boca a
// y=.24 y orejas en x .44–.56. La barbilla estimada queda en y=.24+2,5·.04=.34.
func cuerpoConCara() *Cuerpo {
	c := cuerpoPrueba()
	for _, p := range []struct {
		i    int
		x, y float32
	}{
		{Nariz, .50, .20}, {BocaIzquierda, .48, .24}, {BocaDerecha, .52, .24},
		{OrejaIzquierda, .44, .19}, {OrejaDerecha, .56, .19},
		{HombroIzquierdo, .35, .40}, {HombroDerecho, .65, .40},
	} {
		c.Puntos[p.i] = PuntoCuerpo{X: p.x, Y: p.y, Visibilidad: .99}
	}
	return c
}

func TestFiltrarCaraQuitaLaBarbilla(t *testing.T) {
	c := Cuadro{Aspecto: 4.0 / 3.0, Cuerpo: cuerpoConCara(), Manos: []Mano{
		manoEn(.50, .30), // la barbilla tomada por una mano
		manoEn(.55, .26), // la mandíbula
		manoEn(.50, .50), // una mano de verdad delante del pecho
		manoEn(.70, .30), // a la altura de la cara, pero a un lado
	}}
	var f FiltroCara
	filtrado, quitadas := f.Cuadro(c)
	if quitadas != 2 || len(filtrado.Manos) != 2 {
		t.Fatalf("quitadas %d, quedan %d", quitadas, len(filtrado.Manos))
	}
	if filtrado.Manos[0].Puntos[Muneca].Y != .50 || filtrado.Manos[1].Puntos[Muneca].X != .70 {
		t.Fatalf("quedaron las manos equivocadas: %+v", filtrado.Manos)
	}
}

// Sin la boca o la nariz no hay cara: no se quita nada (Pose a ciegas no
// puede borrar una mano de verdad).
func TestFiltrarCaraSinCaraNoQuitaNada(t *testing.T) {
	cuerpo := cuerpoConCara()
	cuerpo.Puntos[BocaIzquierda].Visibilidad = .1
	c := Cuadro{Cuerpo: cuerpo, Manos: []Mano{manoEn(.50, .30)}}
	var f FiltroCara
	if _, quitadas := f.Cuadro(c); quitadas != 0 {
		t.Fatalf("sin boca fiable quitó %d", quitadas)
	}
	var g FiltroCara
	if _, quitadas := g.Cuadro(Cuadro{Manos: []Mano{manoEn(.50, .30)}}); quitadas != 0 {
		t.Fatalf("sin Pose quitó %d", quitadas)
	}
}

// Sin orejas, el ancho de la cara sale de los hombros.
func TestFiltrarCaraSinOrejasUsaLosHombros(t *testing.T) {
	cuerpo := cuerpoConCara()
	cuerpo.Puntos[OrejaIzquierda].Visibilidad = .1
	c := Cuadro{Cuerpo: cuerpo, Manos: []Mano{manoEn(.52, .30), manoEn(.62, .30)}}
	var f FiltroCara
	filtrado, quitadas := f.Cuadro(c)
	if quitadas != 1 || filtrado.Manos[0].Puntos[Muneca].X != .62 {
		t.Fatalf("quitadas %d, quedan %+v", quitadas, filtrado.Manos)
	}
}

// La mano de verdad que pasa por delante de la cara sigue contando: venía de
// fuera. Mientras cruza, la barbilla (que aparece dentro) no se cuela, y al
// irse la mano la barbilla tampoco hereda su sitio.
func TestFiltroCaraDejaPasarLaManoQueCruza(t *testing.T) {
	var f FiltroCara
	barbilla := manoEn(.50, .31)
	for i, x := range []float32{.80, .70, .62, .56, .50, .44, .38, .30, .20} {
		c := Cuadro{TMs: int64(i) * 66, Cuerpo: cuerpoConCara(), Manos: []Mano{manoEn(x, .30), barbilla}}
		filtrado, quitadas := f.Cuadro(c)
		if len(filtrado.Manos) != 1 || quitadas != 1 || filtrado.Manos[0].Puntos[Muneca].X != x {
			t.Fatalf("cuadro %d (x=%.2f): quedan %+v, quitadas %d", i, x, filtrado.Manos, quitadas)
		}
	}
	// La mano se fue: la barbilla sola sigue fuera.
	c := Cuadro{TMs: 700, Cuerpo: cuerpoConCara(), Manos: []Mano{barbilla}}
	if _, quitadas := f.Cuadro(c); quitadas != 1 {
		t.Fatal("la barbilla se coló al irse la mano")
	}
}

// Una mano que aparece delante de la cara cuenta en cuanto sale de ella.
func TestFiltroCaraManoQueApareceDentroCuentaAlSalir(t *testing.T) {
	var f FiltroCara
	for i, y := range []float32{.28, .32, .38, .36, .30} {
		c := Cuadro{TMs: int64(i) * 66, Cuerpo: cuerpoConCara(), Manos: []Mano{manoEn(.50, y)}}
		filtrado, _ := f.Cuadro(c)
		quiero := i >= 2
		if (len(filtrado.Manos) == 1) != quiero {
			t.Fatalf("cuadro %d (y=%.2f): aceptada %v, quería %v", i, y, len(filtrado.Manos) == 1, quiero)
		}
	}
}
