# Módulo de SALE

Un módulo de SALE: propone cuánto se paga, o se entera de lo pagado. **Nunca cobra.** Cómo se corre: `README.md`.

## Cómo trabajar

Quien pide el cambio puede no saber programar. Háblale en su idioma, corto y sin tecnicismos.

1. **¿Se puede?** `sale-viabilidad` antes que nada, también para funciones nuevas. Lo que no está en `kit/contract/capabilities.md` no existe: dilo, no lo inventes ni le busques la vuelta.
2. **Planea** con `dev-spec` si toma más de un paso. Divide en hitos: pedazos que se pueden probar solos.
3. **Construye** con `dev-feature`, un hito a la vez. Primero la prueba que falla, luego el código mínimo que la pasa, luego ordenar. Todo flujo completo lleva su prueba en `e2e/`. Para fallas, `dev-debug`.
4. **Compruébalo:** `make check`, `make test`, `make conforme`, `make e2e` y `make audit`. No digas que funciona sin haberlos corrido.
5. **Revisa** con `dev-review`: que esté correcto y seguro, que no sobre nada y que esté en orden. Confirma cada hallazgo contra el código, arregla los reales y repite hasta que una ronda no deje nada por cambiar.
6. **Guarda** un commit por hito, solo después de esa revisión. Conventional Commits en inglés.

Las decisiones que cambian qué hace el módulo o cómo se ve son de quien lo pidió: explícale las opciones en corto, con tu recomendación, y pregúntale. Lo que aprendas del proyecto y haya que recordar siempre va en este archivo o, con `dev-sync-skills`, en `.claude/skills/_shared/project-profile.md`.

Este módulo es **Pregúntale a tu negocio**: el dueño pregunta en sus palabras por sus ventas y Claude Haiku (`claude-haiku-5-5`, el modelo barato de Anthropic) contesta con herramientas que solo devuelven sumas. Lo que lo hace confiable, y no se rompe:

- **El modelo solo ve agregados.** Todo lo que recibe sale de `internal/preguntale/tools.go`: sumas y conteos del negocio, nunca un concepto (ni se guarda), quién pagó ni un `payer_ref`. Antes de mandarle un resultado, `Leaks` revisa que no lleve ningún `payer_ref` del negocio.
- **Cada número de la respuesta se comprueba** (`grounding.go`) contra lo que dieron las herramientas; si falta, un reintento y luego se marca como "No pude comprobar". Una herramienta nueva debe devolver sus números para que se puedan comprobar.
- **Con menos de 10 personas** reconocidas, nada sobre quién paga.
- **Sin `ANTHROPIC_API_KEY`** en desarrollo contesta el modelo falso (`internal/fakemodel`), que siguen las pruebas. En producción, sin llave la pantalla dice que todavía no puede contestar. La llave la pone la persona con `make llave`: nunca en el chat ni en el repositorio.
- Las preguntas se contestan aparte (`questions.go`): `POST` crea la pregunta y la pantalla espera con `GET`, que tarda hasta 15 s cada vez, porque `call` se rinde a los 20 s y Cloud Run solo da CPU mientras hay una solicitud abierta.

**Publicar y registrar lo hace la persona**, siguiendo "Para publicarlo" de la [plantilla](https://github.com/sale-mx/sale-modulo#para-publicarlo). La llave la escribe ella en su terminal con `make registro`, y el secreto que le contesta lo pone ella en su servidor: nunca se los pidas en el chat ni los guardes en el repositorio. Tú preparas la ficha y le dices qué revisará SALE.
Los comandos que le des para su terminal, cortos: lo largo, en variables (`MODULO=…`) o en un archivo con los pasos, porque una línea larga se parte al pegarla. En Windows todo va en Git Bash.

## Reglas

- **Dinero en centavos enteros.** El total lo calcula el servidor con sus propios precios, nunca el navegador.
- **Solo `payment.paid` prueba un pago.** Con una cuenta de prueba se cobra $0.01 aunque el pedido sume más: guarda tu total al proponer.
- **Todo va separado por `install_id`.** Lo que una pantalla lee o guarda pasa por `AsCustomer`, `AsTeam` o `AsMerchant`, en cada solicitud, con el `install_id` que devuelven y no el de la dirección.
- **Ningún dato personal de quien paga.** Nunca pidas celular, tarjeta ni contraseñas. Si guardas algo por `payer_ref`, bórralo con `payer.forgotten`.
- **Secretos, pases y `payer_ref`** nunca en logs, errores, pruebas ni Git.
- **Cada pantalla, lo suyo:** antes de hacer o cambiar una, lee su tarjeta en `kit/contract/screens.md`: quién la ve, qué le llega, qué puede su pase y qué no. Cada una con sus propias rutas, y cada ruta propone con `ProposeFrom` y su pantalla.
- **Pantallas:** nada de otros sitios, nada de estilos o scripts dentro del HTML. Usa `ui/sale.css` y `ui/sale.js`. Textos en español de México, de tú, cortos.
- **Servicios ajenos:** solo desde el servidor, con límite de tiempo y declarados en `external_services`.
- **No edites `kit/`** ni las skills que lista `SKILLS` en el `Makefile`: `make kit` y la acción diaria los reemplazan. Si le falta algo, resuélvelo en tu código y dilo; lo propio del proyecto va en `project-profile.md`. Lo que la plantilla cambia fuera del kit está en `kit/CAMBIOS.md`: después de `make kit`, trae a tu módulo lo que diga.
- **La ficha publicada no manda:** SALE usa la que aprobó. No quites ni muevas una ruta de `screens` o `events` hasta que apruebe la nueva; mientras, deja las dos. `make dev` toma tus cambios, ya aceptados, en cuanto reinicias `make run`; SALE de verdad, no. Reglas completas: `kit/contract/README.md`.
- **El `id` no cambia nunca** después de registrarlo: otro `id` es otro módulo, con otra llave.
- **La marca la pone SALE:** el nombre y el ícono del módulo van arriba del marco y en comprobantes; no los repitas arriba de tu pantalla.

## Código

- Legibilidad primero: cada función en un solo nivel de abstracción. Lo mínimo que hace falta.
- Comentarios solo para el porqué, máximo dos líneas.
- Antes de crear algo, busca si ya está en `kit/sale`, en la librería estándar o en una dependencia actual. Una dependencia nueva se justifica; versiones fijas.
- El módulo conserva el nombre `modulo` en `go.mod`: el kit lo importa así.

## Mapa

| Dónde                  | Qué                                                                                                                                                  |
| ---------------------- | ---------------------------------------------------------------------------------------------------------------------------------------------------- |
| `kit/contract/`        | El contrato: `capabilities.md`, `screens.md`, `events.md`, `openapi.yaml`, `schemas/`                                                                |
| `kit/sale/`            | `Client` (`ProposeFrom`, `AsCustomer`, `AsTeam`, `AsMerchant`), `Receiver` (eventos), `Render` (pantallas), `OpenDB`, `Migrate`, `Handler` y `Serve` |
| `kit/sale-dev.env`     | La versión de SALE compilado con la que corren `make dev` y las pruebas                                                                              |
| `kit/saletest/`        | Base aparte, eventos firmados y un SALE falso para las pruebas                                                                                       |
| `internal/preguntale/` | Cobros, herramientas (`tools.go`), comprobación (`grounding.go`), el modelo (`ask.go`), preguntas y la pantalla del dueño                            |
| `internal/fakemodel/`  | Modelo falso para pruebas y `make dev`                                                                                                               |
| `infra/`               | `make publicar`, `make secreto` y `make llave` en Google Cloud                                                                                       |
| `cmd/server/`          | Variables, rutas y arranque                                                                                                                          |
| `kit/e2e/sale.ts`      | Abrir cada pantalla, pagar y entrar como comercio en las pruebas de navegador; se importan desde `e2e/sale.ts`                                       |
