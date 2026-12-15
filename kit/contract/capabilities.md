# Qué puede hacer un módulo

Antes de construir, parte la idea en necesidades y busca cada una aquí. **Lo que no está en la tabla no existe:** se pide, no se improvisa.
Qué hace cada pantalla, qué recibe y qué no puede: [su tarjeta en screens.md](screens.md).

| Necesidad | ¿Se puede? | Cómo |
|---|---|---|
| Que quien paga arme su pedido al escanear un QR | Sí | [Pantalla `customer`](screens.md#customer-quien-paga) y una propuesta |
| Que el equipo arme la cuenta en SALE Cobros | Sí | [Pantalla `team`](screens.md#team-el-equipo-del-comercio) y una propuesta |
| Que solo el equipo dé un descuento o un precio libre | Sí | Propuesta con `"screen": "team"`: SALE rechaza el pase de quien paga |
| Que el equipo vea o guarde lo de su QR en SALE Cobros, como los pedidos de una mesa o una venta en efectivo | Sí | `/sessions` con `"screen": "team"`: SALE dice el QR y quién cobra (`member.id`, sin su nombre) |
| Que el equipo cambie precios o ajustes, o vea lo de todo el comercio | No | Eso va en la pantalla `merchant` |
| Saber en qué QR se abrió la pantalla | Sí | `point` de `/sessions`, en `customer` y `team` |
| Que el dueño lo configure y vea lo suyo | Sí | [Pantalla `merchant`](screens.md#merchant-el-dueño), preguntando por su pase en cada solicitud |
| Saber que se pagó lo que propuso | Sí | Evento `payment.paid` |
| Saber en qué QR (mesa o caja) se pidió | Sí | `point` del evento `payment.paid` |
| Saber que el comercio cobró fuera de SALE lo que propuso, como en efectivo | Sí | Evento `payment.closed_outside`. No es un pago: sin `payer_ref`, puntos, premios ni comprobantes |
| Leer códigos de barras en la caja | Sí | Con un lector USB o Bluetooth, que escribe en un campo de texto de la pantalla `team` |
| Usar la cámara en la caja o en el panel del dueño | Sí, con revisión | `camera.business`, para las pantallas `team` y `merchant`. El comercio lo acepta al encenderlo. Cómo pedirla: [screens.md](screens.md#cámara) |
| Usar la cámara de quien paga | Sí, con revisión, si acepta | `camera.customer`. El comercio lo acepta y, además, SALE le pregunta a cada persona en su celular |
| Usar el micrófono o la ubicación | No | El marco no los permite. La cámara da solo video |
| Saber de todos los pagos del comercio | Sí, con revisión | `events.all_payments`. El comercio lo acepta al encenderlo, o después si lo pides más tarde |
| Reconocer a quien regresa | Sí, si acepta | `payer_purpose`. Recibe un código distinto en cada comercio, nunca su celular |
| Guardar sus propios datos | Sí | En su base, separados por `install_id` |
| Llamar a servicios ajenos | Sí, con revisión | Solo desde su servidor, declarados en `external_services` |
| Cobrar, o elegir a quién va el dinero | **Nunca** | Solo SALE cobra, y solo a la cuenta del comercio |
| Ver el celular, la CLABE o el nombre de quien paga | **Nunca** | |
| Pedir en su pantalla celular, contraseñas, tarjetas o datos del banco | **Nunca** | |
| Saber quién pagó con QR de CoDi | No | El banco no lo dice: `payer_ref` llega vacío |
| Enterarse de cobros vencidos o rechazados | No | Un cobro vencido se puede volver a intentar |
| Mandar avisos a quien paga | No | |
| Devolver dinero o cobrar cada mes | No | |
| Ver datos de otro módulo o de otro comercio | No | |
| Cargar en su pantalla recursos de otros sitios | No | Letras, imágenes y scripts van en el propio módulo |
| Crear un cobro para un pedido que nace en otro sitio, como una tienda en línea | Todavía no | Está previsto como `POST /modules/v1/{module}/links` |
| Cobrarle una cuota al comercio por usar el módulo | Todavía no | Con `"is_paid": true` el comercio lo ve como "Gratis por ahora" |
| Que todos los comercios lo vean | Al verificarlo | Entra "No verificado": solo lo ven los negocios que SALE asigna a quien lo hizo |

## Límites

- Propuestas: cada una vence en 10 minutos. Cuántas por persona, en la tarjeta de su pantalla.
- Concepto: hasta 40 caracteres.
- Cada solicitud a SALE pesa hasta 16 KB.
- Cuánto dura cada pase, en la tarjeta de su pantalla.
