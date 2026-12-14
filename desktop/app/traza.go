package main

// Traza por cuadro para diagnosticar la L (11-dic). Solo se enciende con
// LAZUL_TRAZA=<archivo.jsonl>; sin la variable no hace nada.

import (
	"encoding/json"
	"os"
	"sync"
	"time"

	"github.com/Rafael088/lazul/gestures"
)

type trazaCuadro struct {
	T         string                      `json:"t"`
	Manos     int                         `json:"manos"`
	Poses     []string                    `json:"poses,omitempty"`
	Tamanos   []float64                   `json:"tamanos,omitempty"`
	Panel     []gestures.DiagnosticoPanel `json:"panel,omitempty"`
	HombroI   float32                     `json:"hombro_i"`
	HombroD   float32                     `json:"hombro_d"`
	Torso     bool                        `json:"torso"`
	Rechazos  map[string]int              `json:"rechazos,omitempty"`
	Modo      string                      `json:"modo"`
	Gesto     string                      `json:"gesto,omitempty"`
	Filtradas int                         `json:"filtradas"`
	// Muestras de cada mano y hombros en las unidades de MuestraPanel.
	Muestras []gestures.MuestraPanel              `json:"muestras,omitempty"`
	Hombros  [4]float64                           `json:"hombros"` // xi, yi, xd, yd
	Puntos   [][gestures.NumPuntos]gestures.Punto `json:"puntos,omitempty"`
	Aspecto  float32                              `json:"aspecto"`
}

var traza struct {
	once sync.Once
	mu   sync.Mutex
	enc  *json.Encoder
}

func trazar(a *App, c gestures.Cuadro, filtradas int, rechazos map[string]int, modo, gesto string, ahora time.Time) {
	traza.once.Do(func() {
		if r := os.Getenv("LAZUL_TRAZA"); r != "" {
			if f, err := os.OpenFile(r, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o600); err == nil {
				traza.enc = json.NewEncoder(f)
			}
		}
	})
	if traza.enc == nil {
		return
	}
	t := trazaCuadro{T: ahora.Format("15:04:05.000"), Manos: len(c.Manos), Torso: gestures.TorsoFiable(c.Cuerpo),
		Modo: modo, Gesto: gesto, Filtradas: filtradas, Aspecto: c.Aspecto}
	if len(rechazos) > 0 {
		t.Rechazos = map[string]int{}
		for k, v := range rechazos {
			t.Rechazos[k] = v
		}
	}
	if c.Cuerpo != nil {
		t.HombroI = c.Cuerpo.Puntos[gestures.HombroIzquierdo].Visibilidad
		t.HombroD = c.Cuerpo.Puntos[gestures.HombroDerecho].Visibilidad
		a := float64(c.Aspecto)
		hi, hd := c.Cuerpo.Puntos[gestures.HombroIzquierdo], c.Cuerpo.Puntos[gestures.HombroDerecho]
		t.Hombros = [4]float64{(float64(hi.X) - 0.5) * a, float64(hi.Y) - 0.5, (float64(hd.X) - 0.5) * a, float64(hd.Y) - 0.5}
	}
	for _, m := range c.Manos {
		t.Poses = append(t.Poses, gestures.PoseDe(m, c.Aspecto).String())
		t.Puntos = append(t.Puntos, m.Puntos)
		if mu, ok := gestures.MuestraPanelDe(m, c.Aspecto); ok {
			t.Tamanos = append(t.Tamanos, mu.Tamano)
			t.Muestras = append(t.Muestras, mu)
		}
	}
	if a.panel != nil {
		if d := a.panel.Diagnostico(c); d != nil {
			t.Panel = d.Manos
		}
	}
	traza.mu.Lock()
	_ = traza.enc.Encode(t)
	traza.mu.Unlock()
}
