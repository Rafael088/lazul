---
id: dec-gsbj
fecha: 2026-11-27
temas: [negocio, licencia, precios, preventa, requisitos]
estado: aceptada
autor: agente (acordado con el dueño, 27-nov)
reemplaza: dec-0j4m
aceptada_el: 2026-11-27
---
# Gratis si lo configuras tú con IA, de pago listo para usar: preventa, precios y requisitos

Acordado con el dueño el 27-nov-2026. Reemplaza el reparto de dec-0j4m: ya no se separa «táctil gratis / multidispositivo de pago», sino «hazlo tú con IA / listo para usar».

**La idea.** Quien sabe configurar con IA tiene vía libre con el código del repo público (FSL): puede usarlo, modificarlo y agregarle lo que quiera, menos venderlo ni ofrecerlo como servicio que compita (cada versión pasa a licencia libre a los 2 años). A la gente que no desarrolla con IA se le vende la app ya calibrada, configurada e instalable. Se cobra la comodidad, no se recorta el gratis: un gratis que no funciona se lee como «Lazul no sirve».

**Funciones por plan.**

| Función | Gratis (GitHub) | Premium (app) |
| --- | --- | --- |
| Táctil, la L, asistencia de puntería, segundo plano, privacidad | Sí | Sí |
| Tres dedos para cambiar de pantalla | Sí | Sí |
| Panel calibrado | Por comando o archivo | Calibración guiada |
| Gestos y segunda mano | Se configuran a mano | Listos + editor visual |
| Perfiles por app | Se configuran a mano | Ajustes listos |
| Agarrar y soltar entre PCs | Lo configuran ellos | Listo para usar |
| Equipos | Los que configuren | Con un clic; tope de 10 por clave |
| Ambiente virtual | No (si lo programan, es cosa suya) | Sí |
| Instalación | Compilar desde el código; sin ejecutables publicados | Instalador firmado |
| Actualizaciones | A mano | Automáticas |
| Soporte | Issues de GitHub | Directo por correo |

**Ambiente virtual.** Los equipos forman una sola pantalla grande: se ubica cada uno en un mapa y al pasar el borde con la mano el toque sigue en el otro equipo; agarrar y soltar mueve cosas entre ellos. Para 2 PCs primero; celular y vista 3D, no. Después de la validación se prueba el camino (toque remoto con menos de 50 ms y paso por el borde) sin desarrollarlo; si el camino es seguro, entra a la v1.

**Precios y cobro.** Preventa: 9 USD pago único, de por vida, tope de 200 cupos con contador. Lanzamiento: 29 USD el año; desde el segundo mes, 39 USD el año. Quien pagó al menos un año conserva lo básico al vencer. Cobro con Polar (merchant of record, claves de licencia con vencimiento y límite de equipos); falta confirmar que Colombia aparece para retirar. Sin inicio de sesión: la app activa la clave contra Polar y la revisa cada semana, con 30 días de gracia sin internet. Cuenta con sesión solo si algún día hay servicios en la nube. Meta de validación: 30 preventas en 4 semanas de campaña; con 7 se recupera la primera campaña (100.000 COP + dominio y Vercel).

**Entrega y promesa.** Fecha estimada: febrero de 2027 (unos 16 días de trabajo de Opus y 10 del dueño, desde ~11-dic, sin la semana de fin de año; el riesgo es el cupo de Claude). Devolución: total antes de la entrega sin preguntas; también si la entrega se atrasa más de un mes; y 14 días después de recibir la app.

**Sistemas y requisitos.** Oficiales: Windows 11 y Linux con Hyprland (Wayland). GNOME y KDE, experimentales. Windows 10 no.

| | Mínimo | Recomendado |
| --- | --- | --- |
| Procesador | Intel Core i5 11.ª gen o AMD Ryzen 5 7520U (4 núcleos / 8 hilos) | 6 núcleos o más, 2022 en adelante |
| RAM | 8 GB | 16 GB |
| Gráfica Windows | Integrada (Radeon 610M, Iris Xe o superior) | Integrada reciente |
| Gráfica Linux | NVIDIA dedicada (GTX 1650 o superior) | Igual |
| Cámara | Webcam integrada 720p, luz normal | USB 1080p a 30 fps, buena luz |

Medido en los dos PC del dueño: Windows con Radeon 610M a 27,5 fps; Linux con Iris Xe sola a 6-10 fps y con la GTX 1650 a 30 fps. Se adelanta la tarea de CPU en Linux (menos fps sin mano y Pose menos seguido) y una prueba con la Intel sola: si alcanza, el mínimo de Linux baja a integrada.

**Idiomas.** Web, README, guías y app en español e inglés.

**Orden.** Primero lo que abre la preventa (Polar, dominio, definiciones, web bilingüe, GitHub presentable, video real), para abrirla entre el 8 y el 10 de diciembre si pasan los criterios de dec-uaex; la app premium se construye en paralelo y después. Antes del primer retiro: RUT y consulta con un contador por los ingresos del exterior.

**Descartado.** Quitar la calibración del gratis (ya está en el historial público y deja un gratis roto); publicar ejecutables gratis (borra la diferencia con el premium); inicio de sesión para distinguir el premium; Windows 10; prometer enero (sin margen para el cupo de Claude); 1 equipo en el gratis (choca con agarrar y soltar gratis).

> **07-dic:** la preventa (9 USD, 200 cupos, 8–10-dic, Polar) y su meta de validación quedan sin efecto por dec-h80x: lista de espera y cobro al lanzar (feb-2027). El reparto gratis/premium, los requisitos y los precios de lanzamiento siguen igual.
