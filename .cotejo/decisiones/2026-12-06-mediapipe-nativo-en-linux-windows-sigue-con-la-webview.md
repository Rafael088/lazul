---
id: dec-st4s
fecha: 2026-12-06
temas: [gestos, arquitectura, linux]
estado: aceptada
autor: dueño
reemplaza: dec-7tgj
aceptada_el: 2026-12-06
---
# MediaPipe nativo en Linux; Windows sigue con la webview

Prototipo prototipos/nativo (rama prototipo-mediapipe-nativo, LEEME con tablas). En Linux la inferencia en WebKitGTK es la que rompe el criterio 5 de dec-uaex: con la mano en el panel la app gasta 105,7 % de un núcleo sin navegador y 101,7 % con Zen + video; libmediapipe (API C de MediaPipe Tasks, paquete PyPI 1.3.0) llamada desde Go por cgo gasta 48,9 % y 52,8 % a 30 fps, con delegado CPU y sin NVIDIA. Sin sockets en 10 min (la librería trae la URL de telemetría play.googleapis.com/log: dejar una prueba que lo vigile). Peso: 100 MB con strip, 26–29 MB comprimida. En Windows no conviene: el paquete viene sin GPU y por CPU gasta 86–112 % (24 ms por cuadro), contra ≈74 % de la app en WebView2 con GPU. Decisión: (1) Linux corre MediaPipe Hands + Pose en un proceso nativo (Go + cgo) detrás de la misma interfaz de fuente de cuadros de desktop/; la webview queda solo para el indicador y la vista. (2) Windows no cambia: getUserMedia + MediaPipe en WebView2. (3) Pose espaciada y una sola mano con búsqueda periódica de la segunda, como hoy. (4) Se reemplaza el punto 4 de dec-7tgj («no hace falta el plan B nativo»). La cámara de Linux sigue por ffmpeg.
