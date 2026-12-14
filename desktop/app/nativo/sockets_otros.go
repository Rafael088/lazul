//go:build !linux

package nativo

// Sockets solo sabe contar en Linux.
func Sockets(int) int { return -1 }
