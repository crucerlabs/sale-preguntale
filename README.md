<img src=".github/readme/portada.png" width="100%" alt="SALE. Módulos hechos por ti: dale algo más a cada pago.">

# Módulos para SALE

**[Empieza](#empieza)** · **[Con Claude](#hazlo-tuyo-con-claude)** · **[A mano](#o-hazlo-a-mano)** · **[Comandos](#comandos)** · **[Publicar](#para-publicarlo)** · **[El contrato](kit/contract/README.md)**

SALE es una forma de pagar con CoDi en México: escaneas un QR, aceptas en la app de tu banco y listo.
Un **módulo** le agrega algo a ese pago: un menú, propina, puntos, un lector de códigos de barras para la caja. Vive en tu servidor y se conecta a SALE por red.

Este repositorio trae todo para hacer el tuyo: un módulo de ejemplo que funciona (Propina), el contrato, piezas listas y **SALE completo en tu computadora**, con banco y dinero de mentira.

<img src=".github/readme/pasos.png" width="100%" alt="1. Tu módulo dice cuánto. 2. SALE manda el cobro. 3. SALE te avisa que ya pagaron.">

## Empieza

Necesitas [Docker](https://www.docker.com), [Go 1.27](https://go.dev), [Node 24](https://nodejs.org) y [pnpm](https://pnpm.io).

1. Crea tu repositorio con el botón **Use this template** y clónalo.
2. Instala las pruebas y su navegador: `cd e2e && pnpm install && pnpm exec playwright install chromium && cd ..`
3. Corre `make dev` y abre **http://localhost:8780**.

En ese tablero pagas como cliente, aceptas el cobro como si fueras el banco, entras como comercio y ves cada evento que recibe tu módulo.

### En Windows

Corre todo en **Git Bash**, que viene con [Git para Windows](https://git-scm.com/download/win): el `Makefile` necesita bash. `make` no viene incluido; instálalo con Go desde PowerShell:

```text
winget install GoLang.Go ezwinports.make
```

Luego cierra y vuelve a abrir Git Bash. Si no encuentra `make`, corre `where.exe make` en PowerShell y agrega esa carpeta a tu `PATH` en `~/.bashrc`.

Sin compilador de C, `make test` corre sin `-race`. El repositorio ya pide finales de línea LF (`.gitattributes`), así que no cambies `core.autocrlf`.

## Hazlo tuyo con Claude

<img src=".github/readme/claude.gif" width="100%" alt="Claude Code: tú lo dices, Claude lo hace. La mascota de Claude Code arma cuatro módulos en un celular: un menú, una reserva con anticipo, una tarjeta de sellos y un lector de códigos de barras para la caja.">

Copia este prompt, pégalo en [Claude Code](https://claude.com/claude-code) y cambia la última línea por tu idea:

```text
Ayúdame a crear un módulo para SALE a partir de esta plantilla:
https://github.com/sale-mx/sale-modulo

Si todavía no la tengo en esta carpeta, crea mi repositorio desde ella y clónalo.
Antes de empezar lee README.md, CLAUDE.md y kit/contract/capabilities.md, y trabaja como dicen.

Lo que quiero: [describe tu idea con tus palabras]
```

Primero te dice si se puede. Luego lo planea contigo, lo construye con pruebas y lo revisa. Al final cambia este README por uno de tu módulo, con capturas de tus pantallas.

## O hazlo a mano

| Dónde                 | Qué                                                                                  |
| --------------------- | ------------------------------------------------------------------------------------ |
| `sale.module.json`    | La ficha: nombre, ícono, pantallas y cómo te buscan. **Cambia el `id`**              |
| `internal/propina/`   | El módulo de ejemplo. Sustitúyelo por el tuyo                                        |
| `migrations/`         | Sus tablas                                                                           |
| `e2e/propina.spec.ts` | Su prueba de punta a punta                                                           |
| `kit/contract/`       | El contrato. Empieza por [lo que se puede y lo que no](kit/contract/capabilities.md) |
| `kit/sale/`           | Piezas listas: firma, eventos, pantallas, estilos                                    |

¿Otro lenguaje? También: el contrato es solo HTTP. Conserva `kit/`, `dev/`, `e2e/` y `sale.module.json`, escucha en el puerto 8782 y publica tu ficha. En el `Makefile` cambia lo que corren `run`, `check`, `test` y `audit`, y en `.github/actions/preparar` cambia Go por lo tuyo. `make e2e` te dice si cumples el contrato.

### Que se vea bien en cualquier ancho

Tu pantalla se acomoda sola al marco donde la abre SALE: de **320 a 1440 px** de ancho, y bajito si giran el teléfono.
`ui/sale.css` ya deja textos y campos en una columna que no se estira. Para usar todo el ancho pon `class="full"` en `body`, y `class="columns"` en una lista para repartirla en columnas. Lo demás, con `@media (min-width: …)`: ahí mide el marco, no la ventana.
`expectFits`, en `kit/e2e/sale.ts`, falla si algo se sale por un lado.

## Comandos

| Comando         | Para qué                                                                      |
| --------------- | ----------------------------------------------------------------------------- |
| `make dev`      | Levanta SALE y tu módulo. `Ctrl+C` y otra vez `make run` para ver tus cambios |
| `make check`    | Formato y errores comunes                                                     |
| `make test`     | Pruebas de tu servidor                                                        |
| `make conforme` | Revisa el contrato, con `make dev` corriendo                                  |
| `make registro` | Registra tu módulo ya publicado con la llave que te dio SALE                  |
| `make e2e`      | Contrato y pagos completos en un navegador                                    |
| `make capturas` | Toma en `capturas/` tus pantallas para el README                              |
| `make audit`    | Vulnerabilidades en dependencias                                              |
| `make kit`      | Trae la última versión del kit y te dice qué copiar de lo demás               |
| `make stop`     | Apaga SALE y olvida los datos de prueba de todos tus módulos                  |

`make conforme` revisa la ficha y el ícono como SALE, menos lo que solo ve el registro: que el `id` y el nombre estén libres y que tu dirección sea https en internet. En `make dev` tu módulo sale como verificado y hecho por SALE; en SALE de verdad empieza "No verificado" y con tu nombre.

Cada módulo tiene su propia base, pero SALE atiende a uno a la vez: al último en el que corriste `make dev`. Antes, detén el `make run` del otro; si se te olvida, `make` te avisa.

## Siempre al día

Cada día, la acción **actualizar** de tu repositorio busca una versión nueva del kit, que trae también la de SALE con la que corren tus pruebas (`kit/sale-dev.env`). Si tus pruebas pasan, la guarda en `main`. Si no pasan, no cambia nada y GitHub te avisa.

En un repositorio público, GitHub apaga la acción tras 60 días sin cambios. `make dev` te avisa cuando tu SALE tiene más de 30 días: vuelve a encenderla en la pestaña **Actions**, en **actualizar**, con **Enable workflow**.

El kit no toca tus archivos. Lo que cambia en ellos (el `Makefile`, `e2e/sale.ts`, `CLAUDE.md`…) y cómo seguir si tus pruebas dejan de pasar está en [kit/CAMBIOS.md](kit/CAMBIOS.md). `make kit` te muestra lo nuevo, y la acción lo escribe en su commit.

> [!IMPORTANT]
> Por eso **no edites `kit/`**: se reemplaza completo.

## Para publicarlo

1. Que pasen `make check`, `make test`, `make e2e` y `make audit`.
2. Prepara dónde publicarlo: el `Dockerfile`, con https y PostgreSQL 18 o más nuevo. Antes de cada versión corre `/server migrate`.
3. Completa la ficha para que los comercios te encuentren: un `icon.png` cuadrado (de 128 a 512 px, hasta 256 KB), tu página (`website`), hasta 10 palabras con las que te buscarían (`keywords`) y los giros para los que sirves (`business_types`; sin ninguno, sirves a cualquier negocio).
4. Pide una **llave de registro** a [sale@crucerlabs.com](mailto:sale@crucerlabs.com). Sirve para un módulo, una vez, y vence a los 30 días. Dile también cuál es tu negocio en SALE: es el que podrá probarlo.
5. Publícalo con las direcciones de SALE de [kit/produccion.env](kit/produccion.env), tu `MODULE_DATABASE_URL` y `SALE_MODULE_SECRET`. En este último pon por ahora un secreto provisional tuyo (`whsec_` y base64, por ejemplo `echo "whsec_$(openssl rand -base64 32)"`). No uses el de `dev/env.sh`: es público y cualquiera podría mandarte pagos falsos.
6. Corre `make registro DIRECCION=<la de tu módulo>` y pega la llave: te contesta el **secreto** una sola vez.
7. Cambia el provisional por ese secreto en `SALE_MODULE_SECRET` de tu servidor. **Nunca lo pongas en el repositorio.**

Si tu PostgreSQL también guarda otras bases, dale a tu módulo su propio usuario, con permisos solo sobre la suya. En Cloud SQL, el que crea `gcloud sql users create` tiene permisos sobre todas: crea el tuyo con SQL.

En Git Bash, `gcloud` recibe `/server` como `C:/Program Files/Git/server`: empieza ese comando con `MSYS2_ARG_CONV_EXCL="/server"` y escribe `/server` aparte, no pegado a `=` (con `MSYS_NO_PATHCONV=1`, `gcloud` deja de funcionar).

Si un comando es largo, guarda sus partes en variables cortas (`MODULO=…`) antes de pegarlo: una línea larga se puede partir al pegarla.

Entra como **No verificado**: lo ven tu negocio y los que SALE le asigne a tu cuenta de creador. Cuando SALE revisa el código, los datos que guarda y los servicios que usa, lo verifica y lo ven todos. Solo aprueba módulos que cumplen [lo que permite la ley](kit/contract/legal.md). Si SALE quita un negocio de tu lista, se le apaga y deja de mandarte sus eventos.

Si después cambias la ficha (nombre, ícono, pantallas, eventos o lo que pides), publícala y pide a SALE que la apruebe, al mismo correo: hasta entonces usa la que ya tiene. Desde que lo pides hasta que la aplica, no la vuelvas a publicar, y no quites ni muevas rutas. Si cambias de dirección o se filtra tu secreto, también se lo pides por ahí. **Nunca mandes una llave ni un secreto** por correo, en un issue ni en el chat. Todo esto, en [Cambiar la ficha](kit/contract/README.md#cambiar-la-ficha).

> [!NOTE]
> Por ahora las llaves son solo por invitación.

## Licencia

El código es [MIT](LICENSE). El nombre, el logo y las ilustraciones de SALE no están incluidos (tampoco las imágenes de `.github/readme/`: bórralas en tu módulo y usa `README.modulo.md`), y SALE compilado (`ghcr.io/sale-mx/sale-dev`) es solo para desarrollar y probar módulos.

Claude, su logo y su mascota son marcas de Anthropic. SALE no está afiliado a Anthropic ni cuenta con su respaldo.
