package desktop

import (
	"strings"
	"testing"
)

func TestUnidadSystemd(t *testing.T) {
	u := UnidadSystemd("/home/ana/Mis apps/lazul", []string{"-nombre", "PC 100%"})
	for _, quiere := range []string{
		`ExecStart="/home/ana/Mis apps/lazul" -segundo-plano -nombre "PC 100%%"` + "\n",
		"WantedBy=graphical-session.target\n",
		"PartOf=graphical-session.target\n",
		"Restart=on-failure\n",
	} {
		if !strings.Contains(u, quiere) {
			t.Errorf("falta %q en:\n%s", quiere, u)
		}
	}
	if u2 := UnidadSystemd("/opt/lazul/lazul", nil); !strings.Contains(u2, "ExecStart=/opt/lazul/lazul -segundo-plano\n") {
		t.Errorf("sin espacios no hacen falta comillas:\n%s", u2)
	}
}

func TestLineaRunWindows(t *testing.T) {
	got := LineaRunWindows(`C:\Users\Ana Pérez\Lazul\lazul.exe`, []string{"-nombre", "PC Windows"})
	quiere := `"C:\Users\Ana Pérez\Lazul\lazul.exe" -segundo-plano -nombre "PC Windows"`
	if got != quiere {
		t.Fatalf("%s\nquiere %s", got, quiere)
	}
}
