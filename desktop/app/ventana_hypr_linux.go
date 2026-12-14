//go:build linux

package main

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"strings"
)

// En Hyprland la regla de la ventana (clase lazul, tamaño del indicador) no
// deja que la app se agrande sola: WindowSetSize no cambia nada y la vista de
// cámara quedaba en 236 × 64. Se le pide a Hyprland con hl.dsp.window.resize,
// center y move, solo sobre la ventana de este proceso.

type posHypr struct{ x, y int }

// hyprVentana devuelve dónde está la ventana de este proceso (ok=false si no
// es Hyprland o no está mapeada).
func hyprVentana() (posHypr, bool) {
	if os.Getenv("HYPRLAND_INSTANCE_SIGNATURE") == "" {
		return posHypr{}, false
	}
	out, err := exec.Command("hyprctl", "clients", "-j").Output()
	if err != nil {
		return posHypr{}, false
	}
	var cs []struct {
		PID int    `json:"pid"`
		At  [2]int `json:"at"`
	}
	if json.Unmarshal(out, &cs) != nil {
		return posHypr{}, false
	}
	for _, c := range cs {
		if c.PID == os.Getpid() {
			return posHypr{c.At[0], c.At[1]}, true
		}
	}
	return posHypr{}, false
}

func hyprDispatch(lua string) {
	sel := fmt.Sprintf("window = \"pid:%d\"", os.Getpid())
	_ = exec.Command("hyprctl", "eval", strings.ReplaceAll(lua, "%s", sel)).Run()
}

// hyprAjustes agranda y centra (abrir) o devuelve al indicador en antes
// (cerrar). Devuelve la posición que tenía al abrir.
func hyprAjustes(abrir bool, ancho, alto int, antes posHypr, hayAntes bool) (posHypr, bool) {
	pos, ok := hyprVentana()
	if !ok {
		return posHypr{}, false
	}
	if abrir {
		hyprDispatch(fmt.Sprintf("hl.dispatch(hl.dsp.window.resize({ x = %d, y = %d, %%s })); hl.dispatch(hl.dsp.window.center({ %%s }))", ancho, alto))
		return pos, true
	}
	hyprDispatch(fmt.Sprintf("hl.dispatch(hl.dsp.window.resize({ x = %d, y = %d, %%s }))", ancho, alto))
	if hayAntes {
		hyprDispatch(fmt.Sprintf("hl.dispatch(hl.dsp.window.move({ x = %d, y = %d, %%s }))", antes.x, antes.y))
	}
	return posHypr{}, false
}
