//go:build !linux || !cgo

package nativo

// Fuera de Linux con cgo no hay motor nativo: Windows sigue con MediaPipe en
// WebView2 (dec-st4s) y compila con CGO_ENABLED=0.
func abrirModelos(opcionesModelos) (modelos, error) { return nil, ErrNoDisponible }
