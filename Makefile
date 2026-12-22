# Balanza · Makefile — la batería completa en objetivos cortos.
# Cada objetivo replica EXACTAMENTE el comando certificado (regla 5 del
# proyecto: nada de atajos que cambien banderas o aíslen la caché).

GO      ?= go
BINARY  ?= balanza
VERSION ?= $(shell grep -m1 'const version' main.go | grep -oE '[0-9]+\.[0-9]+\.[0-9]+')

.PHONY: ayuda test lint vuln vet build correr e2e capturas sitio limpiar

ayuda: ## Muestra los objetivos disponibles
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | \
		awk 'BEGIN {FS = ":.*?## "}; {printf "  \033[36m%-10s\033[0m %s\n", $$1, $$2}'

test: ## Pruebas Go sin caché (60: BDD + seguridad + EQP)
	$(GO) test ./... -count=1

vet: ## Análisis estático estándar
	$(GO) vet ./...

lint: ## golangci-lint — 0 avisos obligatorios
	golangci-lint run

vuln: ## govulncheck — 0 vulnerabilidades
	govulncheck ./...

build: ## Binario único de producción (~12 MB)
	$(GO) build -trimpath -ldflags "-s -w" -o $(BINARY) .
	@ls -la $(BINARY) | awk '{print "·", $$5, "bytes →", $$9}'

correr: build ## Compila y arranca con el escenario demo (ernesto / Balanza*2026)
	./$(BINARY) -resembrar

e2e: ## Suite E2E Playwright + axe-core (76 pruebas; autogestiona el Core)
	$(GO) build -trimpath -ldflags "-s -w" -o $(BINARY) .
	node scripts/e2e.js

capturas: build ## Renueva las capturas del sitio (docs/img/)
	node scripts/capturas.js

certificacion: vet lint test vuln build e2e ## TODO: la batería completa en orden
	@echo "═══ Certificación local completa en verde ═══"

limpiar: ## Elimina binario, datos de prueba y caché de Go
	rm -f $(BINARY)
	rm -rf datos
	$(GO) clean -cache
