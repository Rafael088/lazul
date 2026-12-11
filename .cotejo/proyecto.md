---
id: proyecto
version: 0.1.0
---
# lazul

## Objetivo
Lazul convierte la pantalla de un computador Windows o Linux en una pantalla táctil que se maneja en el aire, con la webcam que ya tienes y sin hardware extra. Es para cuando no tienes el ratón a mano: dar clase o presentar de pie, o el PC lejos. No promete reemplazar al ratón. La 0.2.0 se validó con dec-uaex (el criterio 5, CPU en Linux con navegador, quedó pendiente). Gratis si lo configuras tú con IA (repo FSL, docs/configurar-con-ia.md); la edición lista para usar se cobra al lanzar, feb-2027, sin preventa (dec-gsbj, dec-h80x). El video y los puntos de la mano nunca salen del equipo.
## Stack
Núcleo en Go. Escritorio con Wails. Linux: cámara por ffmpeg y MediaPipe nativo dentro del proceso (libmediapipe por cgo, dec-st4s); Windows: MediaPipe Hand Landmarker y Pose en la webview. Salida por pantalla táctil virtual (dec-yp1a): uinput en Linux (Hyprland) e InjectTouchInput en Windows, con imán por AT-SPI y UI Automation. Contratos en proto/ con tipos generados. Web en Next.js (lazul.app, lista de espera); Android en Kotlin, después. Repo público con licencia FSL.
## Siguiente paso
v0.3.0 en la rama prototipo-mediapipe-nativo (x0vidr + lxghe7 + a7jcjk unidas, sin PR a master): el dueño la prueba con la mano (CPU con -presupuesto, agarrar y soltar entre PCs, segundo plano y arranque al iniciar sesión); si pasa, PR a master. Después: la edición de pago para feb-2027 (instalador, calibración guiada, licencia, actualizaciones).
