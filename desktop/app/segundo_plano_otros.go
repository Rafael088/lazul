//go:build !windows

package main

import wruntime "github.com/wailsapp/wails/v2/pkg/runtime"

// esconderVentana: en Linux la ventana se esconde sin más (los cuadros los da
// el motor nativo).
func esconderVentana(a *App) { wruntime.WindowHide(a.ctx) }

// sinAhorroDeEnergia: solo Windows (EcoQoS).
func sinAhorroDeEnergia() int { return 0 }

// prepararSegundoPlano: en Linux los cuadros los da el motor nativo, sin la
// webview; no hay nada que preparar.
func prepararSegundoPlano() bool { return false }

// ventanaVisible: en Linux lo dice Hyprland (hyprctl clients), no la app.
func ventanaVisible() string { return "" }
