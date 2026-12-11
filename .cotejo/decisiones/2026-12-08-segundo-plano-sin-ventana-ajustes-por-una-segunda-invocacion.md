---
id: dec-tclr
fecha: 2026-12-08
temas: [arquitectura, escritorio, linux, windows]
estado: aceptada
autor: opus
aceptada_el: 2026-12-10
---
# Segundo plano: sin ventana, ajustes por una segunda invocación y arranque apagado por defecto

cotejo-a7jcjk (v0.3.0). Decisión: (1) lazul -segundo-plano corre sin ventana a la vista; lo único encima de todo es el aura cuando la L enciende el modo. Sin la bandera la app abre como antes (píldora). (2) Una sola app por usuario: un socket local control.sock en la carpeta de estado; abrir Lazul otra vez o lazul -ajustes muestra los ajustes de la que corre (y -esconder, -salir). Se descarta SingleInstanceLock de Wails (actúa después de abrir el puerto y la cámara) y la bandeja (Wails v2 no la tiene en Linux). (3) Linux: los cuadros los da el MediaPipe nativo (dec-st4s) y la cámara la enciende Go; sin libmediapipe el segundo plano no se usa y la ventana queda a la vista. Arranque con una unidad systemd de usuario atada a graphical-session.target (no autostart XDG). (4) Windows: la ventana se esconde de verdad (SW_HIDE): WebView2 sigue dando cuadros, pero Windows 11 le aplica EcoQoS y la CPU sube 15-25 % (132 % a los 7 min); Lazul se lo quita a su proceso y a los de WebView2 con SetProcessInformation, más los argumentos de Chromium contra el frenado. La ventana fuera de pantalla queda de reserva (LAZUL_SEGUNDO_PLANO_WIN=fuera). Arranque por el valor Lazul de HKCU Run (no carpeta Inicio ni tarea programada). (5) El arranque al iniciar sesión viene apagado; se enciende con la casilla de los ajustes o lazul -arranque on, y siempre lleva -segundo-plano. Medido sin mano (clip + LAZUL_PRUEBA_ACTIVO=aura): Linux escondida 76,5 % y 28,0 fps contra 80,8 % y 25,4 a la vista (medias de 4 pares quietos); Windows escondida 66-73 % y 28,5-28,7 fps contra 65-71 % y 28,5-28,8, y 68 % durante 7 min. Informe: docs/informes/2026-12-08-segundo-plano.md.
