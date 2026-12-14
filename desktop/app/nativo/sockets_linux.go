package nativo

import (
	"bufio"
	"os"
	"strconv"
	"strings"
)

// Sockets cuenta los sockets de red (TCP y UDP, IPv4 e IPv6) abiertos por el
// proceso pid. El motor no puede abrir ninguno: el video y los puntos nunca
// salen del equipo, y libmediapipe trae su telemetría (play.googleapis.com/log),
// que bloquearTelemetria corta. Los sockets locales (unix, netlink) no
// cuentan: no salen del equipo y GTK o ffmpeg pueden tenerlos. -1 si no se
// pudo leer.
func Sockets(pid int) int {
	dir := "/proc/" + strconv.Itoa(pid) + "/fd"
	es, err := os.ReadDir(dir)
	if err != nil {
		return -1
	}
	inodos := map[string]bool{}
	for _, e := range es {
		if l, err := os.Readlink(dir + "/" + e.Name()); err == nil && strings.HasPrefix(l, "socket:[") {
			inodos[strings.TrimSuffix(strings.TrimPrefix(l, "socket:["), "]")] = true
		}
	}
	if len(inodos) == 0 {
		return 0
	}
	n := 0
	for _, tabla := range []string{"tcp", "tcp6", "udp", "udp6"} {
		f, err := os.Open("/proc/" + strconv.Itoa(pid) + "/net/" + tabla)
		if err != nil {
			continue
		}
		s := bufio.NewScanner(f)
		s.Scan() // cabecera
		for s.Scan() {
			// sl local remoto st tx:rx tr:when retrnsmt uid timeout inodo …
			if c := strings.Fields(s.Text()); len(c) > 9 && inodos[c[9]] {
				n++
			}
		}
		f.Close()
	}
	return n
}
