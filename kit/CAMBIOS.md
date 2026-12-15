# Cambios de la plantilla

`make kit` y la acción **actualizar** reemplazan `kit/` y las skills. Lo demás es tuyo y no se toca: aquí está qué copiar de la [plantilla](https://github.com/sale-mx/sale-modulo) a tu módulo. Lo más nuevo va arriba.

## 15 de diciembre de 2026: SALE de desarrollo fijo y ayudantes en el kit

- `e2e/sale.ts`: cambia todo su contenido por esta línea. Los ayudantes ahora están en `kit/e2e/sale.ts` y llegan con el kit, junto con la versión de SALE con la que se probaron:
  `export * from "../kit/e2e/sale";`
- `e2e/tsconfig.check.json`: cópialo, y en `e2e/package.json` cambia el script `check` por `biome check .. && tsc --noEmit -p tsconfig.check.json`. Así `make check` revisa también los ayudantes del kit.
- `Makefile`: cópialo. Usa el SALE de `kit/sale-dev.env` en lugar del más nuevo, así pasa lo mismo en tu computadora y en GitHub. Si ese SALE tiene más de 30 días, `make dev` te avisa. Para probar otro: `SALE_DEV_IMAGE=ghcr.io/sale-mx/sale-dev:latest make dev`.
- `CLAUDE.md`: en el Mapa, copia las filas de `kit/sale-dev.env` y `kit/e2e/sale.ts`.
- La acción **actualizar** es la que trae cada SALE nuevo. En un repositorio público, GitHub la apaga tras 60 días sin cambios: vuelve a encenderla en la pestaña **Actions**, en **actualizar**, con **Enable workflow**.

## 15 de diciembre de 2026: Windows, una base por módulo y capturas

- `.github/workflows/actualizar.yml`: cópialo. El commit diario trae lo nuevo de este archivo.
- `.dockerignore`: agrega `capturas`.
- `.gitattributes`: cópialo y vuelve a clonar tu repositorio en Windows. Deja los archivos con finales de línea LF; sin él, `make check` falla.
- `.gitignore`: copia las líneas `!/CLAUDE.md` y `!/.claude/`, para que estas instrucciones lleguen a tu repositorio aunque tu Git las ignore en todos lados.
- `Makefile` y `dev/env.sh`: cópialos y vuelve a poner lo que hayas cambiado. Cada módulo usa su propia base (`modulo_<id>`), así que la primera vez empieza vacía. `make test` usa `-race` solo si hay compilador de C, `make conforme` funciona en Git Bash y hay `make capturas`.
- `e2e/sale.ts`: cópialo. `openMerchantScreen` y `openTeamScreen` ya sirven para módulos sin pantalla `customer`.
- `e2e/playwright.config.ts` y `e2e/capturas.spec.ts`: cópialos y cambia en `capturas.spec.ts` lo que siembra y qué pantallas toma.
- `README.modulo.md`: un README para tu módulo, sin las imágenes de SALE. Úsalo en lugar de `README.md` y borra `.github/readme/`.
- `CLAUDE.md`: copia de la plantilla los párrafos sobre Propina y `README.modulo.md`, el de publicar (ahora apunta a la plantilla, porque tu README ya no lo trae), la línea de los comandos cortos y la última frase de "No edites `kit/`". En `.claude/skills/_shared/project-profile.md`, la fila de `make capturas`.
- En el kit: `ReadJSONUpTo` lee cuerpos de más de 16 KiB, como una lista que se importa.

## 15 de diciembre de 2026: cada pantalla con su pase

- `Propose(ctx, p)` ya no existe: es `ProposeFrom(ctx, sale.CustomerScreen, p)` en las rutas de quien paga y `ProposeFrom(ctx, sale.TeamScreen, p)` en las del equipo. Cada ruta revisa su pase con `AsCustomer`, `AsTeam` o `AsMerchant`.
- El pase ya no está en `location.hash`: `ui/sale.js` lo quita al cargar. Llama a tu servidor con `call`, que también manda una foto (`Blob`) tal cual.
- `CLAUDE.md`: copia la regla "Cada pantalla, lo suyo". `e2e/sale.ts`: copia `openTeamScreen`.

## 14 de diciembre de 2026: ícono, registro y pantallas de cualquier ancho

- `icon.png`, `manifest.go` y `cmd/server/main.go`: el ícono se publica en `GET /icon.png`. En `sale.module.json`: `icon`, `website`, `keywords` y `business_types`.
- `Makefile`: `make registro` (antes `make alta`) y `SALE` leído de `kit/produccion.env`.
- `e2e/sale.ts`: `expectFits` y la espera a que SALE dé de alta el módulo.
- En el kit, `ui/sale.css` deja textos y campos en una columna de hasta 480 px. **Revisa tus pantallas:** si alguna debe usar todo el ancho, pon `class="full"` en su `body`.
- `CLAUDE.md` y `.claude/skills/_shared/project-profile.md`: compara con los de la plantilla y trae lo que te sirva.
