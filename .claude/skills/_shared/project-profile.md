# Perfil del proyecto

Lo propio de este repositorio que las skills `dev-*` necesitan saber. `dev-sync-skills` lo mantiene al día. Si algo aquí no coincide con el repositorio, gana el repositorio: corrige esta hoja.

Last synced: 2026-12-15 (Pregúntale a tu negocio)

## 1. Estructura

Un solo repositorio. `scratch/` guarda planes y notas, fuera de Git. Guía general: `CLAUDE.md`.
`kit/` y las skills que lista `SKILLS` en el `Makefile` vienen de la plantilla oficial y **no se editan**: `make kit` y la acción diaria los reemplazan.

## 2. Tecnología

| Área | Con qué |
|---|---|
| Servidor y pantallas | Go, plantillas de la librería estándar, JavaScript sin compilar |
| Base | PostgreSQL, migraciones con goose |
| Pruebas en navegador | Playwright, en `e2e/` |
| Modelo de lenguaje | Claude Haiku 5.5 con `github.com/anthropics/anthropic-sdk-go/v2`; modelo falso en `internal/fakemodel` |

## 3. Comandos de verificación

| Qué | Comando |
|---|---|
| Formato y tipos | `make check` |
| Pruebas | `make test` |
| Contrato con SALE | `make conforme`, con `make dev` corriendo |
| Flujo completo | `make e2e` |
| Dependencias | `make audit` |
| Capturas del README, cuando cambia una pantalla | `make capturas` |

## 4. Git

Rama base: `main`. Conventional Commits.

## 5. Tickets

Ninguno.

## 6. Pull requests

Sin formato fijo.

## 7. Ambientes

- **Local:** `make dev`. Para depurar: el tablero `http://localhost:8780` enseña los eventos entregados, y `make logs` lo que dice SALE. Ahí el módulo sale verificado y hecho por SALE.
- **Producción:** Google Cloud con `make publicar` (`infra/`); la llave de Anthropic con `make llave`. O donde la persona lo publique (`Dockerfile`, https, PostgreSQL 18+), con las variables de `dev/env.sh` y los valores que da SALE. Se registra una sola vez con `make registro`; después, cada cambio de ficha lo aprueba SALE (`kit/contract/README.md`, "Cambiar la ficha").

## 8. Fronteras de confianza

- **Contrato:** `kit/contract/`. Lo que no esté en `capabilities.md` no existe.
- **Identidad del comercio:** solo la da SALE con el pase (`Client.AsMerchant`). El `install_id` de la dirección no prueba nada.
- **Propiedad:** toda consulta va acotada a una `install_id`.
- **Dinero:** el servidor calcula en centavos; el módulo nunca cobra ni elige a quién.
- **Eventos:** firma revisada, repetidos descartados, en una transacción.
- **Datos personales:** ninguno de quien paga. `payer_ref` se borra con `payer.forgotten` y nunca sale hacia el modelo.
- **Modelo de lenguaje:** servicio ajeno (`external_services`). Solo recibe la pregunta y sumas; cada número de su respuesta se comprueba.

## 9. Fallas propias de este proyecto

Revisa las filas que toque tu cambio mientras escribes el código, y agrega aquí las que vayas encontrando.

| Falla | Cómo evitarla |
|---|---|
| Una herramienta devuelve algo de un solo cobro o un `payer_ref` | Solo agregados; `TestNoToolEverReturnsAPayerRef` cubre cada herramienta |
| Fechas en UTC en vez de hora de México | Todo pasa por `period` y `AT TIME ZONE` con `America/Mexico_City` |
| Una respuesta tarda más que los 20 s de `call` | La pregunta se contesta aparte; la pantalla espera con `GET` de hasta 15 s |
| El puerto 8782 y el SALE de desarrollo son compartidos con otros módulos | Si otro `make run` lo usa, espera: `make sale` recrea el contenedor de todos |

### 1. Dinero y propuestas

| Falla | Lo correcto |
|---|---|
| Usar el total que manda el navegador | El navegador manda qué se pide; el servidor calcula cuánto |
| Pesos con decimales en el servidor o la base | Centavos enteros. Se dan formato solo al enseñarlos |
| Dar por pagado algo porque la pantalla mandó `sale:proposal` | Solo `payment.paid` prueba un pago |
| Usar `amount_cents` del evento como el total del pedido | Con una cuenta de prueba se cobra menos: el total es el que guardaste al proponer |
| Repetir una propuesta a ciegas tras un error de red | Que la persona lo intente otra vez |

### 2. Separación entre comercios

| Falla | Lo correcto |
|---|---|
| Leer o cambiar una fila solo por su `id` | Siempre `WHERE install_id = …` también |
| Creerle al `install_id` de la dirección para algo privado | `AsMerchant`: SALE dice de quién es el pase |
| Revisar el pase una vez y guardar la respuesta | Se revisa en cada solicitud: la sesión se puede cerrar |

### 3. Eventos

| Falla | Lo correcto |
|---|---|
| Hacer el trabajo fuera de la transacción de `sale.Apply` | Dentro: si falla, SALE lo reenvía y no se aplica dos veces |
| Llamar a otro servicio antes de contestar | Guarda, contesta y llama después |
| Responder error a un evento desconocido | 2xx a lo que no conozcas |
| Guardar algo por `payer_ref` y no borrarlo | `payer.forgotten` borra todo lo de esa persona en esa instalación |
| Asumir que siempre hay `payer_ref` | Vacío es normal: no reconozcas a nadie |

### 4. Pantallas

| Falla | Lo correcto |
|---|---|
| Cargar letras, scripts o imágenes de otro sitio | Todo va en el módulo: el navegador bloquea lo demás |
| Estilos o scripts escritos dentro del HTML | Archivos aparte: la política de seguridad los bloquea |
| Meter texto con `innerHTML` | `textContent`, o la plantilla de Go, que escapa sola |
| Doble toque que repite la acción | `attempt` de `sale.js` bloquea la pantalla mientras dura |
| Error sin salida | Di qué pasó y deja intentarlo otra vez |
| Probarla solo en celular | El marco mide de 320 a 1440 px, y es bajo si giran el teléfono: `expectFits` en `e2e/`, y mírala |
| Mandar `sale:ready` sin nada que ofrecer | Sin él, SALE deja escribir el monto |

### 5. Datos y secretos

| Falla | Lo correcto |
|---|---|
| Pedir celular, tarjeta o contraseña | Nunca, en ninguna pantalla |
| Registrar en logs el pase, el secreto o `payer_ref` | Solo el tipo de error y el `id` del evento |
| Un servicio ajeno que no está en `external_services` | Decláralo: lo revisa SALE |
| Llamar a otro servicio sin límite de tiempo | Pon uno, y decide qué ve la persona si falla |

### 6. Pruebas

| Falla | Lo correcto |
|---|---|
| Probar el contrato solo contra un doble tuyo | `make conforme` y `make e2e` usan SALE de verdad |
| Una prueba que sigue verde si quitas el cambio | Quítalo y compruébalo, sobre todo en permisos |

### 7. Ficha y registro

| Falla | Lo correcto |
|---|---|
| Mover o quitar una ruta de `screens` o `events` al cambiar la ficha | SALE usa la ficha aprobada: deja las dos rutas hasta que apruebe la nueva |
| Cambiar el `id` de un módulo ya registrado | El `id` no cambia: otro `id` es otro módulo, con otra llave |
| Pedirle la llave o el secreto a la persona en el chat | Ella escribe la llave en `make registro` y pone el secreto en su servidor |

## 10. Pantallas

En `internal/*/screens/`, con los estilos de `kit/sale/ui/sale.css`.
