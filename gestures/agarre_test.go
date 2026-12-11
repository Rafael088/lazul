package gestures

import (
	"path/filepath"
	"testing"

	"github.com/Rafael088/lazul/proto/go/lazulv1"
)

func leerToma(t *testing.T, dir, nombre string) Grabacion {
	t.Helper()
	gs, err := LeerDirectorio(filepath.Join("..", "fixtures", dir))
	if err != nil {
		t.Fatal(err)
	}
	for _, g := range gs {
		if g.Archivo == nombre {
			return g
		}
	}
	t.Fatalf("no está %s/%s", dir, nombre)
	return Grabacion{}
}

// Un puño real agarra después de SostenerPuno y una sola vez.
func TestAgarreTomaReal(t *testing.T) {
	g := leerToma(t, "gestos", "agarrar-buena-011.jsonl") // puño desde el primer cuadro
	e := NuevoEstadoAgarre(false, AjustesAgarrePorDefecto)
	var t0, tAgarre int64 = -1, -1
	n := 0
	for _, c := range g.Cuadros {
		if t0 < 0 && len(c.Manos) > 0 {
			t0 = c.TMs
		}
		var ev Evento
		e, ev = ClasificarAgarre(e, c, false)
		if ev.Gesto == lazulv1.Gesto_GESTO_AGARRAR {
			n++
			tAgarre = c.TMs
		}
	}
	if n != 1 {
		t.Fatalf("agarres = %d, quiero 1", n)
	}
	if d := tAgarre - t0; d < AjustesAgarrePorDefecto.SostenerPuno {
		t.Fatalf("agarró a los %d ms, antes del sostén de %d", d, AjustesAgarrePorDefecto.SostenerPuno)
	}
	if !e.Agarrando() {
		t.Fatal("después de agarrar tiene que seguir agarrando")
	}
	if e = e.Cancelar(); e.Agarrando() {
		t.Fatal("Cancelar no soltó")
	}
}

// Con un dedo apoyado el puño no cuenta: es un pellizco que se cerró.
func TestAgarreNoConDedoApoyado(t *testing.T) {
	g := leerToma(t, "gestos", "agarrar-buena-011.jsonl")
	e := NuevoEstadoAgarre(false, AjustesAgarrePorDefecto)
	for _, c := range g.Cuadros {
		var ev Evento
		if e, ev = ClasificarAgarre(e, c, true); ev.Gesto != lazulv1.Gesto_GESTO_NINGUNO {
			t.Fatalf("con dedo apoyado salió %v", ev.Gesto)
		}
	}
}

// Agarrando, soltar es el de dec-rwrs: el mismo resultado que Clasificar.
func TestAgarreSueltaComoTransferencia(t *testing.T) {
	g := leerToma(t, "gestos", "soltar-buena-003.jsonl")
	e := NuevoEstadoAgarre(true, AjustesAgarrePorDefecto)
	var got []Evento
	for _, c := range g.Cuadros {
		var ev Evento
		if e, ev = ClasificarAgarre(e, c, false); ev.Gesto != lazulv1.Gesto_GESTO_NINGUNO {
			got = append(got, ev)
		}
	}
	want := Reproducir(g)
	if len(got) != 1 || len(want.Emitidos) != 1 || got[0].Gesto != want.Emitidos[0] {
		t.Fatalf("agarre %v, transferencia %v", got, want.Emitidos)
	}
	if got[0].Direccion == lazulv1.Direccion_DIRECCION_NINGUNA {
		t.Fatal("soltar sin dirección")
	}
	if e.Agarrando() {
		t.Fatal("después de soltar sigue agarrando")
	}
}

// El criterio de cotejo-lxghe7 con las tomas reales: 0 agarres falsos en
// fixtures/gestos y fixtures/pellizco, y los aciertos medidos el 10-dic.
// Excepción: mandar-app-buena-005 y -007 son el gesto 4 del modo
// transferencia (no existe en el táctil) y sostienen un puño de verdad más de
// 800 ms; antes no agarraban solo porque el pellizco apoyaba un dedo al
// cerrar la mano, lo que ya no pasa (cerrandoPuno, embrague.go).
var agarreFalsoAdmitido = map[string]bool{
	"mandar-app-buena-005.jsonl": true,
	"mandar-app-buena-007.jsonl": true,
}

func TestAgarreTomasReales(t *testing.T) {
	for _, c := range []struct {
		dir             string
		agarrar, soltar int
	}{{"gestos", 29, 21}, {"pellizco", 0, 0}} {
		gs, err := LeerDirectorio(filepath.Join("..", "fixtures", c.dir))
		if err != nil {
			t.Fatal(err)
		}
		m, rs, err := MedirAgarre(gs, AjustesAgarrePorDefecto)
		if err != nil {
			t.Fatal(err)
		}
		if m.Falsos != 0 {
			for _, r := range rs {
				if r.Esperado == lazulv1.Gesto_GESTO_NINGUNO && len(r.Emitidos) > 0 && !agarreFalsoAdmitido[filepath.Base(r.Archivo)] {
					t.Errorf("%s/%s: agarre falso %v", c.dir, r.Archivo, r.Emitidos)
				}
			}
		}
		// Sin «un puño no apoya» (embrague.go) eran 5 agarres con un dedo
		// apoyado antes; con él, 3; sin apoyar al cerrar la mano, 0.
		if m.ToqueAntes > 0 {
			t.Errorf("%s: dedo apoyado antes de agarrar en %d tomas (máximo 0)", c.dir, m.ToqueAntes)
		}
		if m.Agarrar[0] < c.agarrar || m.Soltar[0] < c.soltar {
			t.Errorf("%s: AGARRAR %d/%d (mínimo %d) · SOLTAR %d/%d (mínimo %d)",
				c.dir, m.Agarrar[0], m.Agarrar[1], c.agarrar, m.Soltar[0], m.Soltar[1], c.soltar)
		}
	}
}
