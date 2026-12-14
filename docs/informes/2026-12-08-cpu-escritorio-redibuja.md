# CPU del MediaPipe nativo cuando el escritorio redibuja (cotejo-x0vidr, 08-dic)

PC Linux i5-11300H, Hyprland en eDP-1 2880×1800 a 90 Hz, clip `mano-siempre.mkv`, sin NVIDIA
(`LAZUL_GPU=intel`), perfil de energía «performance» retenido solo durante cada medición
(`powerprofilesctl launch`). Durante toda la sesión había un video en pantalla completa en el
navegador: Hyprland a 5–9 % y la iGPU activa, la misma condición de los picos del 07-dic.

## Qué frena la inferencia

- El freno se reproduce **sin la mano y sin la app**: el medidor suelto (`./dev app medir`) sobre
  el clip, con el escritorio redibujando un video, da mano 16,6 ms (p50 14,2, p95 44,6) y Pose
  22 ms, contra 9,3 ms con el escritorio quieto (07-dic). 75 % de un núcleo contra 41–45 %.
- MediaPipe corre en **un solo hilo** (`-hilos 0` = `-hilos 1`: 16,6 contra 16,7 ms), así que no es
  espera entre hilos: la misma cuenta de un hilo tarda casi el doble. Fijar el proceso a dos
  núcleos (`taskset -c 2,3`) no cambia nada (16,7 ms). Con la CPU a la misma frecuencia, lo que
  queda es lo que comparten CPU e iGPU en el i5-11300H: la caché L3 y la memoria.
- Con 2 hilos la mano baja a 10,8 ms pero la CPU sube (86 % contra 76 %): no sirve para el criterio.
- Lo que Lazul dibuja en modo activo pesa poco frente a eso. App completa con la L encendida sin
  mano (`herramientas/medir-activo.sh`), 35 s cada una:

| Variante | CPU media | Pico (5 s) | Mano | fps | Hyprland |
|---|---|---|---|---|---|
| L apagada (sin aura) | 80–82 % | 81–84 % | 16,4–16,8 ms | 29,8 | 5 % |
| L encendida, aura siguiendo la mano | 86–88 % | 93–95 % | 16,4–16,8 ms | 29,6 | 9 % |

  El aura suma ~4 puntos a Hyprland y ~6 a la app, sin frenar la inferencia. El puntero virtual
  no se probó con el escritorio en uso (movería el puntero de quien está usando el PC); el 07-dic,
  mover el puntero con hyprctl dio 42 %, sin freno.
- Con el perfil «power-saver» (el que estaba puesto) todo empeora mucho más: medidor suelto
  124 % y mano 42 ms a 19 fps, en batería y en corriente.

## Arreglos probados

| Arreglo | Medición | Resultado |
|---|---|---|
| Presupuesto de CPU: saltar cuadros si el proceso pasa de 0,65 núcleos (mínimo 15/s) | app, aura | **81 % media, 84 % pico, 27,2 fps** (sin tope: 86 % / 93 %, 29,7 fps) |
| Presupuesto forzado a 0,5 (para ver que el tope manda) | app, aura | 67 % media, 70 % pico, 18,3 fps |
| Pose cada 10 en vez de 6 | medidor | 71 % contra 75 %: −4 puntos; no se cambió el valor por defecto |
| 2 hilos de MediaPipe | medidor | mano 10,8 ms pero 86 % contra 76 % de CPU: descartado |

El presupuesto es un cubo de fichas sobre la CPU de todo el proceso (`getrusage`): con el
escritorio quieto el motor gasta menos y no salta nada (prueba `TestPresupuestoQuietoNoSalta`);
frenado, salta lo justo para no pasar de 0,65, nunca por debajo de 15 cuadros/s. Con ffmpeg
(~13 %) y la webview (~5 %) aparte, la app completa queda por debajo de un núcleo aunque la
inferencia se frene como el 07-dic (34 ms por cuadro: a 15–17 fps son ~60 %). El registro de la
app dice cuántos cuadros saltó en cada muestra («N saltados por el presupuesto»);
`-presupuesto 0` lo apaga para comparar.

## Sockets

libmediapipe sí abre conexiones: **al cerrar los detectores** manda su telemetría
(play.googleapis.com/log; 3–5 conexiones TCP a 172.217.x.x:443 en cada cierre, vistas leyendo
`/proc/PID/net/tcp`). La prueba anterior miraba solo durante la inferencia, por eso casi siempre
daba 0. Ahora `mp_cargar` cambia `getaddrinfo` en la GOT de la librería por uno que siempre falla
(la librería no importa otra función de red de libc); si no puede, el motor no carga y la app
vuelve a la webview. `Sockets` cuenta solo sockets de red (TCP/UDP) y `red_test.go` y el medidor
miran también durante y después del cierre. Control: sin el parche, `TestMediaPipeNativoSinRed`
falla («al cerrar los detectores el proceso abrió 1 socket(s) de red»); con el parche pasa y no
aparece ninguna conexión en el cierre.

## Cómo repetirlo

    herramientas/medir-activo.sh apagado 45     # la referencia
    herramientas/medir-activo.sh aura 45        # L encendida, aura, sin puntero
    herramientas/medir-activo.sh puntero 45     # además mueve el puntero (nunca toca)
    herramientas/medir-activo.sh aura 45 -presupuesto 0   # sin tope, para comparar

Con la mano de verdad: `./dev app` con `LAZUL_GPU=intel` y leer las líneas `cámara:` (CPU, ms y
saltados) con la L encendida.
