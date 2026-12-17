# Contrato de los módulos, v1

Un módulo es un programa aparte que se conecta a SALE **solo por red**, en el lenguaje y el lugar que sea. Propone cuánto se paga o se entera de lo pagado.
**Nunca cobra**, ni elige a quién va el dinero, ni ve el celular de nadie.

| Archivo | Qué trae |
|---|---|
| [capabilities.md](capabilities.md) | Qué puede y qué no puede hacer un módulo. Empieza aquí |
| [screens.md](screens.md) | Una tarjeta por pantalla: quién la ve, qué recibe, qué puede su pase y qué no. Cómo le habla a SALE |
| [events.md](events.md) | Cómo se entera de los pagos |
| [openapi.yaml](openapi.yaml) | Lo que le puede pedir a SALE |
| [schemas/](schemas) | La forma exacta de la ficha, los eventos y las propuestas |
| [examples/](examples) | Eventos de muestra y una firma ya calculada para comprobar la tuya |

## De punta a punta

1. El comercio enciende el módulo. Desde entonces tiene una **instalación** (`install_id`): todo lo que guardes va separado por ella.
2. Alguien escanea un QR y SALE abre tu pantalla con un **pase** de un solo propósito.
3. Tu pantalla le manda el pedido a **tu servidor**, que calcula el total con sus propios precios.
4. Tu servidor manda la **propuesta** a SALE, firmada, y recibe `proposal_id`.
5. Tu pantalla le avisa a SALE con `sale:proposal`. SALE enseña el monto y, si la persona confirma, cobra.
6. Cuando el banco confirma, tu servidor recibe `payment.paid`.

## Firma

Todo lo que viaja entre servidores va firmado con [Standard Webhooks](https://www.standardwebhooks.com), en los dos sentidos y con el mismo secreto. Hay librerías oficiales para casi cualquier lenguaje.
El secreto lo da SALE al registrar el módulo, una sola vez. Nunca va en el código, en la pantalla ni en los logs.

## La ficha

`sale.module.json` dice cómo se llama el módulo, qué pantallas tiene, qué recibe y quién responde por él. El módulo la publica en `<dirección>/sale.module.json`.
Las rutas son relativas a esa dirección: con `https://ejemplo.mx/propina` y `"customer": "/"`, la pantalla es `https://ejemplo.mx/propina/`.

Ahí también le ayudas al comercio a encontrarte: una descripción que diga **qué le resuelves**, palabras clave, los giros para los que sirve, un ícono y tu página.
Quién hizo el módulo no lo dices tú: lo registra SALE, y es lo que ve el comercio.

**Qué ve el comercio** en la ficha del módulo: nombre, ícono, descripción, quién lo hizo, tu página, giros, dónde lo va a usar (según tus pantallas), qué recibe ("Se entera de todos tus pagos", "Reconoce a quien te paga para {payer_purpose}", "Puede usar la cámara en SALE Cobros y en tu panel para {camera.business}" o "Puede usar la cámara de tus clientes para {camera.customer}, solo si cada quien lo permite") y, con `is_paid`, "Gratis por ahora". Lo busca por nombre, descripción, creador, `keywords` y giros; las `keywords` no se enseñan. `stores`, `external_services` y `operator` solo los lee SALE al revisarlo.

**Cuándo SALE rechaza la ficha:** si no contesta 200 en 10 segundos sin redirigir (tampoco de http a https ni a `www`), si pesa más de 64 KB, si trae campos que no están en el [esquema](schemas/manifest.schema.json) o textos con espacios al inicio o al final, o si tu dirección no está en internet con https. El ícono es PNG y SALE lo vuelve a codificar.

## Registrarlo

1. Pídele una **llave** a SALE en [sale@crucerlabs.com](mailto:sale@crucerlabs.com). Sirve para un módulo, una vez, y vence a los 30 días. Ahí mismo se piden las aprobaciones, una dirección o un secreto nuevo. Nunca mandes una llave ni un secreto por correo.
2. Con tu módulo ya publicado, mándala a [`POST /modules/v1/registrations`](openapi.yaml) con tu dirección. SALE lee tu ficha y tu ícono, y te contesta el **secreto** una sola vez.
3. Queda como **No verificado**: lo ven tu negocio y los que SALE le asigne a tu cuenta de creador. Al verificarlo lo ven todos.

SALE solo aprueba y verifica módulos que cumplen [lo que permite la ley](legal.md): léelo antes de construir.

Necesitas tu propio negocio en SALE para probarlo de verdad: díselo al pedir la llave. Si SALE quita un negocio de tu lista, se le apaga y deja de mandarte sus eventos.

## Cambiar la ficha

SALE usa la ficha que aprobó, no la que publiques después. Si cambias el nombre, el ícono, las pantallas, los eventos o lo que pides, pídele que lo apruebe:

- Mientras tanto, **no quites ni muevas rutas** de `screens` o `events`: deja funcionando las viejas y las nuevas.
- Desde que pidas la aprobación hasta que SALE la aplique, no vuelvas a publicar la ficha ni el ícono: si cambia un solo byte, se rechaza y hay que pedirla otra vez.
- Lo que pidas de más (`all_payments`, `camera` o un motivo distinto en `payer_purpose` o en `camera`) lo acepta cada comercio por su cuenta.
- El `id` no cambia nunca: otro `id` es otro módulo, con otra llave.
- Si cambias de dirección o se filtra tu secreto, pídeselo a SALE: lo cambia sin registrar otra vez. El secreto nuevo vale en cuanto SALE lo aplica, así que cámbialo de inmediato en tu servidor; los eventos que fallen mientras tanto se reintentan.

## Apagado por el comercio

Si el comercio apaga tu módulo, sale de todos sus QR, tanto de lo que abre quien paga como de lo que usa el equipo: ahí se vuelve a escribir el monto. Al encenderlo otra vez, el comercio elige de nuevo en qué QR se usa.

## Pausado por SALE

SALE puede pausar un módulo. Mientras tanto, sus pantallas no se abren, SALE contesta 403 `module_suspended` y los eventos esperan: llegan cuando lo reanuda. El comercio lo sigue viendo, opaco, como "Pausado por SALE", y puede apagarlo. Sus QR lo recuerdan: mientras, quien paga escribe el monto, y al reanudarlo vuelven a abrirlo.

## Retirado por SALE

SALE también puede retirar un módulo, y eso no se deshace. Se apaga en todos los comercios, ninguno lo vuelve a ver, sus pantallas no se abren y SALE contesta 403 `module_retired`. En sus QR, quien paga escribe el monto. Los eventos que no le habían llegado se borran y no se le mandan más, tampoco `payer.forgotten`; solo puede llegar uno que ya iba en camino. Lo que guarde de quien pagó bórralo tú. Su `id` y su nombre quedan ocupados: registrarlo otra vez da `taken_id` o `taken_name`.

## Dinero

- Siempre en **centavos enteros**: `4500` son $45.00.
- Con una cuenta de prueba, SALE enseña tu total pero cobra `test_amount_cents`. Un módulo no decide qué es de prueba.

## Versiones

Dentro de v1 solo se agregan campos opcionales y eventos nuevos: **ignora lo que no conozcas**. Lo que rompa a un módulo será `/modules/v2/`, y convivirá con v1.
