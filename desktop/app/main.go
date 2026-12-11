// Lazul (v0.2.0): el indicador de escritorio.
// Por defecto la ventana es una píldora pequeña en una esquina: muestra si
// el modo táctil está activo y destella el gesto reconocido. La vista de la
// cámara queda como opción para acomodarse (botón o Ctrl+Mayús+C) y la app
// arranca con la cámara encendida aunque su vista esté apagada. En Linux y
// Windows abre por defecto el modo táctil local (el pellizco toca la pantalla
// virtual y los otros gestos actúan sobre la ventana con foco);
// el modo de transferencia anterior sigue disponible con -modo transferencia.
//
// En Linux la cámara la abre ffmpeg en un proceso aparte (dec-7tgj) y
// MediaPipe Hand y Pose Landmarker corren dentro de este proceso, con
// libmediapipe (desktop/app/nativo, dec-st4s); la webview queda para el
// indicador y la vista de la cámara. En Windows (y en Linux con -mediapipe
// webview) la webview abre la cámara, corre MediaPipe y le pasa los puntos a
// Go. Las dos fuentes entran al mismo recorrido: la zona torso+panel filtra antes de gestures.Clasificar
// (modo táctil) y el Enrutador (0.1.0). La lógica está en desktop (con
// pruebas); esto es solo la ventana y los enlaces. Cómo usarla:
// desktop/README.md.
//
//	lazul [-nombre N] [-camara auto|webview|proceso|no] [-dispositivo /dev/video0]
//	      [-modo auto|tactil|transferencia] [-manos busca|dos]
//	      [-mediapipe auto|nativo|webview]
//	      [-estado DIR] [-escucha :53317] [-abrir=false] [-mdns=false]
//
// Para medir sin nadie delante (./dev app e2e): -reproducir graba1,graba2 pasa
// grabaciones de fixtures/gestos en vez de la cámara; -mostrar-codigo abre el
// emparejamiento al arrancar; -emparejar-con HOST:PUERTO -codigo N empareja
// solo; -permitir HUELLA da el permiso solo a esa huella; -duracion cierra.
package main

import (
	"context"
	"embed"
	"errors"
	"flag"
	"fmt"
	"io"
	"io/fs"
	"maps"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
	"sync"
	"syscall"
	"time"

	"github.com/Rafael088/lazul/core"
	"github.com/Rafael088/lazul/desktop"
	"github.com/Rafael088/lazul/desktop/app/nativo"
	"github.com/Rafael088/lazul/gestures"
	"github.com/Rafael088/lazul/platform"
	"github.com/Rafael088/lazul/platform/real"
	"github.com/wailsapp/wails/v2"
	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/options/assetserver"
	"github.com/wailsapp/wails/v2/pkg/options/linux"
	"github.com/wailsapp/wails/v2/pkg/options/windows"
	wruntime "github.com/wailsapp/wails/v2/pkg/runtime"
)

//go:embed all:frontend
var assets embed.FS

// salida: stdout, o el archivo de -salida (en Windows, con -H windowsgui,
// no hay consola).
var salida io.Writer = os.Stdout

var muSalida sync.Mutex

func decir(f string, a ...any) {
	muSalida.Lock()
	defer muSalida.Unlock()
	fmt.Fprintf(salida, "%s "+f+"\n", append([]any{time.Now().Format("15:04:05.000")}, a...)...)
}

// Config la lee la página al arrancar.
type Config struct {
	Camara     string `json:"camara"` // webview | proceso | no
	Reproducir bool   `json:"reproducir"`
	SO         string `json:"so"`
	Registro   string `json:"registro"`
	Modo       string `json:"modo"` // tactil | transferencia
	Manos      string `json:"manos"`
	Motor      string `json:"motor"` // dónde corre MediaPipe: nativo | webview
	// Clip: la webview reproduce LAZUL_CLIP (/prueba/clip) en vez de abrir
	// la cámara (Windows, para medir sin nadie delante).
	Clip bool `json:"clip"`
	// SegundoPlano: sin ventana a la vista; los ajustes se abren con
	// `lazul -ajustes` y al cerrarlos la ventana se esconde.
	SegundoPlano bool `json:"segundo_plano"`
}

// Valores de -manos (los mismos de frontend/seguimiento.mjs).
const (
	manosBusca = nativo.ManosBusca // sigue una y busca la segunda cada ~0,5 s
	manosDos   = nativo.ManosDos   // siempre numHands 2
)

// Dónde corre MediaPipe (-mediapipe y Config.Motor).
const (
	motorNativo  = "nativo"  // en este proceso, con libmediapipe (Linux)
	motorWebview = "webview" // en la página (Windows, o para comparar en Linux)
)

// Solicitud de emparejamiento esperando a la persona.
type Solicitud struct {
	Nombre string `json:"nombre"`
	Huella string `json:"huella"`
	resp   chan bool
}

// Estado es lo que la página pinta cada medio segundo.
type Estado struct {
	Red       desktop.EstadoRed      `json:"red"`
	Vista     desktop.Vista          `json:"vista"`
	Indicador desktop.VistaIndicador `json:"indicador"`
	Panel     desktop.EstadoPanel    `json:"panel"`
	Iman      *desktop.EstadoIman    `json:"iman,omitempty"`
	Permiso   *Solicitud             `json:"permiso"`
	Prueba    bool                   `json:"prueba"`
	FPS       float64                `json:"fps"`
	ConMano   float64                `json:"con_mano"`  // fracción de cuadros con mano (últimos 5 s)
	EnZona    float64                `json:"en_zona"`   // fracción con una mano aceptada por torso y panel
	CPUCore   float64                `json:"cpu_core"`  // 100 = un núcleo entero (app y descendientes)
	CPUTotal  float64                `json:"cpu_total"` // porcentaje como el monitor del sistema
	ManoMs    float64                `json:"mano_ms"`
	PoseMs    float64                `json:"pose_ms"`
	Manos     float64                `json:"manos_media"`
	PoseCada  float64                `json:"pose_cada"`
	Evitadas  map[string]int         `json:"evitadas"`
	Camara    string                 `json:"camara"`  // error de la cámara, si hay
	Ajustes   bool                   `json:"ajustes"` // la vista de ajustes está abierta (la página se sincroniza)
	Arranque  *EstadoArranque        `json:"arranque,omitempty"`
}

type App struct {
	ctx    context.Context
	cfg    Config
	nucleo *desktop.Nucleo
	flujo  flujoCamara
	reg    *desktop.Registro
	cap    fuenteCamara
	panel  *desktop.Panel
	// Prototipo de dos manos (LAZUL_DOS_MANOS=1): la primera mano es el
	// ratón (panel, sin táctil) y la segunda el táctil (panelTactil, sin
	// cursor). docs/informes/2026-12-11-dos-manos.md.
	panelTactil *desktop.Panel
	reparto     desktop.RepartoManos
	// borde apaga general:resize_on_border de Hyprland mientras el panel
	// está encendido (nil donde el sistema no lo ofrece).
	borde   *desktop.Borde
	aura    *Aura
	entrada entradaVentana
	// pruebaActivo (LAZUL_PRUEBA_ACTIVO) arranca con la L encendida para medir
	// sin nadie delante: «aura» sin puntero ni toques, «puntero» con el
	// puntero y el imán pero sin toques. Vacío en la app real.
	pruebaActivo string
	// pantallas decide qué monitor controla el panel (tres dedos y foco).
	pantallas *desktop.Pantallas
	// filtroCara quita la barbilla tomada por una mano (solo en cuadro()).
	filtroCara gestures.FiltroCara
	// iman es la asistencia de puntería de nivel 2 (nil si el sistema no
	// sabe leer los objetivos).
	iman *desktop.Iman

	mu            sync.Mutex
	permiso       *Solicitud
	vista         desktop.Vista
	cuadros       int
	conMano       int
	enZona        int
	fps           float64
	fracMano      float64
	fracZona      float64
	cpuCore       float64
	cpuTotal      float64
	manoMs        float64
	poseMs        float64
	sumaManoMs    float64
	sumaPoseMs    float64
	sumaManos     int
	poses         int
	busquedas     int
	saltados      int // cuadros saltados por el presupuesto del motor nativo
	metricas      int
	manosMedia    float64
	poseCada      float64
	evitadas      map[string]int
	rechazoActivo map[string]bool
	errCam        string
	tactil        gestures.EstadoTactil
	ind           *desktop.Indicador
	// agarre: agarrar y soltar entre equipos dentro del modo táctil (nil en
	// el de transferencia, donde lo hace Vivo).
	agarre *desktop.Agarre

	vistaCamara       bool
	posIndicadorX     int
	posIndicadorY     int
	tienePosIndicador bool
	ultimoAura        EstadoAura
	ultimaAura        time.Time
	tieneUltimoAura   bool
	// ajustesPendientes: se pidieron los ajustes antes de tener ventana.
	ajustesPendientes bool
	// posHypr: dónde estaba el indicador en Hyprland al abrir los ajustes.
	posHypr    posHypr
	hayPosHypr bool
	// argsArranque: lo que se añade a -segundo-plano al encender el arranque.
	argsArranque []string
	// arranque: lo que dice el sistema, leído como mucho cada 5 s y solo con
	// los ajustes abiertos (en Linux pregunta a systemctl).
	arranque      *EstadoArranque
	arranqueLeido time.Time
}

// fuenteCamara es la cámara que abre Go: ffmpeg con los JPEG para la webview
// (captura) o el motor nativo, que además corre MediaPipe. Los dos sirven
// /camara/cuadro a la página.
type fuenteCamara interface {
	encender() error
	apagar()
	http.Handler
}

// camaraNativa adapta el motor nativo a fuenteCamara.
type camaraNativa struct{ *nativo.Motor }

func (c camaraNativa) encender() error { return c.Encender() }
func (c camaraNativa) apagar()         { c.Apagar() }

type flujoCamara interface {
	Cuadro(gestures.Cuadro, time.Time) desktop.Vista
	Parar(time.Time)
	Prueba(bool, time.Time)
	EnPrueba() bool
	Marcar(bool, time.Time) (int, error)
	Sesion() string
}

func (a *App) Config() Config { return a.cfg }

// Log deja en la salida lo que la página quiera contar.
func (a *App) Log(s string) { decir("[web] %s", s) }

// MediaPipeListo anota con qué delegado arrancó MediaPipe. En CPU va a
// ~7 fps (123 ms por cuadro con 2 manos y Pose) contra ~26 en GPU, así que
// el registro tiene que decirlo. El detalle del fallo solo va a la terminal.
func (a *App) MediaPipeListo(delegado string, fallosGPU int, detalle string) {
	if detalle != "" {
		decir("MediaPipe: la GPU falló %d vez/veces: %s", fallosGPU, detalle)
	}
	l := desktop.Linea{Tipo: desktop.TipoMediaPipe, Resultado: delegado, Cuadros: fallosGPU, Motor: motorWebview}
	if fallosGPU > 0 {
		l.Error = "gpu_fallo"
	}
	a.reg.Anotar(l)
}

// CuadroJS es un cuadro como lo manda la página (el formato de las grabaciones).
type CuadroJS struct {
	T     int64 `json:"t"`
	Manos []struct {
		Derecha bool         `json:"derecha"`
		P       [][3]float32 `json:"p"`
	} `json:"manos"`
	Cuerpo *struct {
		P [][4]float32 `json:"p"`
	} `json:"cuerpo"`
	ManoMs float64 `json:"mano_ms"`
	PoseMs float64 `json:"pose_ms"`
	// Búsquedas de la segunda mano desde el cuadro anterior que llegó.
	Busquedas int `json:"busquedas"`
	Ancho     int `json:"ancho"`
	Alto      int `json:"alto"`
}

// Cuadro pasa un cuadro de la cámara por el clasificador. No devuelve la vista:
// el frontend la sondea con Estado, evitando serializarla en cada fotograma.
func (a *App) Cuadro(cj CuadroJS) {
	c := gestures.Cuadro{TMs: cj.T}
	if cj.Ancho > 0 && cj.Alto > 0 {
		c.Aspecto = float32(cj.Ancho) / float32(cj.Alto)
	}
	for _, m := range cj.Manos {
		if len(m.P) != gestures.NumPuntos {
			continue
		}
		mano := gestures.Mano{Derecha: m.Derecha}
		for i, p := range m.P {
			mano.Puntos[i] = gestures.Punto{X: p[0], Y: p[1], Z: p[2]}
		}
		c.Manos = append(c.Manos, mano)
	}
	if cj.Cuerpo != nil && len(cj.Cuerpo.P) == gestures.NumPuntosCuerpo {
		cuerpo := &gestures.Cuerpo{}
		for i, p := range cj.Cuerpo.P {
			cuerpo.Puntos[i] = gestures.PuntoCuerpo{X: p[0], Y: p[1], Z: p[2], Visibilidad: p[3]}
		}
		c.Cuerpo = cuerpo
	}
	a.anotarInferencia(cj.ManoMs, cj.PoseMs, len(c.Manos), cj.Busquedas)
	a.cuadro(c)
}

// cuadroNativo: lo mismo que Cuadro, desde el motor nativo.
func (a *App) cuadroNativo(c nativo.Cuadro) {
	a.anotarInferencia(c.ManoMs, c.PoseMs, len(c.Manos), c.Busquedas)
	if c.Saltados > 0 {
		a.mu.Lock()
		a.saltados += c.Saltados
		a.mu.Unlock()
	}
	a.cuadro(c.Cuadro)
}

// anotarInferencia suma las métricas de un cuadro para la muestra de rendimiento.
func (a *App) anotarInferencia(manoMs, poseMs float64, manos, busquedas int) {
	a.mu.Lock()
	a.sumaManoMs += manoMs
	a.sumaPoseMs += poseMs
	a.sumaManos += manos
	a.busquedas += busquedas
	if poseMs > 0 {
		a.poses++
	}
	a.metricas++
	a.mu.Unlock()
}

func (a *App) cuadro(c gestures.Cuadro) desktop.Vista {
	ahora := time.Now()
	crudoConMano := len(c.Manos) > 0
	filtrado := c
	var paraPanel *gestures.Cuadro
	rechazos := map[string]int{}
	// Las grabaciones históricas no contienen Pose. -reproducir es una vía
	// de prueba determinista, no cámara real; conserva su recorrido original.
	panelCalibrado := false
	if a.panel != nil {
		e := a.panel.Estado()
		panelCalibrado = e.Calibrado && !e.Calibrando
	}
	if !a.cfg.Reproducir && panelCalibrado {
		// Con el panel calibrado, el panel es la zona de intención: Pose
		// solo confirma que hay una persona delante (los dos hombros). Exigir
		// además la palma sobre el torso dejaba fuera la mitad de un panel
		// ancho, sobre todo sentado.
		if !gestures.TorsoFiable(c.Cuerpo) {
			filtrado.Manos = nil
			if len(c.Manos) > 0 {
				rechazos["sin_torso"] = len(c.Manos)
			}
		}
	} else if !a.cfg.Reproducir {
		var fueraTorso int
		filtrado, fueraTorso = gestures.FiltrarPorTorso(c)
		if fueraTorso > 0 {
			motivo := "fuera_torso"
			if !gestures.TorsoFiable(c.Cuerpo) {
				motivo = "sin_torso"
			}
			rechazos[motivo] = fueraTorso
		}
	}
	if !a.cfg.Reproducir {
		// La barbilla tomada por una mano no llega al panel (10-dic).
		var enCara int
		filtrado, enCara = a.filtroCara.Cuadro(filtrado)
		if enCara > 0 {
			rechazos["cara"] = enCara
		}
	}
	if a.panel != nil && a.pantallas != nil {
		// Los tres dedos se miran antes del panel: la mano puede salir de él
		// por un lado. La mano en esa pose no sigue al panel ni al
		// clasificador (no toca ni arrastra). Con el pellizco agarrando,
		// calibrando o en la prueba de trabajo normal, no cambia de pantalla.
		e := a.panel.Estado()
		libre := e.Calibrado && !e.Calibrando && e.Fase != string(gestures.EmbragueAgarrando) && !a.flujo.EnPrueba() &&
			!a.agarrando()
		apagado := !e.Encendido
		var cambio bool
		filtrado, cambio = a.pantallas.Cuadro(filtrado, libre, apagado, ahora)
		if cambio {
			if d, ok := a.pantallas.Actual(); ok {
				decir("el panel pasa al monitor %s", d.Name)
			}
		}
	}
	// Soltar la captura es mover la mano hacia el otro equipo: puede salir
	// del panel por un lado, así que el agarre ve también las manos de fuera.
	zona := filtrado
	agarrando := a.agarrando()
	if a.panel != nil {
		var fueraPanel desktop.RechazoPanel
		cuadroPanel := filtrado
		// Calibrando, la mano va cruda al asistente: las esquinas del panel
		// pueden caer fuera del torso, y sentado frente al PC Pose no suele
		// ver las caderas (sin_torso), así que nunca llegaría una muestra.
		if a.panel.Estado().Calibrando {
			cuadroPanel = c
			delete(rechazos, "sin_torso")
			delete(rechazos, "fuera_torso")
			delete(rechazos, "cara")
		}
		cuadroPanel, fueraPanel = a.panel.Filtrar(cuadroPanel)
		paraPanel = &cuadroPanel
		if agarrando {
			// Con la captura agarrada el panel no toca: abrir la mano para
			// soltar pasa por el pellizco.
			sinManos := cuadroPanel
			sinManos.Manos = nil
			paraPanel = &sinManos
		}
		// Una línea por motivo (borde, distancia o palma): así el registro
		// dice por qué la mano quedó fuera y no solo que quedó fuera.
		for motivo, n := range fueraPanel.PorMotivo {
			rechazos[claveRechazo("fuera_panel", motivo)] = n
		}
		// El asistente necesita ver la mano que define las esquinas, pero esa
		// mano todavía no está dentro de un panel válido y no llega al flujo
		// de gestos. Solo la consume Panel.Cuadro más abajo.
		if a.panel.Estado().Calibrando {
			filtrado.Manos = nil
		} else {
			filtrado = cuadroPanel
		}
	}
	enPanel := filtrado
	if agarrando {
		// Ni scroll, ni barrido, ni la L mientras se suelta.
		filtrado.Manos = nil
	}
	v := a.flujo.Cuadro(filtrado, ahora)
	if paraPanel != nil {
		// La L es el interruptor: el panel solo toca con el modo encendido
		// (y suelta todo al apagarse). Calibrando sigue recibiendo la mano.
		encendido := v.Modo == "activo"
		mover := !a.flujo.EnPrueba() || a.pruebaActivo == pruebaPuntero
		a.panel.Encender(encendido)
		if a.panelTactil != nil && !a.panel.Estado().Calibrando {
			a.panelTactil.Encender(encendido)
			raton, tactil := a.reparto.Repartir(*paraPanel)
			a.panel.Cuadro(raton, mover)
			a.panelTactil.Cuadro(tactil, mover)
		} else {
			a.panel.Cuadro(*paraPanel, mover)
		}
	}
	trazar(a, c, len(filtrado.Manos), rechazos, v.Modo, v.Gesto, ahora)
	a.registrarEvitadas(rechazos, ahora)
	a.actualizarAura()
	if a.agarre != nil {
		apoyado := a.panel != nil && a.panel.Estado().Fase == string(gestures.EmbragueAgarrando)
		ev := a.agarre.Cuadro(desktop.EntradaAgarre{EnPanel: enPanel, Zona: zona, Encendido: v.Modo == "activo",
			DedoApoyado: apoyado, Prueba: a.flujo.EnPrueba(), Sesion: a.flujo.Sesion()}, ahora)
		if g, d := desktop.NombresEvento(ev); g != "" {
			v.Gesto, v.Direccion = g, d
		}
	}

	// En modo táctil el indicador lo alimenta desktop.Tactil (AlEvento), que
	// además ejecuta la acción. En modo transferencia el clasificador táctil
	// corre aparte solo para mostrar el gesto: no dispara nada.
	var evT gestures.EventoTactil
	if a.cfg.Modo != "tactil" {
		a.mu.Lock()
		a.tactil, evT = gestures.ClasificarTactil(a.tactil, filtrado)
		a.mu.Unlock()
		a.ind.Aplicar(evT, ahora)
	}
	vi := a.ind.Vista(ahora)
	v.Indicador = &vi
	a.mu.Lock()
	verCamara := a.vistaCamara
	a.mu.Unlock()
	if verCamara && a.panel != nil {
		v.PanelCamara = a.panel.Diagnostico(c)
	}

	a.mu.Lock()
	a.vista = v
	a.cuadros++
	if crudoConMano {
		a.conMano++
	}
	if len(filtrado.Manos) > 0 {
		a.enZona++
	}
	a.mu.Unlock()
	if v.Gesto != "" {
		decir("gesto %s %s (pose %s, modo %s, activación %d)", v.Gesto, v.Direccion, v.Pose, v.Modo, v.Activacion)
	}
	if evT.Accion != gestures.TactilNinguno {
		decir("táctil %s %s (activo %v)", evT.Accion, evT.Direccion, evT.Activo)
	}
	return v
}

// agarrando: hay una captura agarrada en el modo táctil.
func (a *App) agarrando() bool { return a.agarre != nil && a.agarre.Agarrando() }

// claveRechazo: cómo se anota una mano que quedó fuera de la zona. Resultado
// dice qué zona la dejó fuera y, cuando se sabe, Motivo dice por qué: en el
// panel, fuera_borde, cerca, lejos, sin_palma o sin_panel.
func claveRechazo(resultado, motivo string) string {
	if motivo == "" {
		return resultado
	}
	return resultado + ":" + motivo
}

// registrarEvitadas anota una sola línea al entrar en cada motivo de rechazo.
// Mientras la mano siga fuera, los cuadros siguientes no inflan el contador.
func (a *App) registrarEvitadas(rechazos map[string]int, ahora time.Time) {
	a.mu.Lock()
	if a.rechazoActivo == nil {
		a.rechazoActivo = map[string]bool{}
	}
	if a.evitadas == nil {
		a.evitadas = map[string]int{}
	}
	presentes := map[string]bool{}
	for clave, n := range rechazos {
		if n > 0 {
			presentes[clave] = true
		}
	}
	claves := make([]string, 0, len(presentes)+len(a.rechazoActivo))
	for clave := range presentes {
		claves = append(claves, clave)
	}
	// Los motivos del cuadro anterior que ya no están también se apagan.
	for clave := range a.rechazoActivo {
		if !presentes[clave] {
			claves = append(claves, clave)
		}
	}
	sort.Strings(claves)
	var nuevas []string
	for _, clave := range claves {
		if presentes[clave] && !a.rechazoActivo[clave] {
			a.evitadas[clave]++
			nuevas = append(nuevas, clave)
		}
		a.rechazoActivo[clave] = presentes[clave]
	}
	a.mu.Unlock()
	if len(nuevas) == 0 {
		return
	}
	sesion, prueba := a.flujo.Sesion(), a.flujo.EnPrueba()
	for _, clave := range nuevas {
		resultado, motivo, _ := strings.Cut(clave, ":")
		a.reg.Anotar(desktop.Linea{T: ahora, Tipo: desktop.TipoEvitada, Sesion: sesion,
			Resultado: resultado, Motivo: motivo, Prueba: prueba})
	}
}

// CamaraEncender: en Linux arranca ffmpeg (y, con el motor nativo, MediaPipe;
// la página pide los cuadros por /camara/cuadro); en Windows la página abre
// la cámara ella misma.
func (a *App) CamaraEncender() string {
	a.mu.Lock()
	a.errCam = ""
	a.mu.Unlock()
	if a.cap != nil {
		if err := a.cap.encender(); err != nil {
			a.mu.Lock()
			a.errCam = err.Error()
			a.mu.Unlock()
			return err.Error()
		}
	}
	decir("cámara encendida (%s, MediaPipe %s)", a.cfg.Camara, a.cfg.Motor)
	return ""
}

// CamaraApagar cierra la sesión de uso y, en Linux, ffmpeg. El indicador
// vuelve a inactivo.
func (a *App) CamaraApagar() {
	if a.cap != nil {
		a.cap.apagar()
	}
	a.flujo.Parar(time.Now())
	if a.agarre != nil {
		a.agarre.Parar(time.Now())
	}
	if a.panelTactil != nil {
		a.panelTactil.Parar()
		a.panelTactil.Encender(false)
	}
	if a.panel != nil {
		a.panel.Parar()
		a.panel.Encender(false)
	}
	a.mu.Lock()
	a.tactil = gestures.NuevoEstadoTactil(false, gestures.AjustesTactilesPorDefecto)
	a.rechazoActivo = nil
	a.mu.Unlock()
	a.ind.Apagar()
	a.actualizarAura()
	decir("cámara apagada")
}

// CamaraError: la página no pudo abrir la cámara.
func (a *App) CamaraError(s string) {
	a.mu.Lock()
	a.errCam = s
	a.mu.Unlock()
	decir("cámara: %s", s)
}

func (a *App) Estado() Estado {
	vi := a.ind.Vista(time.Now())
	a.mu.Lock()
	e := Estado{Vista: a.vista, Indicador: vi, Permiso: a.permiso, FPS: a.fps, ConMano: a.fracMano,
		EnZona: a.fracZona, CPUCore: a.cpuCore, CPUTotal: a.cpuTotal, ManoMs: a.manoMs, PoseMs: a.poseMs,
		Manos: a.manosMedia, PoseCada: a.poseCada,
		Evitadas: maps.Clone(a.evitadas), Camara: a.errCam, Ajustes: a.vistaCamara}
	a.mu.Unlock()
	e.Red = a.nucleo.Estado()
	e.Prueba = a.flujo.EnPrueba()
	if a.panel != nil {
		e.Panel = a.panel.Estado()
	}
	if a.iman != nil {
		ei := a.iman.Estado(time.Now())
		e.Iman = &ei
	}
	if e.Ajustes {
		e.Arranque = a.estadoArranque(time.Now())
	}
	return e
}

// Iman prende o apaga el imán sobre los botones (la casilla de la ventana).
func (a *App) Iman(on bool) string {
	if a.iman == nil {
		return "Este sistema todavía no lee dónde están los botones."
	}
	a.iman.Encender(on)
	if on {
		decir("imán sobre los botones: encendido")
	} else {
		decir("imán sobre los botones: apagado")
	}
	return ""
}

// actualizarAura lleva al halo la posición de la mano y la fase del pellizco
// (cotejo-l9dyjg): fuera, dentro o agarrando. Agarrando, el puntero sigue a
// la mano aunque salga del panel, así que el halo también.
func (a *App) actualizarAura() {
	a.mu.Lock()
	aura := a.aura
	activa := a.cfg.Modo == "tactil" && !a.vistaCamara
	a.mu.Unlock()
	if aura == nil {
		return
	}
	e := EstadoAura{Activa: activa}
	if a.panel != nil {
		p := a.panel.Estado()
		// El aura sigue al interruptor de la L: apagado, no hay aura.
		e.Activa = e.Activa && p.Encendido
		e.Agarrando = p.Fase == string(gestures.EmbragueAgarrando)
		e.Calibrado, e.Dentro, e.X, e.Y = p.Calibrado, p.Dentro || e.Agarrando, p.X, p.Y
	}
	if a.panelTactil != nil {
		// Dos manos: la mano ratón ya tiene el cursor; el aura muestra dónde
		// va a tocar la otra.
		pt := a.panelTactil.Estado()
		e.Agarrando = pt.Fase == string(gestures.EmbragueAgarrando)
		e.Dentro, e.X, e.Y = pt.Dentro || e.Agarrando, pt.X, pt.Y
	}
	a.mu.Lock()
	ahora := time.Now()
	if !debeActualizarAura(a.ultimoAura, e, a.tieneUltimoAura, a.ultimaAura, ahora) {
		a.mu.Unlock()
		return
	}
	a.ultimoAura, a.tieneUltimoAura, a.ultimaAura = e, true, ahora
	a.mu.Unlock()
	aura.Actualizar(e)
}

// Valores de LAZUL_PRUEBA_ACTIVO.
const (
	pruebaAura    = "aura"    // la L encendida, el aura sigue a la mano; ni puntero ni toques
	pruebaPuntero = "puntero" // además el puntero y el imán, nunca toques
)

const intervaloAura = 40 * time.Millisecond // como máximo 25 actualizaciones/s

// debeActualizarAura preserva al instante los cambios de estado (aparecer,
// agarrar, ocultarse), elimina duplicados y limita solo el movimiento.
func debeActualizarAura(anterior, siguiente EstadoAura, tieneAnterior bool, ultima, ahora time.Time) bool {
	if !tieneAnterior {
		return true
	}
	if anterior == siguiente {
		return false
	}
	if anterior.Activa != siguiente.Activa || anterior.Calibrado != siguiente.Calibrado ||
		anterior.Dentro != siguiente.Dentro || anterior.Agarrando != siguiente.Agarrando {
		return true
	}
	return ahora.Sub(ultima) >= intervaloAura
}

// crearAura abre el halo encima de la pantalla. Solo en modo táctil: en
// transferencia la señal visual es la píldora del indicador. Fuera de Linux
// con cgo NuevaAura devuelve nil y no se dibuja nada; la app sigue igual.
func (a *App) crearAura() {
	if a.cfg.Modo != "tactil" {
		return
	}
	// LAZUL_SIN_AURA=1 la apaga: es una superficie a pantalla completa que
	// se repinta en cada cuadro con la mano dentro y comparte la gráfica con
	// MediaPipe (sospecha del lag del 18-nov: 60-140 ms por cuadro con la
	// mano dentro contra 20 ms sin ella).
	if os.Getenv("LAZUL_SIN_AURA") == "1" {
		decir("aura apagada (LAZUL_SIN_AURA=1)")
		if a.reg != nil {
			a.reg.Anotar(desktop.Linea{Tipo: desktop.TipoPanel, Resultado: "sin_aura"})
		}
		return
	}
	html, err := fs.ReadFile(assets, "frontend/aura.html")
	if err != nil {
		decir("aviso: no se cargó el aura: %v", err)
		return
	}
	aura := NuevaAura(string(html))
	a.mu.Lock()
	a.aura = aura
	a.mu.Unlock()
	if a.pantallas != nil {
		if d, ok := a.pantallas.Actual(); ok {
			aura.EnPantalla(d)
		}
	}
}

// auraEnPantalla lleva el aura al monitor que controla el panel.
func (a *App) auraEnPantalla(d platform.Display) {
	a.mu.Lock()
	aura := a.aura
	a.mu.Unlock()
	aura.EnPantalla(d)
}

// cerrarAura suelta la superficie antes de que termine la app.
func (a *App) cerrarAura() {
	a.mu.Lock()
	aura := a.aura
	a.aura = nil
	a.mu.Unlock()
	if aura != nil {
		aura.Cerrar()
	}
}

// CalibrarPanel empieza (o repite) el asistente: dos esquinas y el pellizco.
func (a *App) CalibrarPanel() string {
	if a.panel == nil {
		return "el panel solo está disponible en el modo táctil"
	}
	a.panel.EmpezarCalibracion()
	return ""
}

// CapturarEsquinaPanel guarda la muestra estable del paso visible.
func (a *App) CapturarEsquinaPanel() string {
	if a.panel == nil {
		return "el panel no está disponible"
	}
	if err := a.panel.CapturarEsquina(); err != nil {
		return err.Error()
	}
	if a.panelTactil != nil && a.panel.Estado().Calibrado {
		if err := a.panelTactil.RecargarCalibracion(); err != nil {
			decir("aviso: el panel de la segunda mano no tomó la calibración: %v", err)
		}
	}
	return ""
}

// VistaCamara abre o cierra la vista de la cámara para acomodarse. Al
// abrirla, guarda dónde estaba el indicador y centra la ventana grande; al
// cerrarla, vuelve al tamaño del indicador y a su esquina.
func (a *App) VistaCamara(on bool) string {
	a.mu.Lock()
	if a.vistaCamara == on {
		a.mu.Unlock()
		return ""
	}
	a.vistaCamara = on
	a.mu.Unlock()
	if a.ctx == nil {
		return ""
	}
	if on {
		if a.entrada != nil {
			if err := a.entrada.Camara(true); err != nil {
				decir("aviso: no se activo la entrada de la vista de camara: %v", err)
			}
		}
		x, y := wruntime.WindowGetPosition(a.ctx)
		a.mu.Lock()
		a.posIndicadorX, a.posIndicadorY, a.tienePosIndicador = x, y, true
		a.mu.Unlock()
		wruntime.WindowSetSize(a.ctx, desktop.AnchoAjuste, desktop.AltoAjuste)
		if ancho, alto, ok := pantallaActual(a.ctx); ok {
			wruntime.WindowSetPosition(a.ctx, max(0, (ancho-desktop.AnchoAjuste)/2), max(0, (alto-desktop.AltoAjuste)/2))
		}
		p, ok := hyprAjustes(true, desktop.AnchoAjuste, desktop.AltoAjuste, posHypr{}, false)
		a.mu.Lock()
		a.posHypr, a.hayPosHypr = p, ok
		a.mu.Unlock()
	} else {
		if a.panel != nil && a.panel.CancelarCalibracion() {
			decir("calibración cancelada al cerrar los ajustes: sigue la anterior")
		}
		wruntime.WindowSetSize(a.ctx, desktop.AnchoIndicador, desktop.AltoIndicador)
		a.mu.Lock()
		x, y, ok := a.posIndicadorX, a.posIndicadorY, a.tienePosIndicador
		a.mu.Unlock()
		if ok {
			wruntime.WindowSetPosition(a.ctx, x, y)
		}
		a.mu.Lock()
		p, hayP := a.posHypr, a.hayPosHypr
		a.hayPosHypr = false
		a.mu.Unlock()
		hyprAjustes(false, desktop.AnchoIndicador, desktop.AltoIndicador, p, hayP)
		if a.cfg.SegundoPlano {
			// En segundo plano no hay indicador: cerrar los ajustes esconde
			// la ventana. Los cuadros no dependen de ella (Linux: motor
			// nativo; Windows: WebView2 sin frenado ni EcoQoS, ver
			// esconderVentana).
			esconderVentana(a)
			a.actualizarAura()
			decir("vista de cámara false: la ventana se esconde (segundo plano)")
			return ""
		}
		if a.entrada != nil {
			if err := a.entrada.Camara(false); err != nil {
				decir("aviso: no se protegio la entrada del indicador: %v", err)
			}
		}
	}
	a.actualizarAura()
	decir("vista de cámara %v", on)
	return ""
}

// Salir cierra la app desde la vista de cámara.
func (a *App) Salir() {
	if a.ctx != nil {
		wruntime.Quit(a.ctx)
	}
}

// pantallaActual devuelve el tamaño lógico de la pantalla donde está la
// ventana (o de la principal) para centrar la vista de cámara.
func pantallaActual(ctx context.Context) (int, int, bool) {
	pantallas, err := wruntime.ScreenGetAll(ctx)
	if err != nil {
		return 0, 0, false
	}
	for _, p := range pantallas {
		if p.IsCurrent && p.Size.Width > 0 && p.Size.Height > 0 {
			return p.Size.Width, p.Size.Height, true
		}
	}
	for _, p := range pantallas {
		if p.IsPrimary && p.Size.Width > 0 && p.Size.Height > 0 {
			return p.Size.Width, p.Size.Height, true
		}
	}
	for _, p := range pantallas {
		if p.Size.Width > 0 && p.Size.Height > 0 {
			return p.Size.Width, p.Size.Height, true
		}
	}
	return 0, 0, false
}

func (a *App) AbrirCodigo() string {
	c, err := a.nucleo.AbrirCodigo()
	if err != nil {
		return "error: " + err.Error()
	}
	decir("codigo %s (vence en %v)", c, core.DuracionCodigo)
	return c
}

func (a *App) CerrarCodigo() { a.nucleo.CerrarCodigo() }

// Emparejar con el receptor en dir; "" si salió bien, si no el motivo.
func (a *App) Emparejar(dir, codigo string) string {
	err := a.nucleo.Emparejar(a.ctx, dir, codigo, a.nucleo.Encontrado(strings.TrimSpace(dir)))
	if err != nil {
		decir("emparejar con %s: %v", dir, err)
		return err.Error()
	}
	decir("emparejado con %s", dir)
	return ""
}

func (a *App) Buscar() string {
	l, err := a.nucleo.Buscar(a.ctx)
	if err != nil && len(l) == 0 {
		return "mDNS: " + err.Error()
	}
	return fmt.Sprintf("%d equipos en la red", len(l))
}

func (a *App) Elegir(huella string) string {
	if err := a.nucleo.Elegir(huella); err != nil {
		return err.Error()
	}
	return ""
}

// ResponderPermiso contesta la solicitud de emparejamiento que está en pantalla.
func (a *App) ResponderPermiso(si bool) {
	a.mu.Lock()
	p := a.permiso
	a.permiso = nil
	a.mu.Unlock()
	if p != nil {
		p.resp <- si
	}
}

func (a *App) Prueba(on bool) { a.flujo.Prueba(on, time.Now()) }

func (a *App) Marcar(falsa bool) string {
	n, err := a.flujo.Marcar(falsa, time.Now())
	if err != nil {
		return err.Error()
	}
	que := "a propósito"
	if falsa {
		que = "sin querer"
	}
	return fmt.Sprintf("La activación %d quedó marcada como %s.", n, que)
}

func (a *App) Resumen() string {
	ls, err := desktop.LeerRegistroDe(a.reg.Ruta())
	if err != nil {
		return err.Error()
	}
	return desktop.Resumir(ls).Texto()
}

// pedirPermiso le pregunta a la persona en la ventana (o, con -permitir, solo
// deja pasar esa huella).
func (a *App) pedirPermiso(permitir string) func(context.Context, core.Solicitud) bool {
	return func(ctx context.Context, s core.Solicitud) bool {
		if permitir != "" {
			ok := strings.EqualFold(s.Huella.String(), permitir)
			decir("permiso: «%s» %s → %v (solo se acepta la huella de -permitir)", s.Nombre, s.Huella.Corta(), ok)
			return ok
		}
		p := &Solicitud{Nombre: s.Nombre, Huella: s.Huella.Corta(), resp: make(chan bool, 1)}
		a.mu.Lock()
		if a.permiso != nil {
			a.mu.Unlock()
			return false // ya hay una en pantalla
		}
		a.permiso = p
		a.mu.Unlock()
		decir("«%s» %s pide emparejarse: esperando a la persona", s.Nombre, s.Huella.Corta())
		if a.cfg.SegundoPlano {
			a.AbrirAjustes()
		} else if a.ctx != nil {
			if a.entrada == nil || a.entrada.Mostrar(a.ctx) != nil {
				wruntime.WindowUnminimise(a.ctx)
				wruntime.WindowShow(a.ctx)
			}
		}
		select {
		case si := <-p.resp:
			decir("permiso para «%s»: %v", s.Nombre, si)
			return si
		case <-ctx.Done():
			a.mu.Lock()
			if a.permiso == p {
				a.permiso = nil
			}
			a.mu.Unlock()
			decir("permiso para «%s»: nadie contestó", s.Nombre)
			return false
		}
	}
}

// medir cuenta los cuadros por segundo cada 5 s.
func (a *App) medir(ctx context.Context) {
	t := time.NewTicker(5 * time.Second)
	defer t.Stop()
	cpuAnterior, paredAnterior := cpuArbol(), time.Now()
	for {
		select {
		case <-ctx.Done():
			return
		case <-t.C:
		}
		a.mu.Lock()
		n, m, z := a.cuadros, a.conMano, a.enZona
		sumaMano, sumaPose, sumaManos, poses, nm := a.sumaManoMs, a.sumaPoseMs, a.sumaManos, a.poses, a.metricas
		busquedas, saltados := a.busquedas, a.saltados
		a.cuadros, a.conMano, a.enZona, a.busquedas, a.saltados = 0, 0, 0, 0, 0
		a.sumaManoMs, a.sumaPoseMs, a.sumaManos, a.poses, a.metricas = 0, 0, 0, 0, 0
		a.fps = float64(n) / 5
		a.fracMano, a.fracZona = 0, 0
		if n > 0 {
			a.fracMano = float64(m) / float64(n)
			a.fracZona = float64(z) / float64(n)
		}
		if nm > 0 {
			a.manoMs, a.poseMs = sumaMano/float64(nm), sumaPose/float64(nm)
			a.manosMedia = float64(sumaManos) / float64(nm)
			a.poseCada = 0
			if poses > 0 {
				a.poseCada = float64(nm) / float64(poses)
			}
		}
		cpuAhora, paredAhora := cpuArbol(), time.Now()
		seg := paredAhora.Sub(paredAnterior).Seconds()
		if delta := cpuAhora - cpuAnterior; delta >= 0 && seg > 0 {
			a.cpuCore = 100 * delta / seg
			a.cpuTotal = a.cpuCore / float64(runtime.NumCPU())
		}
		cpuAnterior, paredAnterior = cpuAhora, paredAhora
		core, total, manoMs, poseMs, manosMedia, poseCada := a.cpuCore, a.cpuTotal, a.manoMs, a.poseMs, a.manosMedia, a.poseCada
		a.mu.Unlock()
		if a.iman != nil && n > 0 {
			ei := a.iman.Estado(paredAhora)
			decir("imán: %v · %d lecturas (%.1f ms de media, %d fallos) · %d objetivos, %d chicos · %d ajustes, %d dudas",
				ei.Encendido, ei.Lecturas, ei.MsLectura, ei.Fallos, ei.Objetivos, ei.Chicos, ei.Ajustes, ei.Dudas)
		}
		if n > 0 {
			decir("cámara: %.1f cuadros/s, mano en %d de %d (%.2f manos), zona en %d; CPU %.1f%% de un núcleo (%.1f%% total), inferencia mano %.1f ms + Pose %.1f ms (cada %.1f cuadros); manos %s, %d búsquedas; MediaPipe %s; %d saltados por el presupuesto",
				float64(n)/5, m, n, manosMedia, z, core, total, manoMs, poseMs, poseCada, a.cfg.Manos, busquedas, a.cfg.Motor, saltados)
			if v := ventanaVisible(); v != "" && (a.cfg.SegundoPlano || a.cfg.Clip) {
				decir("ventana %s", v)
			}
		}
		if a.cfg.SegundoPlano {
			if np := sinAhorroDeEnergia(); np > 0 && n > 0 {
				decir("segundo plano: %d procesos sin ahorro de energía (EcoQoS)", np)
			}
			a.reg.Anotar(desktop.Linea{Tipo: desktop.TipoRendimiento, Sesion: a.flujo.Sesion(), Prueba: a.flujo.EnPrueba(),
				FPS: float64(n) / 5, CPUCore: core, CPUTotal: total, ManoMs: manoMs, PoseMs: poseMs,
				Manos: manosMedia, PoseCada: poseCada, ModoManos: a.cfg.Manos, Busquedas: busquedas, Motor: a.cfg.Motor})
		}
	}
}

// reproducir pasa las grabaciones por el mismo camino que la cámara, a su
// ritmo real.
func (a *App) reproducir(ctx context.Context, cs []gestures.Cuadro) {
	time.Sleep(2 * time.Second)
	ini := time.Now()
	for _, c := range cs {
		select {
		case <-ctx.Done():
			return
		case <-time.After(time.Until(ini.Add(time.Duration(c.TMs) * time.Millisecond))):
		}
		a.cuadro(c)
	}
	time.Sleep(time.Second)
	a.flujo.Parar(time.Now())
	decir("reproducción terminada (%d cuadros)", len(cs))
}

func main() {
	nombre := flag.String("nombre", "", "nombre de este equipo (por defecto «PC Linux» o «PC Windows»)")
	estado := flag.String("estado", "", "carpeta de identidad, equipos y registro (por defecto la de configuración y la de estado del usuario)")
	escucha := flag.String("escucha", fmt.Sprintf(":%d", desktop.PuertoLazul), "dirección en que escucha el receptor")
	camara := flag.String("camara", "auto", "auto | webview | proceso | no (auto: proceso en Linux, webview en Windows)")
	modoApp := flag.String("modo", "auto", "auto | tactil | transferencia (auto: táctil en Linux y Windows)")
	dispositivo := flag.String("dispositivo", "/dev/video0", "cámara para el modo proceso (ffmpeg -f v4l2)")
	abrir := flag.Bool("abrir", true, "abrir de verdad lo que llega (false: solo anotarlo)")
	usarMDNS := flag.Bool("mdns", true, "anunciar este equipo y buscar los demás por mDNS")
	adelantar := flag.Bool("adelantar", true, "subir la captura al agarrar, mientras la mano suelta")
	titulo := flag.String("titulo", "Lazul", "título de la ventana")
	reproducir := flag.String("reproducir", "", "grabaciones (separadas por comas) que se pasan en vez de la cámara")
	grabaciones := flag.String("grabaciones", "fixtures/gestos", "carpeta de las grabaciones de -reproducir")
	permitir := flag.String("permitir", "", "huella (hex) a la que se da el permiso sin preguntar (para medir sin nadie)")
	mostrarCodigo := flag.Bool("mostrar-codigo", false, "abrir el emparejamiento al arrancar")
	emparejarCon := flag.String("emparejar-con", "", "host:puerto del receptor con el que emparejarse al arrancar")
	codigo := flag.String("codigo", "", "código del receptor para -emparejar-con")
	duracion := flag.Duration("duracion", 0, "cerrar la app después de este tiempo (0: nunca)")
	archivoSalida := flag.String("salida", "", "archivo para la salida (por defecto, stdout)")
	eco := flag.Bool("eco", false, "copiar cada línea del registro a la salida")
	soloHuella := flag.Bool("solo-huella", false, "mostrar la huella de este equipo y salir")
	resumen := flag.Bool("resumen", false, "mostrar el resumen del registro y salir")
	iman := flag.Bool("iman", true, "imán sobre los botones: frenar el puntero sobre los chicos y llevarles el toque que cae casi encima")
	manos := flag.String("manos", manosBusca, "busca | dos (busca: sigue una mano y busca la segunda cada ~0,5 s; dos: sigue siempre dos, para comparar la CPU)")
	presupuesto := flag.Float64("presupuesto", nativo.PresupuestoPorDefecto, "MediaPipe nativo: CPU media del proceso en núcleos; si se pasa (el escritorio redibujando frena la inferencia), salta cuadros hasta 15/s (0: sin tope)")
	mediapipe := flag.String("mediapipe", "auto", "auto | nativo | webview (auto: nativo en Linux con libmediapipe, si no la webview; webview para comparar)")
	segundoPlano := flag.Bool("segundo-plano", false, "sin ventana a la vista: solo el aura; los ajustes se abren con `lazul -ajustes` (así arranca al iniciar sesión)")
	ajustes := flag.Bool("ajustes", false, "abrir los ajustes de la app que ya corre (si no hay ninguna, la abre con los ajustes a la vista)")
	salir := flag.Bool("salir", false, "cerrar la app que ya corre")
	esconder := flag.Bool("esconder", false, "cerrar los ajustes de la app que ya corre (en segundo plano, esconde la ventana)")
	arranque := flag.String("arranque", "", "on | off | estado: abrir Lazul en segundo plano al iniciar sesión (Linux: unidad systemd de usuario; Windows: registro Run)")
	flag.Parse()

	if *archivoSalida != "" {
		if f, err := os.Create(*archivoSalida); err == nil {
			salida = f
			defer f.Close()
		}
	}
	if err := correr(opciones{*nombre, *estado, *escucha, *camara, *dispositivo, *modoApp, *abrir, *usarMDNS, *adelantar, *titulo, *reproducir,
		*grabaciones, *permitir, *mostrarCodigo, *emparejarCon, *codigo, *duracion, *eco, *soloHuella, *resumen, *iman, *manos, *mediapipe, *presupuesto,
		*segundoPlano, *ajustes, *salir, *esconder, *arranque}); err != nil {
		decir("error: %v", err)
		os.Exit(1)
	}
}

type opciones struct {
	nombre, estado, escucha, camara, dispositivo, modo string
	abrir, mdns, adelantar                             bool
	titulo, reproducir, grabaciones, permitir          string
	mostrarCodigo                                      bool
	emparejarCon, codigo                               string
	duracion                                           time.Duration
	eco, soloHuella, resumen, iman                     bool
	manos, mediapipe                                   string
	presupuesto                                        float64
	segundoPlano, ajustes, salir, esconder             bool
	arranque                                           string
}

func correr(o opciones) error {
	dirConf, dirEstado := o.estado, o.estado
	if o.estado == "" {
		d, err := os.UserConfigDir()
		if err != nil {
			return err
		}
		dirConf = filepath.Join(d, "lazul")
		if dirEstado, err = desktop.DirEstado(); err != nil {
			return err
		}
	}
	rutaReg := filepath.Join(dirEstado, desktop.NombreRegistro)
	rutaVentana := filepath.Join(dirEstado, desktop.NombreEstadoVentana)
	rutaPanel := filepath.Join(dirEstado, desktop.NombreCalibracionPanel)
	rutaBorde := filepath.Join(dirEstado, desktop.NombreBorde)
	if o.resumen {
		ls, err := desktop.LeerRegistroDe(rutaReg)
		if err != nil {
			return err
		}
		fmt.Fprintln(salida, desktop.Resumir(ls).Texto())
		return nil
	}
	var argsArranque []string
	if o.nombre != "" {
		argsArranque = []string{"-nombre", o.nombre}
	}
	if o.arranque != "" {
		return ordenArranque(o.arranque, argsArranque, salida)
	}
	// Una sola app por carpeta de estado: si ya hay una, se le pide lo que
	// toque y esta termina (abrir Lazul otra vez = abrir sus ajustes).
	rutaControl := desktop.RutaControl(dirEstado)
	var control *desktop.Control
	if !o.soloHuella {
		orden := desktop.OrdenAjustes
		if o.salir {
			orden = desktop.OrdenSalir
		} else if o.esconder {
			orden = desktop.OrdenEsconder
		}
		switch err := desktop.PedirControl(rutaControl, orden); {
		case err == nil:
			decir("la app de Lazul que ya estaba abierta atendió «%s»", orden)
			return nil
		case o.salir || o.esconder:
			decir("no hay ninguna app de Lazul abierta")
			return nil
		case !errors.Is(err, desktop.ErrNadieEscucha):
			return err
		}
	}
	reg, err := desktop.AbrirRegistro(rutaReg)
	if err != nil {
		return err
	}
	defer reg.Cerrar()
	if o.eco {
		reg.Espejo = func(b []byte) { muSalida.Lock(); salida.Write(b); muSalida.Unlock() }
	}

	modo := o.camara
	if modo == "auto" {
		modo = "webview"
		if runtime.GOOS == "linux" {
			modo = "proceso"
		}
	}
	var cs []gestures.Cuadro
	if o.reproducir != "" {
		gs, err := desktop.LeerRecorrido(o.grabaciones, o.reproducir)
		if err != nil {
			return err
		}
		cs = desktop.Encadenar(gs, 400)
		modo = "no"
	}
	modoControl := o.modo
	if modoControl == "auto" {
		// Linux (uinput) y Windows (InjectTouchInput) tienen táctil virtual.
		modoControl = "transferencia"
		if runtime.GOOS == "linux" || runtime.GOOS == "windows" {
			modoControl = "tactil"
		}
	}
	if modoControl != "tactil" && modoControl != "transferencia" {
		return fmt.Errorf("-modo: %q no es auto, tactil ni transferencia", o.modo)
	}
	if o.manos != manosBusca && o.manos != manosDos {
		return fmt.Errorf("-manos: %q no es busca ni dos", o.manos)
	}
	if o.mediapipe != "auto" && o.mediapipe != motorNativo && o.mediapipe != motorWebview {
		return fmt.Errorf("-mediapipe: %q no es auto, nativo ni webview", o.mediapipe)
	}
	if o.mediapipe == motorNativo && modo != "proceso" {
		return fmt.Errorf("-mediapipe nativo necesita la cámara por ffmpeg (-camara proceso, Linux)")
	}
	app := &App{
		cfg: Config{Camara: modo, Reproducir: len(cs) > 0, SO: runtime.GOOS, Registro: rutaReg, Modo: modoControl, Manos: o.manos,
			Motor: motorWebview, SegundoPlano: o.segundoPlano},
		reg:          reg,
		ind:          &desktop.Indicador{},
		tactil:       gestures.NuevoEstadoTactil(false, gestures.AjustesTactilesPorDefecto),
		entrada:      nuevaEntradaVentana(),
		argsArranque: argsArranque,
	}
	if !o.soloHuella {
		control, err = desktop.EscucharControl(rutaControl, app.ordenControl)
		if errors.Is(err, desktop.ErrYaAbierta) {
			// Otra app abrió entre la pregunta y ahora.
			decir("ya hay una app de Lazul abierta")
			return nil
		}
		if err != nil {
			decir("aviso: sin socket de control (%v): `lazul -ajustes` no llegará a esta app", err)
		}
		defer control.Cerrar()
	}
	// -ajustes sin ninguna app abierta: esta abre con los ajustes a la vista.
	app.ajustesPendientes = o.ajustes
	sis := real.New()
	if !o.abrir {
		sis.LaunchApp = anotador{}
	}
	// Mientras el panel esté encendido, un toque a menos de 8 px del borde de
	// una ventana la redimensionaba en vez de hacer clic (Omarchy trae
	// general:resize_on_border). Se apaga en caliente con hyprctl y se
	// devuelve al apagarlo. Primero, lo que dejó una ejecución que se cayó.
	if sis.BorderResize != nil {
		app.borde = desktop.NuevoBorde(sis.BorderResize, rutaBorde, reg)
		app.borde.Aviso = func(texto string) {
			app.ind.Avisar(texto, time.Now())
			decir("Hyprland: general:resize_on_border apagado mientras el panel está encendido (se devuelve al apagarlo)")
		}
		if restaurado, err := app.borde.Recuperar(); err != nil {
			decir("aviso: no se pudo devolver general:resize_on_border: %v", err)
		} else if restaurado {
			decir("se devolvió general:resize_on_border de una ejecución anterior")
		}
	}
	app.nucleo, err = desktop.NuevoNucleo(desktop.Opciones{Dir: dirConf, Nombre: o.nombre, Escucha: o.escucha, Sistema: sis, Reg: reg,
		Permiso: app.pedirPermiso(o.permitir), Adelantar: o.adelantar, MDNS: o.mdns,
		Pantalla: func() (platform.Display, bool) {
			if app.pantallas == nil {
				return platform.Display{}, false
			}
			return app.pantallas.Actual()
		}})
	if err != nil {
		return err
	}
	if o.soloHuella {
		fmt.Fprintln(salida, app.nucleo.Huella())
		return nil
	}
	if modo == "proceso" {
		if o.mediapipe != motorWebview {
			m, err := abrirMotorNativo(app, o.dispositivo, o.manos, o.presupuesto)
			switch {
			case err == nil:
				defer m.Cerrar()
				app.cap = camaraNativa{m}
				app.cfg.Motor = motorNativo
				reg.Anotar(desktop.Linea{Tipo: desktop.TipoMediaPipe, Resultado: "CPU", Motor: motorNativo})
				decir("MediaPipe nativo listo (CPU, Pose cada %d cuadros, manos %s)", m.PoseCada(), o.manos)
			case o.mediapipe == motorNativo:
				return fmt.Errorf("-mediapipe nativo: %w", err)
			default:
				decir("aviso: MediaPipe nativo no disponible (%v): sigue en la webview", err)
				reg.Anotar(desktop.Linea{Tipo: desktop.TipoMediaPipe, Resultado: "sin_nativo", Motor: motorWebview})
			}
		}
		if app.cap == nil {
			app.cap = nuevaCaptura(o.dispositivo)
		}
	}
	var clip string
	if modo == "webview" {
		if clip, err = clipWebview(); err != nil {
			return err
		}
		if clip != "" {
			app.cfg.Clip = true
			decir("PRUEBA: la webview reproduce el clip %s en vez de abrir la cámara (LAZUL_CLIP)", filepath.Base(clip))
		}
	}
	if app.cfg.SegundoPlano {
		switch {
		case runtime.GOOS == "linux" && app.cfg.Motor != motorNativo && modo != "no":
			// La webview de WebKitGTK escondida deja de dar cuadros: sin el
			// motor nativo, la ventana se queda a la vista.
			app.cfg.SegundoPlano = false
			decir("aviso: -segundo-plano necesita MediaPipe nativo en Linux; la ventana queda a la vista")
		case prepararSegundoPlano():
			decir("segundo plano: WebView2 sin frenado de página escondida")
		default:
			decir("segundo plano: sin ventana a la vista (los ajustes: lazul -ajustes)")
		}
	}
	if modoControl == "tactil" {
		if sis.TactileActions == nil {
			return errors.New("el modo táctil solo está disponible en Linux y Windows")
		}
		tactil := &desktop.Tactil{Reg: reg, Acciones: sis.TactileActions, AlEvento: app.ind.Aplicar}
		app.flujo = tactil
		app.panel, err = desktop.NuevoPanel(rutaPanel, sis.AbsolutePointer)
		if err != nil {
			decir("aviso: no se cargó la calibración del panel: %v", err)
		}
		if p := os.Getenv("LAZUL_PRUEBA_ACTIVO"); p != "" {
			if p != pruebaAura && p != pruebaPuntero {
				return fmt.Errorf("LAZUL_PRUEBA_ACTIVO: %q no es %s ni %s", p, pruebaAura, pruebaPuntero)
			}
			// Solo para medir: la L ya encendida y en prueba (los gestos no
			// mandan teclas); el panel nunca toca.
			app.pruebaActivo = p
			tactil.ArrancaActivo = true
			tactil.Prueba(true, time.Now())
			app.panel.SinToques = true
			decir("PRUEBA: modo activo sin la L (LAZUL_PRUEBA_ACTIVO=%s), sin toques ni teclas", p)
		}
		app.panel.Acciones = sis.TactileActions
		app.panel.Tactil = sis.TouchScreen
		app.panel.Reg = reg
		app.panel.Borde = app.borde
		if !app.cfg.Reproducir {
			// Antes de preparar el táctil: así nace ya con la salida del
			// monitor con el foco y no hay que recrearlo.
			app.pantallas = desktop.NuevasPantallas(sis.Displays, sis.Spaces)
			app.pantallas.Reg = reg
			app.pantallas.AlCambiar = app.auraEnPantalla
			app.pantallas.Iniciar(time.Now())
			if d, ok := app.pantallas.Actual(); ok {
				decir("el panel controla el monitor %s", d.Name)
			}
		}
		if os.Getenv("LAZUL_DOS_MANOS") == "1" {
			// La primera mano maneja el cursor y aprieta el botón con el
			// pellizco (el panel sin táctil); la segunda toca.
			app.panel.Tactil = nil
			pt, errT := desktop.NuevoPanel(rutaPanel, nil)
			if errT != nil {
				decir("aviso: panel de la segunda mano: %v", errT)
			}
			pt.Tactil = sis.TouchScreen
			pt.Acciones = sis.TactileActions
			pt.Reg = reg
			if err := pt.Preparar(); err != nil {
				decir("aviso: táctil de la segunda mano: %v", err)
			}
			app.panelTactil = pt
			decir("DOS MANOS: la primera mano es el ratón (pellizco = clic) y la segunda toca")
		}
		if err := app.panel.Preparar(); err != nil {
			decir("aviso: %v", err)
		}
		if sis.Targets != nil && !app.cfg.Reproducir {
			usable := true
			if o.iman {
				// La accesibilidad de la sesión se enciende (si hace falta)
				// antes de leer: los navegadores solo se registran al
				// arrancar (ver desktop.PrepararAccesibilidad).
				ctxA11y, cancelar := context.WithTimeout(context.Background(), 3*time.Second)
				r := desktop.PrepararAccesibilidad(ctxA11y, sis.Accessibility, reg)
				cancelar()
				usable = r.Usable
				if r.Aviso != "" {
					decir("%s", r.Aviso)
					if r.Encendida {
						app.ind.Avisar(r.Aviso, time.Now())
					}
				}
			}
			if !usable {
				decir("imán sobre los botones: apagado (sin accesibilidad de la sesión)")
			} else {
				app.iman = desktop.NuevoIman(sis.Targets)
				app.iman.Encender(o.iman)
				app.panel.Iman = app.iman
				decir("imán sobre los botones: %v (-iman=false lo apaga)", o.iman)
			}
		}
	} else {
		app.flujo = &desktop.Vivo{Reg: reg, AlGesto: app.nucleo.Disparar}
	}
	if modoControl == "tactil" {
		// Agarrar y soltar entre equipos dentro del modo táctil (cotejo-lxghe7):
		// el puño sostenido sin dedo apoyado agarra; abrir la mano hacia un
		// lado suelta en el otro equipo.
		app.agarre = &desktop.Agarre{Reg: reg, AlGesto: app.nucleo.Disparar}
	}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	app.nucleo.Arrancar(ctx)
	go app.medir(ctx)
	if app.iman != nil {
		go app.iman.Correr(ctx)
	}
	e := app.nucleo.Estado()
	decir("huella %s", app.nucleo.Huella())
	decir("este equipo: «%s» %s · escucha %v · cámara %s · MediaPipe %s · modo %s · registro %s", e.Nombre, e.Huella, e.Direcciones, modo, app.cfg.Motor, modoControl, rutaReg)
	if e.Error != "" {
		decir("aviso: %s", e.Error)
	}
	if o.mostrarCodigo {
		app.AbrirCodigo()
	}
	if o.emparejarCon != "" {
		go func() {
			if err := app.nucleo.Emparejar(ctx, o.emparejarCon, o.codigo, ""); err != nil {
				decir("emparejar con %s: %v", o.emparejarCon, err)
				return
			}
			decir("emparejado con %s", o.emparejarCon)
		}()
	}

	sub, _ := fs.Sub(assets, "frontend")
	ventana, errVentana := desktop.LeerEstadoVentana(rutaVentana)
	if errVentana != nil {
		decir("aviso: no se restauró la ventana: %v", errVentana)
	}
	guardarVentana := func(c context.Context) {
		app.mu.Lock()
		x, y, ok := app.posIndicadorX, app.posIndicadorY, app.tienePosIndicador
		enAjuste := app.vistaCamara
		app.mu.Unlock()
		if !enAjuste || !ok {
			x, y = wruntime.WindowGetPosition(c)
		}
		e := desktop.EstadoVentana{Ancho: desktop.AnchoIndicador, Alto: desktop.AltoIndicador, X: x, Y: y, TienePosicion: true}
		if err := desktop.GuardarEstadoVentana(rutaVentana, e); err != nil {
			decir("aviso: no se guardó la ventana: %v", err)
		}
	}
	err = wails.Run(&options.App{
		Title:       o.titulo,
		Width:       desktop.AnchoIndicador,
		Height:      desktop.AltoIndicador,
		MinWidth:    desktop.AnchoVentanaMinimo,
		MinHeight:   desktop.AltoVentanaMinimo,
		Frameless:   true,
		AlwaysOnTop: true,
		StartHidden: iniciarVentanaOculta || app.cfg.SegundoPlano,
		AssetServer: &assetserver.Options{Assets: sub, Handler: manejadorApp{cam: manejador(app.cap), clip: clip}},
		OnStartup: func(c context.Context) {
			app.ctx = c
			// Windows arranca oculta: primero limita la region de entrada a la
			// pildora y marca la ventana como no activable. Asi nunca hay un
			// fotograma en que la superficie transparente pueda tapar otra app.
			if err := app.entrada.Preparar(); err != nil {
				decir("aviso: no se preparo la entrada del indicador: %v", err)
			}
			// El aura es una superficie layer-shell aparte de la ventana de
			// Wails (Wails v2 no da más de una ventana): transparente, encima
			// de todo, sin foco ni clics. Solo tiene sentido en modo táctil.
			app.crearAura()
			if ventana.TienePosicion {
				wruntime.WindowSetPosition(c, ventana.X, ventana.Y)
			} else if ancho, alto, ok := pantallaActual(c); ok {
				x, y := desktop.PosicionEnEsquina(desktop.AnchoIndicador, desktop.AltoIndicador, ancho, alto, desktop.MargenIndicador)
				wruntime.WindowSetPosition(c, x, y)
			}
			if len(cs) > 0 {
				go func() {
					app.reproducir(ctx, cs)
				}()
			}
			if o.duracion > 0 {
				go func() {
					time.Sleep(o.duracion)
					wruntime.Quit(c)
				}()
			}
			// systemctl --user stop (SIGTERM) o Ctrl+C cierran como «Salir»:
			// se devuelve el borde de Hyprland y se suelta el táctil.
			go func() {
				sig := make(chan os.Signal, 1)
				signal.Notify(sig, syscall.SIGTERM, os.Interrupt)
				<-sig
				decir("señal de cierre: salir")
				wruntime.Quit(c)
			}()
			if app.cfg.SegundoPlano && app.cfg.Motor == motorNativo && !app.cfg.Reproducir {
				// Sin ventana a la vista la página puede no correr: la
				// cámara la enciende Go (la página, si corre, la encuentra
				// ya encendida).
				go app.CamaraEncender()
			}
			app.mu.Lock()
			pendientes := app.ajustesPendientes
			app.ajustesPendientes = false
			app.mu.Unlock()
			if pendientes {
				go func() {
					time.Sleep(300 * time.Millisecond)
					app.AbrirAjustes()
				}()
			}
		},
		OnDomReady: func(c context.Context) {
			if app.cfg.SegundoPlano {
				app.mu.Lock()
				abierta := app.vistaCamara
				app.mu.Unlock()
				if !abierta {
					esconderVentana(app)
				}
				return
			}
			if err := app.entrada.Mostrar(c); err != nil {
				decir("aviso: no se mostro el indicador sin foco: %v", err)
				wruntime.WindowShow(c)
			}
		},
		OnBeforeClose: func(c context.Context) bool {
			guardarVentana(c)
			return false
		},
		OnShutdown: func(context.Context) {
			app.cerrarAura()
			app.entrada.Cerrar()
			if app.cap != nil {
				app.cap.apagar()
			}
			app.flujo.Parar(time.Now())
			if app.panel != nil {
				app.panel.Parar()
			}
			// Si se cierra con el panel encendido, devolver el borde igual
			// que al apagarlo (Parar no cambia el interruptor).
			if app.borde != nil {
				_ = app.borde.Restaurar()
			}
			e := app.nucleo.Estado()
			decir("fin · última acción: %s · último recibido: %s", e.Accion, e.Recibido)
			cancel()
		},
		Bind:             []interface{}{app},
		BackgroundColour: &options.RGBA{R: 16, G: 20, B: 40, A: 0},
		Windows: &windows.Options{
			WebviewIsTransparent:              true,
			WindowIsTranslucent:               true,
			DisableFramelessWindowDecorations: true,
			WindowClassName:                   claseVentanaLazul,
		},
		// Sin esto Wails deja WebKitGTK sin aceleración y no hay WebGL: MediaPipe no corre.
		Linux: &linux.Options{WebviewGpuPolicy: linux.WebviewGpuPolicyOnDemand, ProgramName: "lazul", WindowIsTranslucent: true},
	})
	return err
}
