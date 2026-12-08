//go:build !linux && !windows

package main

func arranqueEncender([]string) error { return errArranqueNoDisponible }
func arranqueApagar() error           { return nil }
func arranqueEstado() EstadoArranque  { return EstadoArranque{Error: errArranqueNoDisponible.Error()} }
