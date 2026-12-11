//go:build !linux

package nativo

// Fuera de Linux no hay motor nativo: sin lectura, el presupuesto no actúa.
func cpuProceso() (float64, bool) { return 0, false }
