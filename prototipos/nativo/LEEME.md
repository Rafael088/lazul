# MediaPipe nativo (fuera de WebKit)

Prototipo para el criterio 5 de dec-uaex (CPU en Linux): ¿baja la CPU si la inferencia de la
mano corre en un proceso nativo en vez de la webview? Diagnóstico previo en
`.dev/diag-cpu-2026-11-22/LEEME.md` (fuera del repo): decodificar el JPEG y pasar el cuadro a la
webview cuesta ~28 puntos y mover el cuadro crudo por el AssetServer cuesta más.

## Cómo se llega a MediaPipe desde Go

El paquete `mediapipe` de PyPI (1.3.0) es una capa ctypes sobre `libmediapipe` (API en C de
MediaPipe Tasks, símbolos `VERS_1.0`, `MpHandLandmarker*`, `MpPoseLandmarker*`, `MpImage*`).
Viene para Linux x86_64/aarch64, Windows x64/arm64 y macOS arm64. `go/` la llama por cgo con la
cabecera mínima `go/mp.h` (copiada de las estructuras ctypes del paquete).

- Solo depende de libc, libEGL y libGLESv2: no necesita la NVIDIA con el delegado CPU.
- Pesa 125 MB sin comprimir (trae todas las tareas).
- Red: trae la URL de telemetría `play.googleapis.com/log`, pero en 30 s de uso desde Go el
  proceso no abrió ningún socket (06-dic, `ss` cada 0,5 s). Volver a comprobarlo en una sesión
  larga antes de llevarlo a la app: el video y los puntos nunca salen del equipo.

## Preparar

    uv venv -p 3.12 .venv && uv pip install -p .venv/bin/python mediapipe numpy
    cd go && ln -sf ../../.venv/lib/python3.12/site-packages/mediapipe/tasks/c/libmediapipe.so lib/ && go build -o medir .

El modelo es el mismo de la app: `desktop/app/frontend/vendor/hand_landmarker.task`.

## Medir

    ./grabar-clip.sh clips/mano.mkv 60      # una vez, con la mano moviéndose como en el panel
    ./medir-clip.sh clips/mano.mkv          # todas las variantes sobre el mismo clip

`go/medir` y `medir.py` sin `-archivo` leen la webcam en vivo (ffmpeg, MJPEG 640x480 a 30 fps,
igual que la app). CPU = este proceso + ffmpeg, en % de un núcleo.

## Primeras cifras (06-dic, sin mano, 30 fps)

| Variante | CPU |
|---|---|
| App actual, webview + NVIDIA (dato del 21-nov, sin mano) | ~60 % |
| Python, mano + Pose cada 3, delegado CPU | 46 % |
| Python, delegado GPU | 58 % |
| Go y Python, solo mano, mismo clip | 50 % |

Falta lo que decide: con la mano dentro del panel (la app gastaba 104 % sin navegador y
116–122 % con Zen y un video).
