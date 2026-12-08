package main

// Segundo plano (cotejo-a7jcjk, v0.3.0): con -segundo-plano la app no
// muestra ventana; solo el aura aparece encima de todo cuando la L enciende el
// modo táctil. Los ajustes (vista de cámara, calibrar, equipos) se abren con
// una segunda invocación —`lazul -ajustes`, o abrir Lazul otra vez— que se lo
// pide a la que ya corre por el socket de control (desktop/control.go); al
// cerrarlos la ventana vuelve a esconderse. El arranque al iniciar sesión se
// enciende y apaga con `lazul -arranque on|off` o la casilla de los ajustes.
//
// De dónde salen los cuadros con la ventana escondida:
//   - Linux: MediaPipe nativo (dec-st4s) corre en Go y no necesita la
//     webview; la cámara la enciende Go al arrancar.
//   - Windows: MediaPipe sigue en WebView2; los cuadros siguen llegando con
//     la ventana escondida, pero Windows 11 pone el proceso en «modo de
//     eficiencia» (EcoQoS) y gasta más: se le quita a Lazul y a WebView2,
//     junto con el frenado de Chromium (segundo_plano_windows.go).

import (
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"time"

	"github.com/Rafael088/lazul/desktop"
	wruntime "github.com/wailsapp/wails/v2/pkg/runtime"
)

// EstadoArranque: si la app abre sola al iniciar sesión (lo pinta la casilla).
type EstadoArranque struct {
	Disponible bool   `json:"disponible"`
	Encendido  bool   `json:"encendido"`
	Donde      string `json:"donde"` // la unidad o el valor del registro
	Error      string `json:"error,omitempty"`
}

// EventoVista avisa a la página de que Go abrió o cerró los ajustes.
const EventoVista = "lazul:vista"

// AbrirAjustes muestra la ventana con la vista de cámara (pedida por el
// socket de control, o por un emparejamiento que espera permiso).
func (a *App) AbrirAjustes() {
	a.mu.Lock()
	if a.ctx == nil {
		a.ajustesPendientes = true
		a.mu.Unlock()
		return
	}
	a.mu.Unlock()
	if a.entrada == nil || a.entrada.Mostrar(a.ctx) != nil {
		wruntime.WindowShow(a.ctx)
	}
	wruntime.WindowUnminimise(a.ctx)
	// Hyprland aplica la regla de la ventana (tamaño del indicador) al
	// mapearla: el tamaño de los ajustes va después.
	time.Sleep(150 * time.Millisecond)
	a.VistaCamara(true)
	wruntime.WindowShow(a.ctx)
	wruntime.EventsEmit(a.ctx, EventoVista, true)
	decir("ajustes abiertos")
}

// ordenControl atiende lo que llega por el socket de control.
func (a *App) ordenControl(orden string) {
	switch orden {
	case desktop.OrdenAjustes:
		decir("control: abrir los ajustes")
		a.AbrirAjustes()
	case desktop.OrdenEsconder:
		decir("control: esconder los ajustes")
		a.VistaCamara(false)
		if a.ctx != nil {
			wruntime.EventsEmit(a.ctx, EventoVista, false)
		}
	case desktop.OrdenSalir:
		decir("control: salir")
		a.Salir()
	}
}

// Arranque enciende o apaga abrir Lazul (en segundo plano) al iniciar sesión.
func (a *App) Arranque(on bool) string {
	var err error
	if on {
		err = arranqueEncender(a.argsArranque)
	} else {
		err = arranqueApagar()
	}
	if err != nil {
		decir("arranque: %v", err)
		return err.Error()
	}
	a.mu.Lock()
	a.arranque = nil
	a.mu.Unlock()
	decir("arranque al iniciar sesión: %v", on)
	return ""
}

// estadoArranque: el del sistema, como mucho cada 5 s.
func (a *App) estadoArranque(ahora time.Time) *EstadoArranque {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.arranque == nil || ahora.Sub(a.arranqueLeido) > 5*time.Second {
		e := arranqueEstado()
		a.arranque, a.arranqueLeido = &e, ahora
	}
	return a.arranque
}

// ordenArranque atiende `lazul -arranque on|off|estado` sin abrir la app.
func ordenArranque(que string, args []string, w io.Writer) error {
	switch que {
	case "on":
		if err := arranqueEncender(args); err != nil {
			return err
		}
	case "off":
		if err := arranqueApagar(); err != nil {
			return err
		}
	case "estado":
	default:
		return fmt.Errorf("-arranque: %q no es on, off ni estado", que)
	}
	e := arranqueEstado()
	switch {
	case !e.Disponible:
		fmt.Fprintf(w, "arranque al iniciar sesión: no disponible en este sistema (%s)\n", e.Error)
	case e.Encendido:
		fmt.Fprintf(w, "arranque al iniciar sesión: encendido (%s)\n", e.Donde)
	default:
		fmt.Fprintf(w, "arranque al iniciar sesión: apagado\n")
	}
	return nil
}

// manejadorApp: lo que sirve Go a la página aparte de los archivos: la
// cámara de Linux (/camara/cuadro) y, para medir sin nadie, el clip de
// LAZUL_CLIP para la webview (/prueba/clip).
type manejadorApp struct {
	cam  http.Handler
	clip string
}

func (m manejadorApp) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if m.clip != "" && r.URL.Path == "/prueba/clip" {
		http.ServeFile(w, r, m.clip)
		return
	}
	if m.cam != nil {
		m.cam.ServeHTTP(w, r)
		return
	}
	http.NotFound(w, r)
}

// clipWebview: LAZUL_CLIP para la webview (Windows), si existe.
func clipWebview() (string, error) {
	clip := os.Getenv("LAZUL_CLIP")
	if clip == "" {
		return "", nil
	}
	if _, err := os.Stat(clip); err != nil {
		return "", fmt.Errorf("LAZUL_CLIP: %w", err)
	}
	return clip, nil
}

var errArranqueNoDisponible = errors.New("solo Linux (systemd de usuario) y Windows")
