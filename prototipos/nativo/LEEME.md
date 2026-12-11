# MediaPipe nativo (fuera de WebKit)

> Ya está en la app (cotejo-reb7vz): `desktop/app/nativo`, la librería con
> `desktop/app/traer-mediapipe.sh` y la medición con `./dev app medir`. Esto queda
> como registro de la prueba.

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
- Peso: 131 MB tal cual, 100 MB con `strip --strip-unneeded`, 26–29 MB comprimida (xz / zstd -19)
  dentro de un instalador. Trae todas las tareas de MediaPipe.
- Red: trae la URL de telemetría `play.googleapis.com/log`, pero desde Go no abrió ningún socket
  ni en 30 s ni en 10 min seguidos sobre el clip (06-dic, 1.145 muestras de `/proc/PID/fd` y `ss`
  cada 0,5 s). En la app conviene dejar una prueba que lo vigile: el video y los puntos nunca
  salen del equipo.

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

## Con la mano (06-dic, PC Linux i5-11300H, mismo día y misma luz)

En vivo, la persona moviendo la mano como en el panel. App = `./dev app` (master ff4f627, NVIDIA),
muestras «panel sí, mano sí» de `analizar-cpu.py`. Nativo = `medir.py` con mano + Pose cada 3, delegado CPU.

| Condición | App actual | Nativo |
|---|---|---|
| Sin navegador | 105,7 % · 29,8 fps (49 muestras, 39 sobre 100 %) | **48,9 %** · 30,0 fps (mano en 55 % de los cuadros) |
| Zen + video de YouTube | 101,7 % · 29,8 fps (34 muestras) | **52,8 %** · 30,0 fps (mano en 99,5 %) |

Sobre el clip `clips/mano-siempre.mkv` (60 s, mano en todos los cuadros; no se versiona), 45 s cada una:

| Variante | CPU | Mano ms (p95) |
|---|---|---|
| Go, solo mano | 32,6 % | 8,5 (9,4) |
| Go, XNNPACK forzado | 36,9 % | 9,5 (16,0) |
| Go, `num_hands` 2 | 63,7 % | 18,9 (29,3) |
| Python, solo mano | 39,1 % | 10,2 (17,9) |
| Python, mano + Pose cada 3 | 73,6 % | 14,8 (27,6) |

Lectura:
- El nativo gasta la mitad que la app con la mano en el panel, a 30 fps, **sin NVIDIA** y sin que
  el navegador abierto lo empeore. Cumpliría el criterio 5 (menos de un núcleo) con margen.
- La Pose pesa: entre 15 y 35 puntos según la corrida. La app ya la corre cada ~6 cuadros; en el
  nativo también conviene espaciarla.
- Seguir una sola mano y buscar la segunda de vez en cuando (como la app hoy) sigue siendo
  necesario: `num_hands` 2 casi duplica el costo.
- Hay ruido entre corridas (Go 32,6 % y Python 39,1 % con la misma tarea): comparar dentro de la
  misma sesión.

Lo que faltaba para decidir (Windows, red en sesión larga, peso) está abajo. Decisión del dueño
(06-dic): **nativo solo en Linux; Windows sigue con la webview.**

## Sesión larga (06-dic)

10 min seguidos sobre el clip con mano: 18.001 cuadros a 30 fps, CPU 56,3 % (mano 15 ms de media).
Es más alto que las corridas de 45 s porque mientras tanto se comprimía la librería con xz y zstd
en el mismo equipo: vale para la red, no como cifra de CPU.

## Windows (06-dic, Ryzen 5 7520U, con corriente, plan Equilibrado)

`medir.py` con dos cambios para Windows (CPU por psutil, cámara por dshow; no versionado), mismo
clip `mano-siempre.mkv`, 45 s cada una. El MediaPipe de PyPI para Windows viene **sin GPU**
(«InferenceCalculatorLiteRt was built without GPU support»): solo delegado CPU.

| Variante | CPU | fps | Mano ms (p95) |
|---|---|---|---|
| Nativo, solo mano | 86,0 % | 30,0 | 24,4 (26,8) |
| Nativo, mano + Pose cada 6 | 91,7 % | 30,0 | 22,1 (24,0) |
| Nativo, mano + Pose cada 3 | 112,1 % | 28,3 | 25,4 (28,3) |
| App actual (WebView2 con GPU), con mano, registro del 27-nov | 67–93 % (mediana ≈74) | 29 | 15–19 |

Lectura: en Windows la inferencia por CPU tarda más del doble que en Linux y la webview ya corre
en la gráfica sin el costo de pasar el cuadro que paga WebKitGTK. El nativo no gana nada ahí.
