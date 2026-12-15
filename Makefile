SHELL := bash
READ_ID := sed -n 's/.*"id": *"\([a-z]*\)".*/\1/p'
export MODULE_ID := $(shell $(READ_ID) sale.module.json)
COMPOSE := docker compose -f dev/compose.yaml
ENV := . dev/env.sh &&
PLANTILLA := https://github.com/sale-mx/sale-modulo
SALE ?= $(shell sed -n 's/^SALE_CORE_URL=//p' kit/produccion.env)
# El SALE con el que se probó el kit. Para probar otro: SALE_DEV_IMAGE=ghcr.io/sale-mx/sale-dev:latest make dev
export SALE_DEV_IMAGE ?= $(shell sed -n 's/^SALE_DEV_IMAGE=//p' kit/sale-dev.env)
# Sin compilador de C (lo común en Windows), Go apaga cgo y -race no corre.
RACE = $(if $(filter 1,$(shell go env CGO_ENABLED)),-race)
SKILLS := sale-viabilidad dev-spec dev-feature dev-review dev-debug dev-pr dev-address-pr-feedback dev-sync-skills

.PHONY: publicar secreto llave dev sale vigente base puerto run check test e2e capturas conforme audit registro alta logs kit contrato stop

dev: sale run ## Levanta todo. Tablero: http://localhost:8780

sale: # SALE compilado y la base, sin el módulo
	@$(COMPOSE) pull --quiet || echo "No se pudo actualizar SALE: sigo con el que ya está descargado."
	@$(COMPOSE) up -d
	@$(MAKE) --no-print-directory vigente
	@echo "Tablero de SALE: http://localhost:8780"

vigente: # Avisa si el SALE del kit tiene más de 30 días: la acción actualizar pudo haberse apagado
	@creado=$$(docker image inspect --format '{{.Created}}' "$(SALE_DEV_IMAGE)" 2>/dev/null | cut -c1-10); \
		limite=$$(date -u -v-30d +%F 2>/dev/null || date -u -d '30 days ago' +%F); \
		test -z "$$creado" -o "$$creado" \> "$$limite" || echo "Tu SALE de desarrollo es del $$creado. Si hay uno más nuevo, make kit lo trae; si la acción actualizar no lo trajo, revisa en la pestaña Actions de GitHub que siga encendida: en un repositorio público, GitHub la apaga tras 60 días sin cambios." >&2

base: # La base de este módulo, aparte de la de tus otros módulos
	@$(COMPOSE) up -d --wait postgres
	@$(COMPOSE) exec -T postgres psql -U modulo -tAc "SELECT 1 FROM pg_database WHERE datname = 'modulo_$(MODULE_ID)'" | grep -q 1 || \
		$(COMPOSE) exec -T postgres createdb -U modulo modulo_$(MODULE_ID)

puerto: # Que el 8782 esté libre o sea de este módulo
	@curl -s -o /dev/null http://localhost:8782/ || exit 0; \
		otro=$$(curl -sf http://localhost:8782/sale.module.json | $(READ_ID)); \
		test "$$otro" = "$(MODULE_ID)" || { echo "El puerto 8782 lo usa otro programa$${otro:+, el módulo $$otro}: detenlo (un make run, con Ctrl+C) y vuelve a intentar." >&2; exit 1; }

run: base puerto # Solo el módulo. Ctrl+C y otra vez para ver tus cambios
	@$(ENV) go run ./cmd/server migrate && go run ./cmd/server

check: ## Formato y errores comunes
	@test -z "$$(gofmt -l .)" || { gofmt -l .; exit 1; }
	go vet ./...
	cd e2e && pnpm check

test: base ## Pruebas del servidor
	$(ENV) go test $(RACE) ./...

conforme: ## Revisa por red que cumplas el contrato. Necesita make dev corriendo
	@MSYS2_ARG_CONV_EXCL=/saledev $(COMPOSE) exec -T sale /saledev conforme

e2e: sale puerto ## Paga en un navegador, con el banco simulado
	cd e2e && pnpm test

capturas: sale puerto ## Toma en capturas/ tus pantallas para el README
	cd e2e && CAPTURAS=1 pnpm test capturas.spec.ts

audit: ## Vulnerabilidades conocidas en dependencias
	go run golang.org/x/vuln/cmd/govulncheck@v1.11.0 ./...
	cd e2e && pnpm audit

publicar: ## Publica en Google Cloud (Cloud Run y Cloud SQL) con infra/produccion.env. La primera vez lo crea todo
	infra/publicar.sh

secreto: ## Guarda en Google Cloud el secreto que te contestó make registro
	infra/publicar.sh secreto

llave: ## Guarda en Google Cloud tu llave de la API de Anthropic, con la que el módulo contesta
	infra/publicar.sh llave

registro: ## Registra tu módulo publicado: make registro DIRECCION=<la de tu módulo>
	@test -n "$(SALE)" -a -n "$(DIRECCION)" || { echo "Uso: make registro DIRECCION=https://tu-modulo.mx"; exit 1; }
	@read -rsp "Llave que te dio SALE: " llave && echo && \
		curl -sS --fail-with-body --json "{\"key\":\"$$llave\",\"address\":\"$(DIRECCION)\"}" "$(SALE)/modules/v1/registrations" && echo && \
		echo "Guarda el secreto en tu servidor como SALE_MODULE_SECRET: no se vuelve a ver."

alta: # Nombre anterior de registro; se quitará
	@echo "make alta ahora se llama make registro." >&2
	@$(MAKE) --no-print-directory registro

kit: ## Trae la última versión de kit/ y de sus skills. Lo tuyo no se toca: qué copiar, en kit/CAMBIOS.md
	git fetch --quiet --depth 1 $(PLANTILLA) main
	@nuevo=$$(git show FETCH_HEAD:kit/CAMBIOS.md | diff <(cat kit/CAMBIOS.md 2>/dev/null) - | sed -n 's/^> //p'); \
		test -z "$$nuevo" || printf 'Lo nuevo de la plantilla (kit/CAMBIOS.md):\n%s\n' "$$nuevo"
	git restore --source=FETCH_HEAD -- kit $(SKILLS:%=.claude/skills/%)

contrato: # Solo en la plantilla oficial: el SALE compilado más nuevo, su versión en kit/sale-dev.env y su contrato
	docker pull --quiet ghcr.io/sale-mx/sale-dev:latest
	imagen=$$(docker image inspect --format '{{index .RepoDigests 0}}' ghcr.io/sale-mx/sale-dev:latest) && \
		container=$$(docker create "$$imagen") && \
		{ docker cp --quiet "$$container:/contract/." kit/contract; copiado=$$?; docker rm --volumes "$$container" >/dev/null; test $$copiado = 0; } && \
		sed -i.bak "s|^SALE_DEV_IMAGE=.*|SALE_DEV_IMAGE=$$imagen|" kit/sale-dev.env && rm kit/sale-dev.env.bak

logs: ## Lo que dice SALE
	$(COMPOSE) logs sale

stop: ## Apaga SALE y olvida los datos de prueba de todos tus módulos
	$(COMPOSE) down -v
