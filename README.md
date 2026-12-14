# Lazul

**Tu pantalla, táctil en el aire.** Lazul convierte la pantalla de un PC con
Windows 11 o Linux (Hyprland) en una pantalla táctil que se maneja con la mano,
con la webcam que ya tienes y sin hardware extra.

Es para cuando no tienes el ratón a mano: dar clase o presentar de pie, o con
el PC lejos. No pretende reemplazar al ratón.

[English](README.en.md)

> **Estado:** versión 0.2.0 en validación de uso real (hasta el 7 de diciembre
> de 2026). Funciona, pero todavía cambia. No hay ejecutables publicados: se
> compila desde el código.

## Privacidad

El video y los puntos de la mano **nunca salen de tu equipo**. Lazul no tiene
cuenta, ni nube, ni analítica. El registro local guarda qué gesto se reconoció
y cuándo, nunca imágenes, posiciones, textos ni URLs.

## Cómo se usa

1. **Calibra el panel**: imagina un rectángulo cómodo delante de ti y marca
   sus dos esquinas con la palma. Luego junta índice y pulgar para que Lazul
   aprenda tu pellizco.
2. **La L** (índice arriba y pulgar al lado, quieta un momento) enciende o
   apaga el modo táctil.
3. Dentro del panel, **la palma mueve el puntero**. **Pellizcar** es apoyar
   un dedo en la pantalla: tocar, mantener o arrastrar.

| Gesto | Qué hace |
| --- | --- |
| La L | Enciende o apaga el modo táctil |
| Palma dentro del panel | Mueve el puntero |
| Pellizco pulgar-índice | Toca, mantiene o arrastra |
| Pulgar, índice y medio juntos, y alejar la mano | Desplaza (como el clic central) |
| Dos dedos hacia un lado | Diapositiva siguiente o anterior |
| Tres dedos hacia un lado | Otro monitor; con uno solo, otro escritorio (Hyprland) u otra app (Windows) |

Y además:

- **Imán**: los botones chicos atraen el toque, usando la accesibilidad del
  sistema (UI Automation en Windows, AT-SPI en Linux).
- **Solo cuenta la mano delante del torso.** Rascarse la cabeza o bajar el
  brazo no hace nada, y si la cámara deja de verte 3 segundos el modo se
  apaga solo.
- Un indicador pequeño en una esquina y un halo que sigue la mano: no tapa lo
  que estás mostrando.

## Requisitos

| | Mínimo | Recomendado |
| --- | --- | --- |
| Sistema | Windows 11, o Linux con Hyprland (Wayland) | Igual |
| Procesador | 4 núcleos / 8 hilos (Intel Core i5 11.ª gen, Ryzen 5 7520U) | 6 núcleos o más, de 2022 en adelante |
| RAM | 8 GB | 16 GB |
| Gráfica en Windows | Integrada (Radeon 610M, Iris Xe o superior) | Integrada reciente |
| Gráfica en Linux | NVIDIA dedicada (GTX 1650 o superior) | Igual |
| Cámara | Webcam integrada 720p con luz normal | USB 1080p a 30 fps con buena luz |

GNOME y KDE son experimentales. Windows 10 no está soportado.

## Compilar y abrir

Se compila en Linux, también para Windows. Hace falta Go 1.27, `curl` y, para
la versión de Linux, cgo con WebKitGTK 4.1 (`webkit2gtk-4.1`) y `ffmpeg` para
la cámara.

```sh
git clone https://github.com/Rafael088/lazul.git
cd lazul
./dev app            # compila y abre la app en este Linux
./dev app compilar   # deja .dev/app/lazul y .dev/app/lazul.exe
```

Al compilar por primera vez se descargan MediaPipe y sus modelos de manos y de pose, que
quedan dentro del programa. En Windows basta con copiar `lazul.exe` y abrirlo
con doble clic.

La guía completa de la app (calibración, cada gesto, Hyprland, imán,
problemas comunes) está en [`desktop/README.md`](desktop/README.md).

## Gratis o listo para usar

El código es público y lo puedes usar, modificar y ampliar a tu gusto,
también con IA: todo el táctil está aquí, sin recortes. Lo que se configura a
mano (gestos, perfiles por app, varios equipos) lo configuras tú.

Para quien no quiere compilar ni configurar habrá una versión **lista para
usar**: instalador firmado, calibración guiada, gestos y perfiles listos,
agarrar y soltar entre equipos y actualizaciones automáticas. Sale en
febrero de 2027: deja tu correo en [lazul.app](https://lazul.app) para que te
avisemos.

¿Quieres configurarlo tú con un agente de IA? Sigue
[`docs/configurar-con-ia.md`](docs/configurar-con-ia.md): qué pegarle al
agente para instalarlo, calibrarlo y ajustarlo a tu gusto.

## Para quien programa

Todo pasa por `./dev`:

| Comando | Qué hace |
| --- | --- |
| `./dev check` | formato, vet, compilación, pruebas, proto al día y tipos TS |
| `./dev test [paquetes]` | pruebas de Go |
| `./dev replay` | mide los clasificadores con grabaciones reales |
| `./dev grabar` | página local para grabar gestos con la cámara |
| `./dev pista` | pista de precisión: blancos y toques falsos |

Núcleo en Go, app de escritorio en Wails con MediaPipe en la webview y una
pantalla táctil virtual (uinput en Linux, `InjectTouchInput` en Windows). El
mapa del código está en [`CLAUDE.md`](CLAUDE.md).

Los errores y las ideas van en los
[issues](https://github.com/Rafael088/lazul/issues).

## Licencia

[FSL-1.1-ALv2](LICENSE.md): puedes usarlo y modificarlo para lo que quieras,
menos para venderlo u ofrecerlo como un producto que compita con Lazul. Cada
versión pasa a Apache 2.0 a los dos años.
