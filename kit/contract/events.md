# Eventos

SALE manda un `POST` firmado a `events.path` de la ficha.

| Tipo | Cuándo | Qué hacer |
|---|---|---|
| `payment.paid` | Un pago quedó confirmado | Por defecto llegan solo los que propuso el módulo. Con `all_payments`, todos los del comercio |
| `payment.closed_outside` | El comercio cerró un cobro tuyo como "Cobrado fuera de SALE": le pagaron en efectivo o de otra forma | **No es un pago**: SALE no lo comprueba. Llega solo al módulo que propuso el cobro, nunca por `all_payments`. Sin `payer_ref` y sin sumar puntos, premios ni comprobantes. `amount_cents` es el total que el comercio dice que recibió; `metadata`, la de tu propuesta |
| `payer.forgotten` | Alguien pidió que lo olviden | Borra lo que guardes de ese `payer_ref` en esa `install_id`. Obligatorio si usas `payer_purpose` |

## Reglas

1. **Revisa la firma** sobre el cuerpo crudo, antes de leerlo. Si no coincide, responde 401.
2. **Descarta repetidos** por `id`. Cada evento llega al menos una vez, a veces más y no siempre en orden.
3. Responde **2xx en menos de 10 segundos**, cuando ya lo guardaste. Si no, SALE reintenta al minuto, a los 5, a los 30, a las 2 horas y a las 12 horas.
4. **Responde 2xx también a los tipos que no conozcas.**
5. `payer_ref` vacío es normal: pagó con QR, no aceptó que lo reconocieran, el módulo no lo pidió o el comercio todavía no acepta que lo haga. Un cobro que armó el comercio y quien paga mandó a su banco desde el enlace que le compartieron cuenta como pagado desde SALE: trae `payer_ref` con las mismas reglas.
6. **Si una ficha nueva pide más** (`all_payments` o un `payer_purpose` distinto), eso llega de cada comercio solo cuando su dueño lo acepta. `all_payments` ya aceptado sigue igual; si cambias `payer_purpose`, `payer_ref` llega vacío hasta que el dueño acepte el nuevo.
7. `point` dice en qué QR del comercio se cobró (`id` y `name`, como "Mesa 4"). Llega en `payment.paid` y `payment.closed_outside`, salvo en pagos de antes del 15 de diciembre de 2026 que se reintenten; en `payer.forgotten`, no. Si falta, sigue sin él. Guarda el `id` para agrupar: el nombre lo puede cambiar el comercio.

8. Después de `payment.closed_outside` no llega `payment.paid` de ese `payment_id`: si el cliente también lo paga por CoDi, SALE le avisa al comercio que lo devuelva.
   `payment.closed_outside` puede llegar cuando el cobro todavía se podía pagar en el banco del cliente; si después lo paga, no llega nada más.

Que tu pantalla vea a alguien irse a pagar no significa que pagó. Lo único que lo prueba es `payment.paid`.
