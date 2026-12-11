# Configurar Lazul con IA

Lazul es gratis si lo instalas y lo ajustas tú. No hace falta saber Go: basta
con un agente de programación (Claude Code, Codex, OpenCode, Gemini CLI,
Cursor…) que lea este repo y haga el trabajo por ti. Esta guía te da lo que
tienes que pegarle y lo que te toca hacer a ti, que es poco: calibrar con la
mano y decir qué quieres.

[English](configurar-con-ia.en.md)

> Si prefieres no compilar ni configurar nada, habrá una versión lista para
> usar (instalador, calibración guiada, actualizaciones). Deja tu correo en
> [lazul.app](https://lazul.app) y te avisamos.

## Antes de empezar

- Un PC con **Windows 11** o **Linux con Hyprland** y una webcam. Los
  requisitos están en el [README](../README.md#requisitos).
- **Para compilar hace falta Linux**, también la versión de Windows (se
  compila en Linux y se copia el `.exe`). Si solo tienes Windows, usa WSL o
  espera la versión lista para usar.
- Un agente de programación con permiso para correr comandos en la carpeta
  del repo.

El agente encuentra el mapa del código en [`CLAUDE.md`](../CLAUDE.md) (y
[`AGENTS.md`](../AGENTS.md) apunta ahí). Todo pasa por `./dev`.

## 1. Instalar y abrir

Abre el agente en una carpeta vacía y pégale esto:

```text
Quiero usar Lazul (https://github.com/Rafael088/lazul) en este PC.
1. Clona el repo y lee CLAUDE.md y desktop/README.md antes de tocar nada.
2. Instala lo que falte para compilar en este sistema: Go 1.27, curl,
   ffmpeg y WebKitGTK 4.1 (webkit2gtk-4.1) con cgo. Dime qué vas a instalar
   antes de hacerlo.
3. Corre ./dev check y dime si queda en verde.
4. Abre la app con ./dev app. La primera vez descarga MediaPipe y sus
   modelos; espera a que termine.
5. Si uso Hyprland, añade a mi configuración las reglas de la sección
   «Hyprland» de desktop/README.md (ventana flotante y fija, y el aura sin
   animación). Enséñame el cambio antes de guardarlo.
No subas nada a internet ni cambies nada fuera de esta carpeta y de mi
configuración de Hyprland sin preguntarme.
```

Para **Windows** el agente compila en tu Linux con `./dev app compilar`, que
deja `.dev/app/lazul.exe`. Copia ese archivo al PC con Windows y ábrelo con
doble clic. (Si el agente tiene `ssh` al PC con Windows, `./dev app win` lo
copia y lo abre.)

## 2. Calibrar (esto lo haces tú)

Ningún agente puede hacer esta parte: es tu mano delante de tu cámara.

1. En la píldora de Lazul, abre la cámara (`Ctrl+Mayús+C`) y pulsa
   **Calibrar panel**.
2. Imagina un rectángulo cómodo delante de ti. Pon la palma quieta en su
   esquina superior izquierda y guárdala; luego en la inferior derecha.
3. Junta la punta del índice con la del pulgar, quieta, y guarda el pellizco.
4. Haz **la L** (índice arriba, pulgar al lado) para encender el modo táctil.

La calibración queda en `panel.json` (`~/.local/state/lazul` en Linux,
`%LOCALAPPDATA%\lazul` en Windows). Los gestos están en el
[README](../README.md#cómo-se-usa).

## 3. Que arranque solo

```text
Configura Lazul para que arranque al iniciar sesión, sin ventana a la vista,
con el ejecutable compilado en .dev/app. Usa lazul -arranque on y comprueba
con lazul -arranque estado. Explícame cómo abrir los ajustes y cómo cerrarlo.
```

Por debajo: `lazul -segundo-plano` corre sin ventana (solo se ve el halo de
la mano), `lazul -ajustes` abre los ajustes de la que ya corre y
`lazul -salir` la cierra. El arranque está apagado hasta que lo enciendes.

## 4. Ajustarlo a tu gusto

Pídeselo al agente con tus palabras. Estos son los cambios más comunes y
dónde vive cada uno, para que el agente vaya directo:

| Quieres | Qué pedir | Dónde está |
| --- | --- | --- |
| Que una app nueva desplace más o menos, o cambie de diapositiva con otras teclas (Linux) | «En la app X el desplazamiento se queda corto; añádele un perfil» | `platform/linux/perfiles_tactiles.go` (`clasesTactiles`) |
| Desplazamiento más rápido o más lento | «El desplazamiento va muy rápido» | `VelocidadRueda` en `desktop/tactil.go` |
| Menos temblor del puntero con la mano quieta | «El puntero tiembla» | `AjustesOneEuroPorDefecto` en `gestures/panel.go` (`ZonaQuieta` más alta = más quieto, más retraso) |
| Pellizco más o menos sensible | «Toca sin que junte los dedos» | `gestures/pellizco.go` (vuelve a calibrar el pellizco primero) |
| Otra cámara (Linux) | «Usa la cámara /dev/video2» | flag `-dispositivo` |
| Gastar menos CPU en Linux | «Lazul gasta mucho procesador» | flag `-presupuesto` (núcleos; 0 = sin tope) |
| Quitar el imán sobre los botones | «El puntero se pega a los botones» | flag `-iman=false` |
| Agarrar en un PC y soltar en otro | «Empareja mis dos PCs» | sección «Emparejar los dos PCs» de `desktop/README.md` (el código de 6 cifras lo lees tú en pantalla) |

Pídele siempre que, después del cambio, corra `./dev check` y, si toca gestos,
`./dev replay -toques`: miden con grabaciones reales de manos y dicen si el
cambio empeoró algo. Para probarlo con tu mano: `./dev pista` abre una pista
de 14 blancos y cuenta aciertos y toques falsos.

Un pedido completo se ve así:

```text
En Lazul, cuando estoy en Okular el desplazamiento con la mano se queda
corto. Lee CLAUDE.md, cambia el perfil de Okular para que desplace el doble,
corre ./dev check y ./dev replay -toques, y dime qué cambió. Luego vuelve a
compilar con ./dev app compilar.
```

## 5. Si algo no va

Pega el error al agente junto con esto:

```text
Lee la sección «Si algo no va» de desktop/README.md y el registro en
~/.local/state/lazul/factibilidad.jsonl (en Windows,
%LOCALAPPDATA%\lazul\factibilidad.jsonl). Dime qué pasa antes de cambiar
código.
```

El registro solo guarda qué gesto se reconoció y cuándo: nunca imágenes,
posiciones de la mano, textos ni direcciones web. Puedes compartirlo en un
[issue](https://github.com/Rafael088/lazul/issues) sin miedo.

## Lo que el agente no debe hacer

- Mandar el video o los puntos de la mano fuera del equipo. Es la regla
  número uno de Lazul.
- Publicar o vender ejecutables compilados: la [licencia FSL](../LICENSE.md)
  te deja usarlo y modificarlo para ti, no ofrecerlo como producto que
  compita.
