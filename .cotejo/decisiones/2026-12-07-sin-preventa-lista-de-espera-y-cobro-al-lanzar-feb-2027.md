---
id: dec-h80x
fecha: 2026-12-07
temas: [negocio, preventa, precios]
estado: aceptada
autor: agente (acordado con el dueño, 07-dic)
aceptada_el: 2026-12-08
---
# Sin preventa: lista de espera y cobro al lanzar (feb-2027)

Cambia la parte de cobro y orden de dec-gsbj; el reparto gratis/premium, los requisitos y los precios de lanzamiento siguen igual.

**Qué pasó.** Polar negó el acceso a pagos el 05-dic y la revisión humana negó la apelación el 07-dic: como merchant of record responde por la entrega y no acepta preventas de algo que todavía no existe. Paddle y Lemon Squeezy funcionan con la misma lógica, así que cambiar de pasarela no lo arregla.

**Decisión.** No se cobra hasta que exista la edición empaquetada (febrero de 2027). lazul.app queda en modo lista de espera por defecto (lazul-web 2a3da74 y d3cfb60): el formulario guarda el correo y el idioma en el segmento «Lista de espera» de Resend, y /checkout ya no abre Polar. LAZUL_MODO=preventa lo revierte. Queda sin efecto la preventa de 9 USD con 200 cupos del 8 al 10-dic y su meta de validación (30 preventas en 4 semanas); la señal pasa a ser cuántos correos entran a la lista.

**Lo que queda abierto.** Vender acceso anticipado que se entregue al pagar (la build nativa de hoy con clave y actualizaciones) sí cabe en Polar, pero choca con «sin ejecutables» de esta misma línea y exige una build que se pueda cobrar. Se reconsidera solo cuando la build nativa de Linux pase la prueba con la mano (cotejo-reb7vz).

**Descartado.** Seguir mostrando la preventa con un checkout que no cobra (el comprador llega a un pago bloqueado); probar otro merchant of record para lo mismo.
