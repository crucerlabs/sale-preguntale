# Pregúntale a tu negocio

Pregunta en tus palabras cómo va tu negocio y recibe la respuesta con tus números, comprobados.

Es un módulo de [SALE](https://github.com/sale-mx/sale-modulo): se enciende en SALE Negocio y ve los cobros que te hacen con CoDi. Le preguntas "¿qué día vendo más?" o "¿cómo voy este mes contra el pasado?" y te contesta en dos o tres frases.

| Tú, en SALE Negocio                            | La respuesta, con cómo la calculó                   |
| ---------------------------------------------- | --------------------------------------------------- |
| ![Pregunta o toca una.](capturas/comercio.png) | ![Tus números y los pasos.](capturas/respuesta.png) |

## Por qué puedes confiar en la respuesta

- **El modelo no ve tus cobros, solo sumas.** Contesta con Claude Haiku, de Anthropic, que solo puede pedir totales, promedios y comparaciones al módulo. Nunca recibe un cobro suelto, un concepto ni quién pagó.
- **Cada número se comprueba.** Antes de enseñarte la respuesta, el módulo revisa que cada número salga de una de esas consultas o de una cuenta hecha con ellas. Si uno no sale, le pide al modelo corregirlo; si sigue sin salir, te avisa: "No pude comprobar: …".
- **Te enseña cómo lo calculó**, paso por paso, en "Cómo lo calculé".
- **Nunca dice quién.** Para contar clientes que regresan necesita al menos 10 personas; con menos, no contesta.
- **El efectivo no lo ve**, solo los cobros con SALE. Te lo dice cuando importa.

## Qué guarda

- Monto, hora y caja de cada cobro, sin el concepto, hasta 400 días
- Un código anónimo de quien pagó, para contar quién regresa: 90 días, y se borra en cuanto SALE lo pide
- Tus preguntas, sus respuestas y los pasos con que se calcularon, hasta 400 días

Hasta 30 preguntas al día por negocio, una a la vez.

## Para desarrollarlo

Necesitas Docker, Go, Node y pnpm. Corre `make dev` y abre http://localhost:8780: ahí pagas con el banco simulado. Sin `ANTHROPIC_API_KEY`, contesta un modelo falso que no cuesta (`internal/fakemodel`). Los demás comandos están en el `Makefile`.

## Para publicarlo

En Google Cloud, con `infra/produccion.env` (copia `infra/produccion.env.example`):

1. `make publicar`
2. `make registro SALE=… DIRECCION=…` y luego `make secreto`
3. `make llave`: pega ahí tu llave de la API de Anthropic. Se guarda en Secret Manager, nunca en el repositorio.

Cada pregunta cuesta unos centavos de dólar con Claude Haiku 5.5.

## Licencia

[MIT](LICENSE).
