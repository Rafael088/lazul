package nativo

import (
	"os"
	"strconv"
	"strings"
)

// Sockets cuenta los sockets abiertos por el proceso pid (en /proc/PID/fd).
// El motor no puede abrir ninguno: el video y los puntos nunca salen del
// equipo, y libmediapipe trae la URL de telemetría play.googleapis.com/log.
func Sockets(pid int) int {
	dir := "/proc/" + strconv.Itoa(pid) + "/fd"
	es, err := os.ReadDir(dir)
	if err != nil {
		return -1
	}
	n := 0
	for _, e := range es {
		if l, err := os.Readlink(dir + "/" + e.Name()); err == nil && strings.HasPrefix(l, "socket:") {
			n++
		}
	}
	return n
}
