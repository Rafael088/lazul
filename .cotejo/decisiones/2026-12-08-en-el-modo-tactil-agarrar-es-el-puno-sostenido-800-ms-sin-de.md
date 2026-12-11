---
id: dec-604y
fecha: 2026-12-08
temas: [gestos, modo-tactil, transferencia]
estado: aceptada
autor: opus
aceptada_el: 2026-12-10
---
# En el modo táctil, agarrar es el puño sostenido 800 ms sin dedo apoyado

cotejo-lxghe7 lleva agarrar y soltar la captura entre PCs al modo táctil. En transferencia (dec-rwrs) el puño agarra a los 150 ms tras la L; en el táctil no hay ventana de 5 s y el pellizco toca, y al pellizcar con el índice doblado MediaPipe lee puño (hasta 2,6 s en las tomas de la pinza arrastrada). Decisión: (1) con el modo táctil encendido, el puño sostenido 800 ms dentro del panel agarra la captura de esta pantalla, y los cuadros con un dedo del táctil apoyado no cuentan; (2) soltar no cambia: abrir la mano moviéndola a un lado (dec-rwrs), viendo también la mano fuera del panel; mientras se sostiene, el panel no toca, no hay scroll ni barrido ni L, ni cambio de pantalla; (3) un puño no apoya un dedo nuevo (refina dec-yp1a: el dedo ya apoyado sigue); (4) el gesto 4 sigue solo en transferencia. Medido con ./dev replay -agarre en 327 tomas reales: 0 agarres falsos (123 negativas de fixtures/gestos y 145 táctiles), AGARRAR 27/34, SOLTAR 21/25; PRECISIÓN, TEMBLOR y RETRASO idénticos. Descartados: puño 150 ms (12 falsos), puño sostenido sin mirar el dedo (1-5 falsos incluso a 900 ms), palma abierta antes (10-12/34), puño quieto. Informe: docs/informes/2026-12-08-agarrar-en-tactil.md.
