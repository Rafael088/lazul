# Segundo plano y arranque al iniciar sesión (cotejo-a7jcjk, 08-dic-2026)

**Pregunta:** ¿puede Lazul correr sin ventana a la vista y abrir solo al
iniciar sesión, en Linux y en Windows, sin que el táctil, la L ni agarrar y
soltar pierdan cuadros ni gasten más?

**Respuesta: sí, en los dos.** `lazul -segundo-plano` no muestra ventana; lo
único que aparece encima de todo es el aura, cuando la L enciende el modo
táctil. Con la ventana escondida los cuadros por segundo y la CPU quedan
iguales a ±5 % que con el indicador a la vista en Windows, y en Linux iguales
o mejores (la píldora visible gasta). El arranque se enciende y apaga desde
los ajustes o con `lazul -arranque on|off`. La prueba con la mano la hace el
dueño (al final).

## Qué cambió

| Pieza | Qué hace |
| --- | --- |
| `-segundo-plano` | la ventana Wails nace escondida y no se muestra al cargar. Linux: la cámara (motor nativo, dec-st4s) la enciende Go al arrancar, sin esperar a la página. Windows: la ventana se esconde (`SW_HIDE`) y a WebView2 se le quita el frenado de páginas escondidas |
| `desktop/control.go` | socket AF_UNIX `control.sock` en la carpeta de estado (también en Windows 10+). Una sola app por carpeta de estado: abrir Lazul otra vez le pide a la que corre que muestre los ajustes y termina. Órdenes fijas: `ajustes`, `esconder`, `salir` (`lazul -ajustes`, `-esconder`, `-salir`) |
| Ajustes | la vista de cámara de siempre (calibrar, equipos, imán) más la casilla **Abrir Lazul al iniciar sesión**. En segundo plano, **Esconder** (o `Esc`) vuelve a esconder la ventana. Un emparejamiento que pide permiso abre los ajustes solo |
| `desktop/arranque.go` + `desktop/app/arranque_*.go` | Linux: `~/.config/systemd/user/lazul.service` (`ExecStart=<este ejecutable> -segundo-plano`, `PartOf`/`WantedBy=graphical-session.target`, `Restart=on-failure`), `systemctl --user enable`; apagar = `disable` + borrar el archivo. Windows: valor `Lazul` en `HKCU\Software\Microsoft\Windows\CurrentVersion\Run` (`"<exe>" -segundo-plano`); el Administrador de tareas también lo apaga y Lazul lo lee (`StartupApproved`) |
| SIGTERM / Ctrl+C | cierran como **Salir** (`systemctl --user stop` devuelve el borde de Hyprland y suelta el táctil) |
| Hyprland: tamaño de los ajustes | la regla de `~/.config/hypr/lazul.lua` (`size = { 236, 64 }`) no dejaba crecer la ventana: la vista de cámara se quedaba en 236 × 64 también **sin** segundo plano (medido con `hyprctl clients`). La app ahora pide el tamaño a Hyprland (`hl.dsp.window.resize`, `center` y, al cerrar, `move` de vuelta), solo sobre la ventana de su pid. No se tocó la regla |
| Windows: EcoQoS | en segundo plano la app quita el «modo de eficiencia» de Windows 11 a su proceso y a los de WebView2 (`SetProcessInformation`, cada 5 s) y apaga `UseEcoQoSForBackgroundProcess` de Chromium |
| `LAZUL_CLIP` en Windows | la página reproduce el clip (WebM) en `<video>` en vez de `getUserMedia`, para medir sin cámara ni mano; `herramientas/medir-activo-win.sh` |

`-segundo-plano` no es el valor por defecto: `./dev app` y el doble clic en
`lazul.exe` siguen abriendo la píldora. El arranque siempre lo lleva.

## Cómo se midió

Sin mano, sin cámara y sin mover el puntero: la app completa sobre el clip
`mano-siempre` en bucle, con la L ya encendida y el aura siguiendo a la mano
(`LAZUL_PRUEBA_ACTIVO=aura`, nunca toca), calibración copiada a una carpeta
temporal. Linux con `herramientas/medir-activo.sh aura N [-segundo-plano]`
(motor nativo, `LAZUL_GPU=intel`, perfil «performance»); Windows con
`herramientas/medir-activo-win.sh aura N [-segundo-plano]` (WebView2 con GPU;
el clip pasado a WebM VP8). Muestras de 5 s de la propia app; se descartan las
dos primeras. Vista y escondida se alternan para que las dos sufran el mismo
escritorio. La app anota en cada muestra si su ventana estaba a la vista
(Windows) y `hyprctl clients` lo confirma en Linux (ninguna ventana de clase
`lazul`; el aura sí, como superficie layer-shell `lazul-aura`).

### Linux (i5-11300H, en batería, sin NVIDIA)

El dueño tenía un video de YouTube en Zen todo el rato: cuando el escritorio
redibuja, la inferencia se frena (informe 2026-12-08-cpu-escritorio-redibuja)
y una medición de 35 s cambia más por eso que por la ventana. Las rachas
«quietas» (Hyprland ≤ 11 %, mano ≤ 19 ms):

| Par | A la vista: CPU / fps | Escondida: CPU / fps |
|---|---|---|
| 1 | 82 % / 26,3 | 80 % / 26,6 |
| 2 | 77 % / 23,5 | 73 % / 25,6 |
| 3 | 82 % / 26,6 | 76 % / 30,0 |
| 4 | 82 % / 25,1 | 77 % / 29,7 |
| **Media** | **80,8 % / 25,4** | **76,5 % / 28,0** |

Escondida gasta un 5 % menos de CPU y da un 10 % más de cuadros: la píldora
de WebKitGTK a la vista cuesta unos 4–5 puntos y, con el presupuesto de 0,65
núcleos de x0vidr, eso se traduce en cuadros saltados. Nada empeora; la
diferencia es a favor. Las rachas con el escritorio cargado (mano 25–52 ms)
dieron, por pares, 93/92 %, 105/93 %, 94/83 % y 88/94 % de CPU con 11–23 fps en
los dos lados: dominadas por el escritorio, no por la ventana. Larga, 5 min
escondida: 78 % de media (pico 84 %), 27,4 fps, mano 17,0 ms, sin deriva.

El motor nativo no depende de la ventana: la página escondida de WebKitGTK
sigue corriendo (su registro llega) pero ya no se necesita, porque Go
enciende la cámara.

### Windows (WebView2, GPU; mismo clip en WebM)

| Variante | CPU media | fps |
|---|---|---|
| Indicador a la vista (×6) | 68, 68, 68, 65, 68, 71 % | 28,5–28,8 |
| Escondida, **versión final** (`SW_HIDE` + sin frenado + sin EcoQoS) (×2) | 73, 66 % | 28,5, 28,6 |
| Fuera de pantalla (ventana visible a −4000 px, la «salida fea») (×2) | 69, 68 % | 28,5, 28,6 |
| Escondida sin quitar EcoQoS, con los argumentos de Chromium (×4) | 78, 71, 82, 87 % | 27,7–28,4 |
| Escondida sin quitar EcoQoS ni el frenado (×3) | 84, 80, 81 % | 27,6–27,9 |
| Escondida con el frenado de WebView2 intacto, 7 min | **132 %** (pico 168 %) | 27,8 |

- **Los cuadros siguen llegando con la ventana escondida**, aun sin quitar
  nada: 27,6–28,4 fps en todas las variantes y durante 7 minutos seguidos (el
  frenado intensivo de Chromium a los 5 min tampoco los para). Probablemente
  porque Wails hace `Hide()`/`Show()` del control de WebView2 al cargar y
  esconder la ventana de Windows no le cambia `IsVisible`: la página sigue
  «visible» para Chromium (no se comprobó por dentro).
- **Lo que sí cambia es la CPU:** escondida, Windows 11 pone el proceso en
  «modo de eficiencia» (EcoQoS): la mano pasa de 17,6 a ~20 ms y la CPU sube
  de ~68 % a 80–87 %, y en 7 minutos a 132 %. Los argumentos de Chromium contra
  el frenado (`--disable-background-timer-throttling`,
  `--disable-renderer-backgrounding`, `--disable-backgrounding-occluded-windows`,
  `CalculateNativeWinOcclusion`, `IntensiveWakeUpThrottling`) no lo arreglan
  solos. Quitar EcoQoS con `SetProcessInformation` al proceso y a sus hijos de
  WebView2 lo devuelve a lo de la vista (73 y 66 % contra 68 y 71 %).
- **Ventana fuera de pantalla** (la salida que pedía la tarea si escondida no
  daba cuadros) también va igual (69, 68 %), y sin necesitar lo de EcoQoS.
  Queda como reserva: `LAZUL_SEGUNDO_PLANO_WIN=fuera`. Wails no deja bajarla
  de su tamaño mínimo (236 × 64 lógicos, 354 × 96 px a 150 %), así que «1 px»
  no existe: se aparta 4000 px de la pantalla virtual.
- Largas, 7 min cada una: **escondida (versión final) 68 % de media, 28,7 fps;
  fuera de pantalla 67 %, 28,6 fps**; contra 132 % escondida sin quitar
  EcoQoS. Sin deriva en los dos.

**Elegido en Windows:** esconder de verdad (`SW_HIDE`) y quitar EcoQoS y el
frenado de Chromium. Es lo que pedía la tarea en primer lugar (los cuadros
llegan con la ventana escondida) y no deja ninguna ventana «visible» en
coordenadas raras. La ventana fuera de pantalla queda de reserva con
`LAZUL_SEGUNDO_PLANO_WIN=fuera`.

## Que el táctil, la L y agarrar y soltar funcionan igual

El camino de un cuadro es el mismo con la ventana a la vista o escondida: en
Linux el motor nativo llama a `App.cuadroNativo` → `App.cuadro` desde su propia
goroutine; en Windows la página llama a `App.Cuadro` → `App.cuadro`. Dentro de
`cuadro` (filtro de torso, tres dedos, panel, `Tactil` con la L, `Agarre`,
aura) lo único que mira la ventana es `vistaCamara`, que en segundo plano está
en `false`, igual que con la píldora. Por eso basta con que los cuadros, la
mano y la zona lleguen igual, y llegan: mismos fps (arriba), «mano en» 100 %
de los cuadros en los dos lados y «mano en panel» igual (Linux 67–77 %,
Windows 10–12 %; la calibración de Windows no encaja con el clip de Linux, por
eso es baja en los dos lados). El clip no tiene L ni puño: que la L y el
agarre disparen con la mano real lo prueba el dueño (abajo); sus reglas no
cambiaron y `./dev replay -agarre` y `./dev sim` (caso `captura-tactil`) siguen
en `./dev check`.

## Arranque

**Linux** — `herramientas/probar-arranque-linux.sh` (sin cerrar la sesión del
dueño): `lazul -arranque on` escribe y habilita la unidad
(`systemd-analyze --user verify` sin quejas; `graphical-session.target` la
arrastra), un drop-in de prueba cambia la cámara por el clip y la carpeta de
estado por una temporal, `systemctl --user start lazul.service` la arranca
como lo haría la sesión: `active`, 0 ventanas de `lazul`, el aura presente,
24–25 cuadros/s; `lazul -ajustes` abre los ajustes (920 × 660 centrada,
flotante y fijada), `lazul -esconder` los esconde (0 ventanas),
`systemctl --user stop` la cierra limpio (`señal de cierre: salir` → `fin`), y
`lazul -arranque off` + borrar el drop-in lo dejan todo como estaba. **Falta:**
cerrar y abrir la sesión de verdad (no se cerró la del dueño). Con uwsm,
`graphical-session.target` se alcanza al entrar a Hyprland, que es lo que
arrastra la unidad; al salir, `PartOf` la para.

**Windows** — `herramientas/probar-arranque-win.sh` (por `ssh win`, sin cerrar
la sesión de nadie): `lazul.exe -arranque on` deja
`Run\Lazul = "C:\Users\…\Lazul\arranque\lazul.exe" -segundo-plano`; esa misma
línea, lanzada en el escritorio de la sesión abierta (como al entrar; con el
clip y una carpeta de estado aparte), arranca escondida («ventana escondida»,
7 procesos sin EcoQoS) a 27,6–28,6 cuadros/s y 64–73 % de CPU;
`lazul.exe -ajustes` desde otra sesión abre los ajustes por el socket («vista
de cámara true», «ventana a la vista») y `-esconder` la vuelve a esconder;
`-arranque off` borra el valor (comprobado: ya no está). **Falta:** que
Windows lance el valor al iniciar sesión de verdad; no se cerró ninguna
sesión. Es el mecanismo de arranque estándar de Windows (el mismo que usan
OneDrive, Steam o Spotify en ese PC).

## Descartado

- **Escondida sin tocar EcoQoS** (solo los argumentos de Chromium): cuadros
  bien pero +15–25 % de CPU, y 132 % a los 7 min.
- **Ventana fuera de pantalla como opción por defecto**: va igual, pero es un
  truco (una ventana «visible» en coordenadas negativas que un cambio de
  monitores podría traer a la vista); queda de reserva.
- **Minimizar** (no se midió): no aporta nada sobre esconderla y deja la
  ventana en la barra de tareas.
- **`SingleInstanceLock` de Wails** para la segunda invocación: actúa dentro
  de `wails.Run`, después de que la app ya abrió el puerto 53317 y la cámara;
  una segunda instancia chocaría antes. El socket propio decide antes de abrir
  nada.
- **Autostart XDG en Linux**: Hyprland solo lo atiende a través de uwsm, que
  ya usa systemd; una unidad de usuario se apaga y se mira con `systemctl` y
  se para sola al cerrar la sesión.
- **Tarea programada al iniciar sesión en Windows**: más piezas (y según la
  configuración, permisos de administrador) para lo mismo; el valor de Run no
  pide nada, y el Administrador de tareas lo enseña y lo apaga.
- **Bandeja del sistema** para abrir los ajustes: Wails v2 no la tiene en
  Linux; `lazul -ajustes` (o abrir Lazul otra vez) sirve igual desde un atajo
  o el lanzador.

## Cambio propuesto a la regla de Hyprland (no aplicado)

`~/.config/hypr/lazul.lua` fija `size = { 236, 64 }` al mapear. Ya no estorba
(la app pide el tamaño), pero con el segundo plano la regla solo se usa
cuando se abren los ajustes, y entonces lo natural es que la ventana aparezca
en el centro. Propuesta: quitar `size` y `move` y dejar `float` y `pin`; la
app ya se pone en 236 × 64 sola en el modo de siempre y Hyprland la deja en el
centro, donde se abren los ajustes. Con la regla tal cual todo funciona.

## Cómo repetirlo

    ./dev app compilar
    herramientas/medir-activo.sh aura 45                    # Linux, a la vista
    herramientas/medir-activo.sh aura 45 -segundo-plano     # Linux, escondida
    herramientas/medir-activo-win.sh aura 40                # Windows, a la vista
    herramientas/medir-activo-win.sh aura 40 -segundo-plano # Windows, escondida
    LAZUL_ECOQOS=1 herramientas/medir-activo-win.sh aura 40 -segundo-plano   # sin quitar EcoQoS
    LAZUL_SEGUNDO_PLANO_WIN=fuera herramientas/medir-activo-win.sh aura 40 -segundo-plano
    herramientas/probar-arranque-linux.sh
    herramientas/probar-arranque-win.sh

El clip de Windows es `mano-siempre.mkv` pasado a WebM (cabecera de
`medir-activo-win.sh`); los clips no se versionan.

## La prueba con la mano (dueño)

Linux, en la carpeta del repo, con la cámara:

    ./dev app compilar
    .dev/app/lazul -segundo-plano        # no se ve nada; haz la L: aparece el aura
    .dev/app/lazul -ajustes              # calibrar / ver la cámara; Esconder la quita
    .dev/app/lazul -arranque on          # (opcional) abrir al iniciar sesión; -arranque off lo quita
    .dev/app/lazul -salir

Windows: `./dev app win -segundo-plano`, y en el PC Windows
`%USERPROFILE%\Lazul\lazul.exe -ajustes` (o doble clic: abre los ajustes de
la que corre).
