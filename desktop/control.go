package desktop

import (
	"bufio"
	"errors"
	"fmt"
	"net"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

// Control: la app en segundo plano (cotejo-a7jcjk) no tiene ventana a la
// vista, así que una segunda invocación del programa le pide cosas a la que ya
// corre por un socket local (AF_UNIX, también en Windows 10+), en la carpeta de
// estado del usuario. Solo entiende unas pocas órdenes fijas; no lleva datos.
// Con -estado distinto (mediciones, e2e) cada instancia tiene su propio
// socket y no se pisan.

const NombreControl = "control.sock"

// Órdenes del control.
const (
	OrdenAjustes  = "ajustes"  // mostrar la ventana de ajustes (vista de cámara, calibrar)
	OrdenSalir    = "salir"    // cerrar la app
	OrdenEsconder = "esconder" // cerrar los ajustes (en segundo plano, esconder la ventana)
	OrdenHola     = "hola"     // ¿hay alguien? (no hace nada)
)

// ErrNadieEscucha: no hay ninguna app abierta con ese socket.
var ErrNadieEscucha = errors.New("no hay ninguna app de Lazul abierta")

// ErrYaAbierta: otra app ya atiende ese socket.
var ErrYaAbierta = errors.New("ya hay una app de Lazul abierta")

// RutaControl es el socket dentro de la carpeta de estado.
func RutaControl(dirEstado string) string { return filepath.Join(dirEstado, NombreControl) }

// Control atiende el socket hasta Cerrar.
type Control struct {
	ln   net.Listener
	ruta string
	once sync.Once
}

// EscucharControl abre el socket y llama a atender con cada orden conocida
// (en su propia goroutine). Si otra app ya responde ahí devuelve ErrYaAbierta;
// un socket que quedó de una app que se cayó se borra.
func EscucharControl(ruta string, atender func(orden string)) (*Control, error) {
	if err := PedirControl(ruta, OrdenHola); err == nil {
		return nil, ErrYaAbierta
	}
	if err := os.MkdirAll(filepath.Dir(ruta), 0o700); err != nil {
		return nil, err
	}
	_ = os.Remove(ruta)
	ln, err := net.Listen("unix", ruta)
	if err != nil {
		return nil, fmt.Errorf("control: %w", err)
	}
	_ = os.Chmod(ruta, 0o600)
	c := &Control{ln: ln, ruta: ruta}
	go c.servir(atender)
	return c, nil
}

func (c *Control) servir(atender func(string)) {
	for {
		con, err := c.ln.Accept()
		if err != nil {
			return
		}
		go func() {
			defer con.Close()
			_ = con.SetDeadline(time.Now().Add(2 * time.Second))
			linea, err := bufio.NewReader(con).ReadString('\n')
			if err != nil {
				return
			}
			orden := strings.TrimSpace(linea)
			switch orden {
			case OrdenHola:
			case OrdenAjustes, OrdenSalir, OrdenEsconder:
				go atender(orden)
			default:
				fmt.Fprintf(con, "orden desconocida\n")
				return
			}
			fmt.Fprintf(con, "ok\n")
		}()
	}
}

// Cerrar deja de escuchar y borra el socket.
func (c *Control) Cerrar() {
	if c == nil {
		return
	}
	c.once.Do(func() {
		_ = c.ln.Close()
		_ = os.Remove(c.ruta)
	})
}

// PedirControl manda una orden a la app que escucha en ruta. ErrNadieEscucha
// si no hay ninguna.
func PedirControl(ruta, orden string) error {
	con, err := net.DialTimeout("unix", ruta, time.Second)
	if err != nil {
		return ErrNadieEscucha
	}
	defer con.Close()
	_ = con.SetDeadline(time.Now().Add(2 * time.Second))
	if _, err := fmt.Fprintf(con, "%s\n", orden); err != nil {
		return ErrNadieEscucha
	}
	r, err := bufio.NewReader(con).ReadString('\n')
	if err != nil {
		return ErrNadieEscucha
	}
	if r = strings.TrimSpace(r); r != "ok" {
		return errors.New(r)
	}
	return nil
}
