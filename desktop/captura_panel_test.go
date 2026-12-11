package desktop

import (
	"context"
	"testing"

	"github.com/Rafael088/lazul/platform"
)

type capturaFalsa struct{ usado string }

func (c *capturaFalsa) Capture(context.Context) (platform.Imagen, error) {
	c.usado = "foco"
	return platform.Imagen{}, nil
}

func (c *capturaFalsa) CaptureDisplay(_ context.Context, d platform.Display) (platform.Imagen, error) {
	c.usado = d.Name
	return platform.Imagen{}, nil
}

// Agarrar captura el monitor del panel aunque el foco esté en otro.
func TestCapturaDelPanelUsaElMonitorDelPanel(t *testing.T) {
	f := &capturaFalsa{}
	hay := true
	c := capturaDelPanel{base: f, monitor: f, pantalla: func() (platform.Display, bool) {
		return platform.Display{Name: "DP-1"}, hay
	}}
	if _, err := c.Capture(context.Background()); err != nil || f.usado != "DP-1" {
		t.Fatalf("capturó %q (err %v), quería DP-1", f.usado, err)
	}
	hay = false
	if _, err := c.Capture(context.Background()); err != nil || f.usado != "foco" {
		t.Fatalf("sin monitor del panel capturó %q (err %v), quería el del foco", f.usado, err)
	}
}
