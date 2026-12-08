package desktop

import (
	"path/filepath"
	"testing"
	"time"

	"github.com/Rafael088/lazul/gestures"
	"github.com/Rafael088/lazul/proto/go/lazulv1"
)

func pasarAgarre(a *Agarre, cs []gestures.Cuadro, t0 time.Time, encendido, apoyado bool) []gestures.Evento {
	var evs []gestures.Evento
	for _, c := range cs {
		ev := a.Cuadro(EntradaAgarre{EnPanel: c, Zona: c, Encendido: encendido, DedoApoyado: apoyado, Sesion: "s1"},
			t0.Add(time.Duration(c.TMs)*time.Millisecond))
		if ev.Gesto != lazulv1.Gesto_GESTO_NINGUNO {
			evs = append(evs, ev)
		}
	}
	return evs
}

func TestAgarreTactilAgarraYSuelta(t *testing.T) {
	ruta := filepath.Join(t.TempDir(), "r.jsonl")
	reg, err := AbrirRegistro(ruta)
	if err != nil {
		t.Fatal(err)
	}
	var disparos []Disparo
	a := &Agarre{Reg: reg, AlGesto: func(d Disparo) { disparos = append(disparos, d) }}
	t0 := time.Date(2026, 12, 8, 10, 0, 0, 0, time.UTC)
	evs := pasarAgarre(a, recorrido(t, "agarrar-buena-011,soltar-buena-003"), t0, true, false)
	if len(evs) != 2 || evs[0].Gesto != lazulv1.Gesto_GESTO_AGARRAR || evs[1].Gesto != lazulv1.Gesto_GESTO_SOLTAR {
		t.Fatalf("eventos %v, quiero AGARRAR y SOLTAR", evs)
	}
	if len(disparos) != 2 || disparos[1].Evento.Direccion == lazulv1.Direccion_DIRECCION_NINGUNA {
		t.Fatalf("disparos %+v", disparos)
	}
	if a.Agarrando() {
		t.Fatal("después de soltar sigue agarrando")
	}
	reg.Cerrar()
	var res []string
	for _, l := range deTipo(lineas(t, ruta), TipoGesto) {
		res = append(res, l.Gesto+"/"+l.Resultado)
	}
	if len(res) != 3 || res[2] != "AGARRAR/"+ActCaptura {
		t.Fatalf("líneas %v", res)
	}
	if len(deTipo(lineas(t, ruta), TipoActivacion)) != 0 {
		t.Fatal("un agarre no es una activación del modo táctil")
	}
}

func TestAgarreTactilApagadoOConDedoApoyadoNoAgarra(t *testing.T) {
	reg, err := AbrirRegistro(filepath.Join(t.TempDir(), "r.jsonl"))
	if err != nil {
		t.Fatal(err)
	}
	defer reg.Cerrar()
	t0 := time.Date(2026, 12, 8, 10, 0, 0, 0, time.UTC)
	cs := recorrido(t, "agarrar-buena-011")
	for _, c := range []struct {
		nombre             string
		encendido, apoyado bool
	}{{"apagado", false, false}, {"dedo apoyado", true, true}} {
		n := 0
		a := &Agarre{Reg: reg, AlGesto: func(Disparo) { n++ }}
		if evs := pasarAgarre(a, cs, t0, c.encendido, c.apoyado); len(evs) != 0 || n != 0 {
			t.Errorf("%s: %v", c.nombre, evs)
		}
	}
}

func TestAgarreTactilApagarCancela(t *testing.T) {
	ruta := filepath.Join(t.TempDir(), "r.jsonl")
	reg, err := AbrirRegistro(ruta)
	if err != nil {
		t.Fatal(err)
	}
	a := &Agarre{Reg: reg}
	t0 := time.Date(2026, 12, 8, 10, 0, 0, 0, time.UTC)
	cs := recorrido(t, "agarrar-buena-011")
	pasarAgarre(a, cs, t0, true, false)
	if !a.Agarrando() {
		t.Fatal("no agarró")
	}
	ultimo := cs[len(cs)-1]
	ultimo.TMs += 33
	a.Cuadro(EntradaAgarre{EnPanel: ultimo, Zona: ultimo, Encendido: false, Sesion: "s1"}, t0.Add(time.Hour))
	if a.Agarrando() {
		t.Fatal("apagar el modo no soltó lo agarrado")
	}
	reg.Cerrar()
	ls := deTipo(lineas(t, ruta), TipoGesto)
	if l := ls[len(ls)-1]; l.Resultado != ActCancelada {
		t.Fatalf("última línea %+v", l)
	}
}
