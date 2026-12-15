# Lo que permite la ley

> **SALE solo aprueba módulos que cumplan esto.** Al revisar uno, y en cada cambio de ficha, SALE lo compara con esta página. Lo que esté en "No se puede" no se aprueba; lo que esté en "Depende" se aprueba solo si cumples lo que pide.
>
> Esto **no es asesoría legal**: es un resumen de las reglas que más tocan a un módulo, con su fuente. Si tu idea no aparece o tienes duda, pregunta antes de construir en [sale@crucerlabs.com](mailto:sale@crucerlabs.com).

Lo que ya hace SALE por ti: solo SALE cobra, el dinero llega directo a la cuenta del comercio y tu módulo nunca lo toca. Eso te deja fuera de casi toda la regulación financiera. Lo que sigue es lo que **sí** te toca.

## En corto

| Idea | ¿Se puede? | Por qué | Fuente |
|---|---|---|---|
| Vender lo que vende el comercio: un menú, un servicio, una entrada | Se puede | El dinero va a la cuenta del propio comercio | pey 5.4 |
| Propina | Se puede, si es opcional | Quien paga la elige o la quita. Nunca va sumada sin que la acepte | LFPC art. 10 · Profeco |
| Puntos, sellos o recompensas que solo se canjean en ese comercio | Se puede | No son dinero electrónico si no se pueden cambiar por dinero | Ley Fintech art. 24 fr. I |
| Anticipo o apartado de una compra concreta | Se puede | Di antes de pagar qué cubre, cuánto es y si se devuelve | LFPC arts. 7 Bis y 76 Bis |
| Promociones y descuentos | Se puede | Con condiciones y vigencia a la vista, y cumpliéndolas | LFPC arts. 46 a 50 |
| Saldo a favor, monedero o tarjeta de regalo | Depende | Solo se canjea en ese comercio y nunca se cambia por efectivo. Desde 645 UMA por operación hay obligaciones contra el lavado de dinero | Ley Fintech art. 24 fr. II · LFPIORPI art. 17 fr. II |
| Pedir datos de quien paga, como su nombre o su correo | Depende | Solo lo necesario, con tu aviso de privacidad. Datos de salud o de creencias, casi nunca | LFPDPPP arts. 7, 8 y 15 |
| Usar la cámara, o pedir una foto, de quien paga | Depende | Solo para lo que dice `camera.customer`, con tu aviso de privacidad: la imagen de una persona es un dato personal. Reconocer caras, pregunta a SALE antes | LFPDPPP arts. 7, 8 y 15 |
| Mandar datos de quien paga a otro servicio | Depende | Tu aviso de privacidad lo dice, la persona lo acepta y SALE lo revisa en `external_services` | LFPDPPP arts. 35 y 36 · LFPC art. 76 Bis |
| Bebidas alcohólicas | Depende | Nunca a menores, y con los permisos de su estado | Ley General de Salud art. 220 |
| Farmacias y medicamentos, casinos con permiso, entidades financieras | Depende | pey pide autorización previa por escrito. Pregunta a SALE antes de construir | pey Anexo C.2 |
| Donativos | Depende | Solo organizaciones con autorización vigente | pey Anexo C.1 · LFPIORPI art. 17 fr. XIII |
| Ayudar al comercio a facturar | Depende | La factura la timbra un proveedor autorizado por el SAT. Pregunta a SALE antes | CFF art. 29 |
| Usar el logo o la marca CoDi en tu módulo | Depende | Es de Banco de México y tiene sus propias reglas | pey 4.6 |
| Rifas, sorteos, concursos al azar o apuestas | **No**, sin permiso de Gobernación | Todo sorteo pide permiso, aunque sea gratis | Ley de Juegos y Sorteos arts. 3 y 4 · su Reglamento art. 7 · pey Anexo C.1 |
| Guardar dinero de quien paga, o un saldo que se retire o se mande a otros | **No** | Solo lo hace una institución de fondos de pago electrónico autorizada | Ley Fintech arts. 22 y 124 |
| Cobrar para otros negocios o repartir un pago entre varios | **No** | pey prohíbe agregar o dispersar pagos | pey 3.3, 5.2(d) y 5.4 |
| Prestar dinero, dar crédito o juntar dinero del público (tandas, inversiones, financiamiento colectivo) | **No** | Pide autorización como banco o entidad financiera | Ley de Instituciones de Crédito art. 103 · Ley Fintech art. 15 · pey Anexo C.1 |
| Criptomonedas, cambio de divisas o envío de dinero | **No** | pey no deja usar CoDi para eso | pey Anexo C.1 · Ley Fintech art. 30 |
| Tabaco | **No** | No se puede vender por internet al consumidor | Ley General para el Control del Tabaco art. 16 fr. IV |
| Armas, contenido para adultos, sustancias controladas, piratería, esquemas piramidales o venta de datos | **No** | pey lo prohíbe | pey Anexo C.1 |
| Sumar cargos que quien paga no eligió o no vio antes de pagar | **No** | El precio que se enseña es el total | LFPC arts. 7 Bis y 10 |
| Un concepto o un nombre que engañe sobre quién cobra, cuánto o por qué | **No** | pey lo prohíbe y es publicidad engañosa | pey 5.2(b) · LFPC art. 32 |
| Llamarse "banco", ofrecer "ahorro" o "crédito", o decir que te autorizó una autoridad | **No** | Esas palabras son de las entidades autorizadas | Ley de Instituciones de Crédito art. 105 · Ley Fintech art. 129 |
| Cobros recurrentes o suscripciones | **No**, por ahora | SALE no los hace, y la ley pide consentimiento expreso | [capabilities.md](capabilities.md) · LFPC art. 76 Bis fr. VIII |

## pey

pey es quien conecta a SALE con CoDi. Sus términos aplican a todo lo que se cobra por SALE, también a lo que propone tu módulo. Si un módulo los rompe, pey puede suspender a SALE completa (7.1).

- Nada de cobros por algo ilegal, ni de engañar a quien paga sobre quién cobra, cuánto o por qué (5.2).
- Nada de cobrar para otro negocio, juntar el dinero en una cuenta y repartirlo después, ni actuar como agregador (3.3, 5.2(d), 5.4).
- Su lista de actividades prohibidas (Anexo C.1) y la que pide su permiso por escrito (Anexo C.2) aplican tal cual. Están resumidas en la tabla.
- Las devoluciones las hace el comercio desde su cuenta, no SALE ni el módulo (2.7). Si tu módulo promete devolver, dile al comercio que le toca a él.
- La marca CoDi es de Banco de México (4.6).

## CoDi y SPEI

CoDi es de Banco de México y corre sobre SPEI. Sus reglas (Circular 14/2017 y sus cambios) son para bancos y participantes, no para módulos. Lo que sí te afecta:

- **Solo SALE manda cobros.** Tu módulo no genera QR de CoDi ni pide transferencias por su cuenta.
- **Cada cobro tiene tope.** Banco de México pide a los bancos dejar cobros de hasta 6,000 UDIS por mensaje, desde el 23 de febrero de 2026 (Circular 2/2025). El banco de quien paga y SALE pueden poner topes menores. Si tu módulo arma cuentas grandes, puede que no pasen.
- **El banco enseña el nombre del titular** de la cuenta que cobra. Tu concepto no lo puede contradecir.

## Fintech, bancos y crédito

La Ley Fintech y la de Instituciones de Crédito reservan a entidades autorizadas por la CNBV todo lo que sea **guardar, mover o prestar dinero de otros**. Hacerlo sin autorización es delito (Ley Fintech art. 124: de 7 a 15 años de prisión).

- Tu módulo nunca recibe ni guarda dinero: lo recibe el comercio, en su cuenta.
- Un **saldo** solo es legal si lo emite el comercio, solo se usa con él y no se convierte en efectivo (Ley Fintech art. 24). Si se puede retirar, transferir a otra persona o usar en otros negocios, ya es dinero electrónico.
- Puntos y recompensas: lo mismo. Que no se cambien por dinero.
- No prestes ni ofrezcas pagar después con intereses, y no juntes dinero de muchas personas para prestarlo o invertirlo.

## Lavado de dinero

La LFPIORPI llama **actividades vulnerables** a algunos negocios y les pide identificar a sus clientes y avisar al SAT desde ciertos montos. Se miden en UMA: en 2026 la UMA diaria es de $117.31.

- **Sorteos y concursos** con permiso: identificar desde 325 UMA (unos $38,126) y avisar desde 645 UMA (unos $75,665) por operación (art. 17 fr. I).
- **Tarjetas prepagadas, monederos y certificados de recompensa** que no emite un banco: identificar y avisar desde 645 UMA por operación (art. 17 fr. II).
- **Préstamos, inmuebles, joyas, autos, obras de arte y donativos** también lo son, con otros montos (art. 17).
- pey pide su permiso por escrito para cualquier actividad vulnerable (Anexo C.2).

Tu módulo no ve quién paga, así que **no puede cumplir esas obligaciones** por el comercio. Si tu idea toca una de estas actividades, pregunta a SALE antes.

## Datos personales

Aplica la Ley Federal de Protección de Datos Personales en Posesión de los Particulares, nueva desde el 21 de marzo de 2025. La vigila la Secretaría Anticorrupción y Buen Gobierno.

- **Eres responsable** de lo que tu módulo pida o guarde. Necesitas tu propio aviso de privacidad (art. 15): quién eres, qué datos pides, para qué y cómo pedir que los borres.
- **Pide lo mínimo** y úsalo solo para lo que dijiste (arts. 11 y 12). Para otro fin, vuelve a pedir permiso.
- **Datos financieros:** consentimiento expreso (art. 7). Tu módulo de todos modos nunca pide celular, CLABE, tarjeta ni datos del banco.
- **Datos sensibles** (salud, origen, religión, preferencia sexual, opiniones políticas): consentimiento expreso y por escrito, con firma (art. 8). Si tu idea los necesita, pregunta a SALE antes.
- **Imágenes:** una foto o un video donde se ve a alguien es un dato personal, también si llega por un campo para subir archivos. Úsalo solo para tu motivo, no lo guardes si no hace falta y dilo en tu aviso.
- **Pasarlos a otro servicio** es una transferencia: dilo en tu aviso y pide que lo acepten (arts. 35 y 36). Además, declara ese servicio en `external_services`.
- **Cuídalos** con medidas de seguridad (art. 18), y si se filtran, avisa de inmediato a las personas afectadas (art. 19).
- Lo que SALE te da de quien paga (el código de `payer_purpose`) solo sirve para el propósito que aceptó. No lo cruces con otros datos para saber quién es.

## Consumidor

Aplica la Ley Federal de Protección al Consumidor. Quien vigila es Profeco. La cumple el comercio, pero es tu pantalla la que se la enseña a quien paga.

- **El total, a la vista** antes de pagar, con impuestos y cualquier cargo incluido (art. 7 Bis).
- **Nada que no hayan pedido:** ni servicios ni cargos sin su consentimiento (art. 10). La propina es voluntaria: no puede ir sumada de antemano.
- **Publicidad cierta:** nada que confunda sobre el producto, el precio o la promoción (art. 32).
- **Promociones:** con sus condiciones y su vigencia, y se cumplen (arts. 46 a 50). Si la promoción es un sorteo, también pide permiso de Gobernación.
- **Venta en línea:** antes de pagar, quien paga ve qué compra, sus condiciones y cómo reclamar al comercio (art. 76 Bis). Respeta a quien no quiere recibir publicidad.
- **Cobros recurrentes:** la ley pide consentimiento expreso, aviso previo y cancelar de inmediato (art. 76 Bis fr. VIII y IX). SALE aún no los permite.

## Otros

- **Juegos y sorteos.** La Ley Federal de Juegos y Sorteos prohíbe los juegos de azar y pide permiso de la Secretaría de Gobernación para cualquier sorteo (arts. 1 a 4). Su Reglamento incluye los sorteos gratis y los de promoción comercial (art. 3, fr. XXIII a XXVII, y art. 7). Una "rifa" en un módulo necesita ese permiso, a nombre de quien la organiza.
- **Alcohol.** Nunca a menores (Ley General de Salud art. 220). Los horarios y permisos de venta los pone cada estado y municipio: por confirmar en cada caso.
- **Tabaco.** No se vende al consumidor por internet ni por ningún medio de comunicación (Ley General para el Control del Tabaco art. 16 fr. IV).
- **Facturas.** Las emite el comercio con su sello digital, a través del SAT o de un proveedor autorizado (Código Fiscal de la Federación art. 29). Un módulo nunca pide la e.firma ni la contraseña del SAT.
- **Aclaraciones.** Una duda sobre la transferencia la atiende el banco de quien paga, y una queja sobre la compra, el comercio o Profeco. CONDUSEF atiende a usuarios de entidades financieras, no a módulos.

## Por confirmar

- Las reglas de Banco de México para usar la marca y el logo de CoDi: no encontramos su texto público.
- Qué autorización exige pey a una organización para recibir donativos.
- Si un banco o SALE fijan topes por cobro distintos a 6,000 UDIS.

## Fuentes

Todas consultadas el 14 de diciembre de 2026.

- pey, [Términos y condiciones del API](https://pey.mx/legal/terminos-api), actualizados el 13 de octubre de 2026.
- Banco de México, [CoDi](https://www.banxico.org.mx/sistemas-de-pago/codi-cobro-digital-banco-me.html) y [Circular 14/2017, reglas del SPEI](https://www.banxico.org.mx/marco-normativo/normativa-emitida-por-el-banco-de-mexico/circular-14-2017/sistema-pagos-spei-disposicio.html).
- Banco de México, [Circular 2/2025](https://dof.gob.mx/nota_detalle_popup.php?codigo=5749927) (tope de 6,000 UDIS) y [Circular 9/2026](https://dof.gob.mx/nota_detalle_popup.php?codigo=5790862) (experiencia homologada en el celular), en el DOF.
- [Ley para Regular las Instituciones de Tecnología Financiera](https://www.diputados.gob.mx/LeyesBiblio/pdf/LRITF.pdf), última reforma DOF 14-11-2025.
- [Ley de Instituciones de Crédito](https://www.diputados.gob.mx/LeyesBiblio/pdf/LIC.pdf), última reforma DOF 14-11-2025.
- [Ley Federal para la Prevención e Identificación de Operaciones con Recursos de Procedencia Ilícita](https://www.diputados.gob.mx/LeyesBiblio/pdf/LFPIORPI.pdf), última reforma DOF 16-07-2025, y el [portal de actividades vulnerables del SAT](https://www.sat.gob.mx/minisitio/ActividadesVulnerables/index.html).
- INEGI, [UMA 2026](https://www.inegi.org.mx/temas/uma/).
- [Ley Federal de Protección de Datos Personales en Posesión de los Particulares](https://www.diputados.gob.mx/LeyesBiblio/pdf/LFPDPPP.pdf), publicada DOF 20-03-2025, última reforma DOF 14-11-2025.
- [Ley Federal de Protección al Consumidor](https://www.diputados.gob.mx/LeyesBiblio/pdf/LFPC.pdf), última reforma DOF 12-12-2025, y Profeco, [La propina ¿es obligatoria?](https://www.gob.mx/profeco/prensa/la-propina-es-obligatoria-profeco-te-responde).
- [Ley Federal de Juegos y Sorteos](https://www.diputados.gob.mx/LeyesBiblio/pdf/109.pdf) y su [Reglamento](https://www.diputados.gob.mx/LeyesBiblio/regley/Reg_LFJS.pdf), última reforma DOF 16-11-2023.
- [Ley General de Salud](https://www.diputados.gob.mx/LeyesBiblio/pdf/LGS.pdf) y [Ley General para el Control del Tabaco](https://www.diputados.gob.mx/LeyesBiblio/pdf/LGCT.pdf).
- [Código Fiscal de la Federación](https://www.diputados.gob.mx/LeyesBiblio/pdf/CFF.pdf), última reforma DOF 09-04-2026.
