//go:build linux

package main

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/Rafael088/lazul/desktop"
)

// rutaUnidad: ~/.config/systemd/user/lazul.service.
func rutaUnidad() (string, error) {
	d, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(d, "systemd", "user", desktop.NombreUnidad), nil
}

func systemctl(args ...string) (string, error) {
	out, err := exec.Command("systemctl", append([]string{"--user"}, args...)...).CombinedOutput()
	return strings.TrimSpace(string(out)), err
}

// arranqueEncender escribe la unidad con este ejecutable y la habilita para
// la próxima sesión (no la arranca: la app ya está abierta).
func arranqueEncender(args []string) error {
	if _, err := exec.LookPath("systemctl"); err != nil {
		return fmt.Errorf("arranque: sin systemd de usuario (%w)", errArranqueNoDisponible)
	}
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	if r, err := filepath.EvalSymlinks(exe); err == nil {
		exe = r
	}
	ruta, err := rutaUnidad()
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(ruta), 0o755); err != nil {
		return err
	}
	if err := os.WriteFile(ruta, []byte(desktop.UnidadSystemd(exe, args)), 0o644); err != nil {
		return err
	}
	if out, err := systemctl("daemon-reload"); err != nil {
		return fmt.Errorf("systemctl daemon-reload: %v %s", err, out)
	}
	if out, err := systemctl("enable", desktop.NombreUnidad); err != nil {
		return fmt.Errorf("systemctl enable: %v %s", err, out)
	}
	return nil
}

// arranqueApagar la deshabilita y borra el archivo: no queda nada.
func arranqueApagar() error {
	ruta, err := rutaUnidad()
	if err != nil {
		return err
	}
	if _, err := os.Stat(ruta); errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if out, err := systemctl("disable", desktop.NombreUnidad); err != nil {
		return fmt.Errorf("systemctl disable: %v %s", err, out)
	}
	if err := os.Remove(ruta); err != nil {
		return err
	}
	_, _ = systemctl("daemon-reload")
	return nil
}

func arranqueEstado() EstadoArranque {
	if _, err := exec.LookPath("systemctl"); err != nil {
		return EstadoArranque{Error: "sin systemd de usuario"}
	}
	ruta, err := rutaUnidad()
	if err != nil {
		return EstadoArranque{Error: err.Error()}
	}
	e := EstadoArranque{Disponible: true, Donde: ruta}
	if _, err := os.Stat(ruta); err != nil {
		return e
	}
	out, _ := systemctl("is-enabled", desktop.NombreUnidad)
	e.Encendido = out == "enabled"
	return e
}
