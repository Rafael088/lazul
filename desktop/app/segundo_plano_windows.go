//go:build windows

package main

import (
	"fmt"
	"os"
	"strings"
	"unsafe"

	wruntime "github.com/wailsapp/wails/v2/pkg/runtime"
	"golang.org/x/sys/windows"
)

// argsSinFrenado: WebView2 (Chromium) frena una página escondida: temporizadores
// a 1 por segundo, el renderizador en baja prioridad y, si calcula que la
// ventana está tapada, la da por oculta. Con la ventana escondida el bucle de
// la cámara (setTimeout) se quedaba en ~1 cuadro/s. Wails pasa sus propios
// argumentos (--disable-features=msSmartScreenProtection); la variable de
// entorno de WebView2 manda sobre ellos, así que se repiten aquí.
var argsSinFrenado = []string{
	"--disable-background-timer-throttling",
	"--disable-renderer-backgrounding",
	"--disable-backgrounding-occluded-windows",
	"--disable-background-media-suspend",
	"--disable-features=CalculateNativeWinOcclusion,IntensiveWakeUpThrottling,UseEcoQoSForBackgroundProcess,msSmartScreenProtection",
}

// prepararSegundoPlano se llama antes de crear la webview. LAZUL_FRENADO=1 lo
// deja como estaba (para medir la diferencia).
func prepararSegundoPlano() bool {
	if os.Getenv("LAZUL_FRENADO") == "1" {
		return false
	}
	args := strings.Join(argsSinFrenado, " ")
	if v := os.Getenv("WEBVIEW2_ADDITIONAL_BROWSER_ARGUMENTS"); v != "" {
		args = v + " " + args
	}
	os.Setenv("WEBVIEW2_ADDITIONAL_BROWSER_ARGUMENTS", args)
	return true
}

var (
	isWindowVisibleSP = user32Aura.NewProc("IsWindowVisible")
	getWindowRectSP   = user32Aura.NewProc("GetWindowRect")
)

// ventanaVisible: si la ventana de la app está a la vista (para el registro de
// las mediciones; "" si no se sabe).
func ventanaVisible() string {
	h := buscarVentanaLazul(uint32(os.Getpid()))
	if h == 0 {
		return ""
	}
	if v, _, _ := isWindowVisibleSP.Call(h); v != 0 {
		var r rectWindows
		getWindowRectSP.Call(h, uintptr(unsafe.Pointer(&r)))
		x, _, _ := getSystemMetricsAura.Call(smXVirtualScreen)
		y, _, _ := getSystemMetricsAura.Call(smYVirtualScreen)
		if r.derecha <= int32(x) || r.abajo <= int32(y) {
			return fmt.Sprintf("visible fuera de pantalla (%d×%d px)", r.derecha-r.izquierda, r.abajo-r.arriba)
		}
		return "a la vista"
	}
	return "escondida"
}

// Cómo se quita la ventana de la vista en Windows (LAZUL_SEGUNDO_PLANO_WIN):
//
//	oculta  (por defecto) ShowWindow(SW_HIDE). Los cuadros siguen llegando;
//	        sin quitar EcoQoS (sinAhorroDeEnergia) gastaría un 15-25 % más de
//	        CPU, y el doble a los 7 min (informe 2026-12-08-segundo-plano).
//	fuera   de reserva: la ventana sigue «a la vista» para el sistema, lejos
//	        de todas las pantallas; va igual sin tocar EcoQoS.
func modoSegundoPlanoWin() string {
	if os.Getenv("LAZUL_SEGUNDO_PLANO_WIN") == "fuera" {
		return "fuera"
	}
	return "oculta"
}

const (
	smXVirtualScreen = 76
	smYVirtualScreen = 77
	hwndBottom       = 1
)

// esconderVentana quita la ventana de la vista en segundo plano.
func esconderVentana(a *App) {
	if modoSegundoPlanoWin() == "oculta" {
		wruntime.WindowHide(a.ctx)
		return
	}
	if err := a.entrada.Mostrar(a.ctx); err != nil {
		decir("aviso: segundo plano: %v; se esconde", err)
		wruntime.WindowHide(a.ctx)
		return
	}
	h := buscarVentanaLazul(uint32(os.Getpid()))
	if h == 0 {
		wruntime.WindowHide(a.ctx)
		return
	}
	x, _, _ := getSystemMetricsAura.Call(smXVirtualScreen)
	y, _, _ := getSystemMetricsAura.Call(smYVirtualScreen)
	// Lejos, a la izquierda y arriba de la pantalla virtual: ningún monitor
	// la muestra. Wails no la deja bajar de su tamaño mínimo (el del
	// indicador), así que 1 × 1 queda en 236 × 64: se aparta más que eso.
	setWindowPos.Call(h, hwndBottom, uintptr(int32(x)-4000), uintptr(int32(y)-4000), 1, 1, swpNoActivate)
}

// Windows 11 baja la velocidad (EcoQoS, «modo de eficiencia») de los
// procesos sin ventana a la vista, y Chromium hace lo mismo con su renderer
// cuando cree que está en segundo plano: el mismo MediaPipe tarda más por
// cuadro y gasta más CPU. En segundo plano se le pide al sistema que no lo
// haga con Lazul ni con sus procesos de WebView2 (se repite cada 5 s: WebView2
// puede abrir procesos nuevos). LAZUL_ECOQOS=1 lo deja como estaba.
var setProcessInformationSP = windows.NewLazySystemDLL("kernel32.dll").NewProc("SetProcessInformation")

const (
	processPowerThrottling        = 4
	powerThrottlingExecutionSpeed = 0x1
	powerThrottlingIgnoreTimer    = 0x4
)

type estadoAhorro struct{ version, control, estado uint32 }

func sinAhorroDeEnergia() int {
	if os.Getenv("LAZUL_ECOQOS") == "1" {
		return 0
	}
	n := 0
	for _, pid := range arbolProcesos() {
		h, err := windows.OpenProcess(windows.PROCESS_SET_INFORMATION, false, pid)
		if err != nil {
			continue
		}
		e := estadoAhorro{version: 1, control: powerThrottlingExecutionSpeed | powerThrottlingIgnoreTimer}
		if r, _, _ := setProcessInformationSP.Call(uintptr(h), processPowerThrottling, uintptr(unsafe.Pointer(&e)), unsafe.Sizeof(e)); r != 0 {
			n++
		}
		windows.CloseHandle(h)
	}
	return n
}
