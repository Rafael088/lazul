//go:build !linux

package main

type posHypr struct{ x, y int }

func hyprAjustes(bool, int, int, posHypr, bool) (posHypr, bool) { return posHypr{}, false }
