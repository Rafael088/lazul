package main

import (
	"fmt"
	"io/fs"

	"github.com/Rafael088/lazul/desktop/app/nativo"
)

// abrirMotorNativo carga libmediapipe (junto al ejecutable o
// $LAZUL_MEDIAPIPE) con los modelos que van dentro del programa y conecta el
// motor al mismo recorrido que los cuadros de la página (dec-st4s).
func abrirMotorNativo(a *App, dispositivo, manos string) (*nativo.Motor, error) {
	lib, err := nativo.Buscar()
	if err != nil {
		return nil, err
	}
	mano, err := fs.ReadFile(assets, "frontend/vendor/hand_landmarker.task")
	if err != nil {
		return nil, fmt.Errorf("modelo de mano: %w", err)
	}
	pose, err := fs.ReadFile(assets, "frontend/vendor/pose_landmarker_lite.task")
	if err != nil {
		return nil, fmt.Errorf("modelo de Pose: %w", err)
	}
	return nativo.Nuevo(nativo.Opciones{Biblioteca: lib, ModeloMano: mano, ModeloPose: pose, Manos: manos,
		Dispositivo: dispositivo, AlCuadro: a.cuadroNativo, AlError: a.CamaraError})
}
