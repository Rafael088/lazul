package desktop

import "strings"

// Arranque al iniciar sesión (cotejo-a7jcjk). Lo que se escribe en el sistema
// sale de aquí, puro y con pruebas; quién lo escribe está en desktop/app
// (arranque_linux.go, arranque_windows.go).
//
// Linux: una unidad systemd de usuario atada a graphical-session.target (la
// sesión de Hyprland con uwsm la alcanza al entrar y la para al salir).
// Windows: el valor «Lazul» en HKCU\...\CurrentVersion\Run, que el
// Administrador de tareas también deja apagar (pestaña «Aplicaciones de
// arranque»).

const (
	NombreUnidad      = "lazul.service"
	ClaveRunWindows   = `Software\Microsoft\Windows\CurrentVersion\Run`
	ValorRunWindows   = "Lazul"
	ArgSegundoPlano   = "-segundo-plano"
	DescripcionUnidad = "Lazul: pantalla táctil en el aire (segundo plano)"
)

// UnidadSystemd es el texto de ~/.config/systemd/user/lazul.service: la app
// en segundo plano, que vuelve a arrancar si se cae (no si se cierra bien).
func UnidadSystemd(exe string, args []string) string {
	partes := []string{comillasSystemd(exe), ArgSegundoPlano}
	for _, a := range args {
		partes = append(partes, comillasSystemd(a))
	}
	return "[Unit]\n" +
		"Description=" + DescripcionUnidad + "\n" +
		"PartOf=graphical-session.target\n" +
		"After=graphical-session.target\n" +
		"\n[Service]\n" +
		"ExecStart=" + strings.Join(partes, " ") + "\n" +
		"Restart=on-failure\n" +
		"RestartSec=5\n" +
		"\n[Install]\n" +
		"WantedBy=graphical-session.target\n"
}

// comillasSystemd: systemd parte ExecStart por espacios, expande %x y $VAR.
func comillasSystemd(s string) string {
	s = strings.ReplaceAll(s, "%", "%%")
	s = strings.ReplaceAll(s, "$", "$$")
	if s != "" && !strings.ContainsAny(s, " \t\"'\\") {
		return s
	}
	s = strings.ReplaceAll(s, `\`, `\\`)
	s = strings.ReplaceAll(s, `"`, `\"`)
	return `"` + s + `"`
}

// LineaRunWindows es el valor de Run: el ejecutable entre comillas (la ruta
// suele llevar espacios) y los argumentos.
func LineaRunWindows(exe string, args []string) string {
	partes := []string{`"` + exe + `"`, ArgSegundoPlano}
	for _, a := range args {
		if strings.ContainsAny(a, " \t") {
			a = `"` + a + `"`
		}
		partes = append(partes, a)
	}
	return strings.Join(partes, " ")
}
