//go:build windows

package main

import (
	"errors"
	"os"
	"path/filepath"

	"github.com/Rafael088/lazul/desktop"
	"golang.org/x/sys/windows/registry"
)

// El Administrador de tareas apaga una app de arranque sin borrar su valor
// de Run: lo marca en StartupApproved (primer byte impar = apagada).
const claveAprobadas = `Software\Microsoft\Windows\CurrentVersion\Explorer\StartupApproved\Run`

func arranqueEncender(args []string) error {
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	if r, err := filepath.EvalSymlinks(exe); err == nil {
		exe = r
	}
	k, _, err := registry.CreateKey(registry.CURRENT_USER, desktop.ClaveRunWindows, registry.SET_VALUE)
	if err != nil {
		return err
	}
	defer k.Close()
	if err := k.SetStringValue(desktop.ValorRunWindows, desktop.LineaRunWindows(exe, args)); err != nil {
		return err
	}
	// Si el dueño la había apagado en el Administrador de tareas, encender
	// desde Lazul la vuelve a aprobar.
	if a, err := registry.OpenKey(registry.CURRENT_USER, claveAprobadas, registry.SET_VALUE); err == nil {
		_ = a.DeleteValue(desktop.ValorRunWindows)
		a.Close()
	}
	return nil
}

func arranqueApagar() error {
	k, err := registry.OpenKey(registry.CURRENT_USER, desktop.ClaveRunWindows, registry.SET_VALUE)
	if err != nil {
		return nil
	}
	defer k.Close()
	if err := k.DeleteValue(desktop.ValorRunWindows); err != nil && !errors.Is(err, registry.ErrNotExist) {
		return err
	}
	if a, err := registry.OpenKey(registry.CURRENT_USER, claveAprobadas, registry.SET_VALUE); err == nil {
		_ = a.DeleteValue(desktop.ValorRunWindows)
		a.Close()
	}
	return nil
}

func arranqueEstado() EstadoArranque {
	e := EstadoArranque{Disponible: true, Donde: `HKCU\` + desktop.ClaveRunWindows + `\` + desktop.ValorRunWindows}
	k, err := registry.OpenKey(registry.CURRENT_USER, desktop.ClaveRunWindows, registry.QUERY_VALUE)
	if err != nil {
		return e
	}
	defer k.Close()
	if _, _, err := k.GetStringValue(desktop.ValorRunWindows); err != nil {
		return e
	}
	e.Encendido = true
	if a, err := registry.OpenKey(registry.CURRENT_USER, claveAprobadas, registry.QUERY_VALUE); err == nil {
		if b, _, err := a.GetBinaryValue(desktop.ValorRunWindows); err == nil && len(b) > 0 && b[0]&1 == 1 {
			e.Encendido = false
			e.Error = "apagada en el Administrador de tareas"
		}
		a.Close()
	}
	return e
}
