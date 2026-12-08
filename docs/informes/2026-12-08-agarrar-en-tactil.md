# Agarrar y soltar dentro del modo táctil (cotejo-lxghe7, 08-dic-2026)

**Pregunta:** ¿qué gesto agarra la captura en el modo táctil sin chocar con el
pellizco (el dedo apoyado), la palanca, los tres dedos ni la L?

**Respuesta (propuesta dec-604y): el puño sostenido 800 ms dentro del panel, sin ningún dedo
apoyado.** Soltar no cambia: abrir la mano moviéndola a un lado (dec-rwrs).
Con las 327 tomas reales (182 de `fixtures/gestos`, 145 de
`fixtures/pellizco`) da **0 agarres falsos**, AGARRAR 27/34 y SOLTAR 21/25, y
la PRECISIÓN, el TEMBLOR y el RETRASO de los toques quedan idénticos. Se
mide con `./dev replay -agarre` (`-barrer` prueba otros sostenes).

## Cómo se midió

Cada toma pasa por lo mismo que en la app con el modo encendido
(`gestures.ReproducirAgarre`): el filtro del panel, el embrague (que dice si
hay un dedo apoyado) y `gestures.ClasificarAgarre`. Las tomas de
`fixtures/pellizco` traen su panel calibrado; las de `fixtures/gestos` no, y se
les supone uno de casi toda la imagen (5 % de margen) a la profundidad mediana
de la propia toma, así el embrague apoya el dedo en sus pinzas como en la
app. Son positivas las tomas de AGARRAR (34) y de SOLTAR (25, empiezan
agarrando); todas las demás son negativas y cualquier agarre en ellas es
falso: L (25), pinza arrastrada del gesto 4 (47), pinza quieta (28), señalar
(21), movimiento normal (2+1) y las 145 táctiles (arrastres en cuatro
direcciones, entrar y salir del panel, dos manos). Sin datos sintéticos.

## Lo que dicen los datos

La secuencia de poses de cada toma (F puño, p pinza, A abierta) enseña el
problema:

- Al **pellizcar con el índice doblado**, MediaPipe lee puño: en las tomas de
  la pinza arrastrada aparece `pppFFFFFFFF…` con hasta **2,6 s** de «puño»
  seguido (`mandar-app-buena-005`). Ningún sostén por sí solo separa eso de
  un puño de verdad.
- Al **cerrar el puño**, la mano pasa casi siempre por la pinza (`ppFFFF`,
  `pFFFF`): el pulgar cruza la punta del índice.
- Casi nunca se ve la **palma abierta antes** del puño: la mano entra ya
  cerrándose.

## Alternativas

Las cifras de las tres primeras filas son de la exploración (con las tomas
de `fixtures/gestos` sin filtro de panel); las de la elegida, de
`./dev replay -agarre`.

| Gesto | AGARRAR | Falsos en gestos | Falsos en táctiles | Por qué no |
| --- | --- | --- | --- | --- |
| Puño 150 ms, como en transferencia | 34/34 | 12 | 1 | la pinza con el índice doblado agarra |
| Puño sostenido 500 / 700 / 900 ms | 33 / 33 / 31 | 5 / 3 / 1 | 0 | la pinza arrastrada sigue agarrando, incluso a 900 ms |
| Palma abierta y después puño (≤ 0,6–1,5 s) | 10–12/34 | 0–1 | 0 | en las tomas reales casi nunca se ve la palma antes |
| Puño quieto (≤ 0,2–0,5 palmas de recorrido) | 11–28/34 | 1–8 | 0 | pierde agarres y no quita los falsos |
| **Puño sostenido 800 ms sin dedo apoyado** | **27/34** | **0** | **0** | elegido |

Lo que hace que funcione es **no contar el puño mientras el táctil tiene un
dedo apoyado**: un «puño» con el dedo apoyado es una pinza que se cerró. Eso
es justo lo que pide la tarea (que no choque con el dedo apoyado) y quita
todos los falsos de la pinza arrastrada.

Sostén del puño con esa regla (`./dev replay -agarre -barrer`, fixtures/gestos):

| Sostén | AGARRAR | SOLTAR | Falsos | Dedo apoyado antes |
| --- | --- | --- | --- | --- |
| 300–400 ms | 29 / 28 | 20/25 | 2 | 3 |
| 500–800 ms | 27/34 | 21/25 | 0 | 3 |
| 900 ms | 26/34 | 21/25 | 0 | 2 |
| 1000 ms | 24/34 | 21/25 | 0 | 2 |

Se elige **800 ms** y no 500: mismos aciertos, y en la exploración sin filtro
de panel el movimiento normal (`normal-buena-002`) ya agarraba a 600 ms. En
`fixtures/pellizco` no hay ningún falso con ningún sostén.

## Un puño no apoya un dedo nuevo (embrague.go)

Como cerrar el puño pasa por la pinza, el embrague apoyaba un dedo y la regla
de arriba bloqueaba el agarre. Ahora un pellizco que espera apoyar no se arma
mientras la mano es un puño (`PosePuno`); un dedo ya apoyado no cambia (el
arrastre sigue aunque el índice se doble).

| | AGARRAR | Dedo apoyado antes de agarrar |
| --- | --- | --- |
| sin la regla | 22/34 | 5 |
| con la regla | 27/34 | 3 |

Las métricas de los toques (`./dev replay -toques`, 145 tomas) no cambian:

| | antes | después |
| --- | --- | --- |
| PRECISIÓN | 57/82 (70 %) · falsos 1 en 63 · de más 5 · bordes 23/23 · salto p50 0,0097 p90 0,0481 | idéntico |
| TEMBLOR | p50 0,00012 · p90 0,00148 (n=238) | idéntico |
| RETRASO | p50 0,0859 · p90 0,1221 (n=723) | idéntico |

## Los 7 agarres que no salen

- 3 por el panel supuesto (`agarrar-buena-002`, `-003`, `-006`): la mano entra
  o sale del rectángulo de casi toda la imagen. Con el panel de verdad no se
  sabe; sin filtro de panel salen.
- 3 porque el pellizco apoyó el dedo al cerrar (`agarrar-buena-008`, `-009`,
  `agarrar-mala-010`: `ppopFFFF`). Es la regla funcionando: ese dedo ya tocó y
  el puño no cuenta. Hay que soltar el pellizco y volver a cerrar la mano.
- 1 agarra dos veces (`agarrar-buena-001`: cierra, abre y vuelve a cerrar en la
  misma toma).

El coste que queda: en 3 de 27 agarres hubo un toque antes (el dedo apoyó al
cerrar la mano). Es un tap donde estaba el puntero.

## La palanca, los tres dedos y la L

- El puño exige el índice recogido (`ext < 0`); el agarre de la palanca, el
  índice por delante del nudillo (`> 0,05`): en un mismo cuadro no pueden ser
  las dos cosas. No hay tomas reales de la palanca para medirlo.
- La L: 0 falsos en las 25 tomas de ACTIVAR.
- Los tres dedos: no hay tomas reales del gesto (solo 30 cuadros sueltos con
  la pose). Mientras hay algo agarrado, la app no cambia de pantalla.

## Qué hace la app

`desktop.Agarre` (en `./dev app`, modo táctil): con el modo encendido, el
puño agarra la captura de esta pantalla (`Nucleo.Disparar`, el mismo
Enrutador que en transferencia). Mientras se sostiene, el panel no toca,
`Tactil` no recibe la mano (ni scroll, ni barrido, ni la L) y los tres dedos
no cambian de pantalla; el soltar ve también la mano fuera del panel. Apagar
el modo o la cámara, abrir la mano sin moverla o pasar 15 s cancela. El
registro anota `AGARRAR`/`SOLTAR` como líneas de gesto (no de activación: las
del modo táctil son las de la L) y el Núcleo anota la acción con su tiempo.
El gesto 4 (pinza arrastrada) no entra: en el modo táctil la pinza es el dedo.

## De punta a punta sin cámara

`./dev sim` corre el caso nuevo `captura-tactil` (las tomas de AGARRAR y
SOLTAR con el agarre táctil y el embrague) entre dos procesos por TLS: 25
intentos, **16 reconocidos (agarre y soltar) y 16 ejecutados**, gesto → Respuesta
ok p50 1,2 ms.

Entre los dos PC (`./dev e2e win|linux -casos captura-tactil`, `abrir=false`):

| Sentido | Ejecutados | soltar → Respuesta ok | leer la pantalla (al agarrar) | LocalSend | Orden Entregar |
| --- | --- | --- | --- | --- | --- |
| agarrar en Linux, soltar en Windows | 16/16 | p50 183 ms · p95 225 ms · máx 235 ms | p50 323 ms | p50 177 ms | p50 5,4 ms |
| agarrar en Windows, soltar en Linux | 16/16 | p50 11,9 ms · p95 25,4 ms · máx 28,8 ms | p50 38 ms | p50 8,4 ms | p50 3,0 ms |

Los 9 intentos que faltan son los de reconocimiento de arriba (agarre o
soltar no reconocido), no fallas de red. Un primer `./dev e2e win` falló con
EOF de LocalSend en todos los intentos, también en el caso `captura` de
siempre; repetido sin cambios, pasó (17 órdenes ok, 0 fallas).

El tiempo cuenta desde que se reconoce el soltar (la captura se sube al
soltar; con `-adelantar` se sube al agarrar). El sostén del puño (800 ms) y el
movimiento de soltar van antes y no están dentro.

## Lo que falta

- La prueba con la mano (el dueño): `./dev app` con otro PC emparejado, puño
  quieto ~1 s sin pellizcar, abrir la mano hacia el otro lado.
- Grabar tomas de la palanca y de los tres dedos para medir el agarre contra
  ellas con datos reales.
