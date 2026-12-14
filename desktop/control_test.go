package desktop

import (
	"errors"
	"net"
	"os"
	"path/filepath"
	"testing"
	"time"
)

// dirCorto: los sockets AF_UNIX no aceptan rutas largas (108 bytes en Linux)
// y t.TempDir puede pasarse.
func dirCorto(t *testing.T) string {
	t.Helper()
	d, err := os.MkdirTemp("", "lzc")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.RemoveAll(d) })
	return d
}

func TestControlLlevaLaOrdenALaApp(t *testing.T) {
	ruta := RutaControl(dirCorto(t))
	llegan := make(chan string, 4)
	c, err := EscucharControl(ruta, func(o string) { llegan <- o })
	if err != nil {
		t.Fatal(err)
	}
	defer c.Cerrar()
	for _, o := range []string{OrdenAjustes, OrdenEsconder, OrdenSalir} {
		if err := PedirControl(ruta, o); err != nil {
			t.Fatalf("%s: %v", o, err)
		}
		select {
		case got := <-llegan:
			if got != o {
				t.Fatalf("llegó %q, se pidió %q", got, o)
			}
		case <-time.After(2 * time.Second):
			t.Fatalf("%s no llegó", o)
		}
	}
	// hola no molesta a la app; una orden desconocida se rechaza.
	if err := PedirControl(ruta, OrdenHola); err != nil {
		t.Fatal(err)
	}
	if err := PedirControl(ruta, "borrar-todo"); err == nil || errors.Is(err, ErrNadieEscucha) {
		t.Fatalf("una orden desconocida debe rechazarse: %v", err)
	}
	select {
	case got := <-llegan:
		t.Fatalf("no debía llegar nada y llegó %q", got)
	case <-time.After(100 * time.Millisecond):
	}
}

func TestControlUnaSolaApp(t *testing.T) {
	ruta := RutaControl(dirCorto(t))
	c, err := EscucharControl(ruta, func(string) {})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := EscucharControl(ruta, func(string) {}); !errors.Is(err, ErrYaAbierta) {
		t.Fatalf("la segunda debía ver ErrYaAbierta: %v", err)
	}
	c.Cerrar()
	if err := PedirControl(ruta, OrdenAjustes); !errors.Is(err, ErrNadieEscucha) {
		t.Fatalf("cerrada, nadie debía escuchar: %v", err)
	}
	if _, err := os.Stat(ruta); !os.IsNotExist(err) {
		t.Fatalf("Cerrar debía borrar el socket: %v", err)
	}
}

func TestControlBorraElSocketDeUnaAppCaida(t *testing.T) {
	d := dirCorto(t)
	ruta := filepath.Join(d, NombreControl)
	// Un socket que nadie atiende, como el que deja una app que se cayó.
	ln, err := net.Listen("unix", ruta)
	if err != nil {
		t.Skipf("sin AF_UNIX: %v", err)
	}
	if ul, ok := ln.(*net.UnixListener); ok {
		ul.SetUnlinkOnClose(false)
	}
	ln.Close()
	if _, err := os.Stat(ruta); err != nil {
		t.Skipf("el sistema borró el socket al cerrar: %v", err)
	}
	c, err := EscucharControl(ruta, func(string) {})
	if err != nil {
		t.Fatalf("debía reemplazar el socket viejo: %v", err)
	}
	c.Cerrar()
}
