# La L de cerca (11-dic-2026)

**Pregunta:** ¿por qué la L le cuesta al dueño y por qué hay que alejarse del
PC para que entre?

**Respuesta:** por dos cosas que se sumaban, ninguna del torso.

1. **El panel estaba calibrado lejos.** El panel guarda el tamaño de la palma
   en el plano calibrado y rechaza la mano si se aleja más de un 35 %. Con la
   calibración vieja, en la posición normal la palma medía 1,7× la esperada:
   todos los cuadros eran `cerca` (0 de unos 600 pasaban). Reclinado
   (1,0–1,2×) sí entraba. Recalibrar en la posición de uso lo resuelve:
   después, 89 % de los cuadros con mano caen `dentro`.
2. **La forma de la L se leía como «señalar».** Con la cámara del portátil
   cerca y mirando desde abajo, la perspectiva cierra el ángulo
   pulgar-índice: en la L natural la mediana es 44° (la regla pedía más de
   60°); en señalar, 31°. Fallaba el ángulo en 1069 de 1103 cuadros de L.

Los hombros se vieron siempre (visibilidad ≈ 1,0): el filtro de torso no era
el problema.

## Qué se descartó

- **Anclar el panel a los hombros** (palma / ancho de hombros, para no
  depender de la distancia): la proporción no se mantiene. Fue 0,24
  reclinado, 0,32 en posición normal y 0,46 cerca, porque lo que cambia es
  cuánto se estira el brazo hacia la cámara, no dónde está el cuerpo.
- **Ángulo en 3D con la Z de MediaPipe:** no separa mejor que en 2D (con la Z
  a 1×, 1,5× o 2× la L y señalar se solapan igual).
- **Bajar solo el ángulo:** cuadro a cuadro, L y señalar se solapan; con 2 %
  de señalar falso solo se reconoce un 27–33 % de los cuadros de L.

## Cambio

`gestures/pose.go`: ángulo mínimo 60° → 45°, pulgar lejos del nudillo
0,65 → 0,75 palmas, puntas separadas 0,90 → 1,15 palmas. Lo que separa la L
de señalar es la combinación (pulgar L 0,93 / señalar 0,70; puntas 1,32 /
1,09), y el sostén de 400 ms se come los cuadros sueltos.

## Medición

- Traza del dueño (simulación con sostén y bloqueo): 1–2 de 10 L con los
  umbrales de antes; con los nuevos, todas, y 1 disparo en 5 «señalar».
- `./dev replay` (y `-tactil`, `-toques`, `-agarre`, `-pantalla`): idénticos
  antes y después. ACTIVAR 25/25, 0 falsos en 21 grabaciones de señalar, 28
  de pinza y 5,2 min de movimiento normal.
- En vivo con la mano (11-dic, posición normal, panel recalibrado): 6 de 6 L
  a la primera (1,0–1,5 s cada una), 0 encendidos o apagados fantasma en un
  rato de uso con pinzas y toques.

## Pendiente

- Inclinar la tapa del portátil mete el pecho y las manos en el encuadre
  (hombros de y = +0,38 a +0,22): sin eso, en la posición normal la cámara
  perdía la mano en casi todo el recorrido por las esquinas.
- ARREGLADO: esconder los ajustes con `Esc` a mitad de la calibración la dejaba «en curso»
  y el panel no funcionaba hasta terminarla; ahora cerrar los ajustes la cancela y sigue la anterior (`Panel.CancelarCalibracion`).
