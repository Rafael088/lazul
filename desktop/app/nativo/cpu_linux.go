//go:build linux

package nativo

import "syscall"

// cpuProceso: segundos de CPU de todo el proceso (todos sus hilos, también
// los de MediaPipe). ok es false si no se pudo leer.
func cpuProceso() (float64, bool) {
	var ru syscall.Rusage
	if err := syscall.Getrusage(syscall.RUSAGE_SELF, &ru); err != nil {
		return 0, false
	}
	return float64(ru.Utime.Nano()+ru.Stime.Nano()) / 1e9, true
}
