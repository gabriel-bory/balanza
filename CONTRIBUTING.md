# Contribuir a Balanza

Gracias por tu interés. Este documento resume las reglas del proyecto:
son pocas, estrictas y están pensadas para que la contabilidad nunca se
rompa. Si algo no queda claro, abre un issue antes de escribir código.

## Reglas innegociables (las 5 del proyecto)

1. **Stack congelado** — Go 1.26 sin CGO, SQLite (modernc), SPA sin
   dependencias (vanilla JS/CSS). Nada de frameworks JS, nada de CDN,
   nada de dependencias nuevas sin discutirlo en un issue primero
   (ver ADR-001…010 en `docs/arquitectura.md`).
2. **Hexágono estricto** — `internal/nucleo/dominio` NO importa SQLite,
   HTTP ni JSON. Todo entra y sale por `internal/nucleo/puertos`.
   Si tu cambio necesita romper esto, es que está mal diseñado.
3. **Invariantes contables** — libro de solo anexión, dinero en
   `dominio.Centavos` (int64, nunca float), bitácora SHA-256 encadenada,
   numeración consecutiva de comprobantes, INV-STOCK (sin saldos
   negativos), INV-AFT (depreciación ≤ valor original).
4. **Cero regresión** — sin `TODO`, sin stubs, sin `interface{}` en el
   dominio, sin `//nolint`. Los errores de adaptador se mapean con
   `mapearError()`. Toda consulta nueva pasa EXPLAIN QUERY PLAN sin
   TABLE SCAN. Accesibilidad WCAG 2.2 AA (390 px sin desbordamiento,
   `tabular-nums` en cifras, axe-core sin violaciones graves).
5. **TDD** — RED → GREEN → REFACTOR. Los escenarios de negocio se
   escriben en Gherkin y viven en `internal/pruebas/`.

## Entorno

- Go 1.26+ (probado con go1.26.12)
- Node.js 18+ (solo para los E2E)

## Batería completa (debe quedar en verde antes de cada PR)

```bash
go vet ./...                        # estático
golangci-lint run                   # 0 avisos (configuración estándar)
go test ./... -count=1              # 60 pruebas, sin caché
govulncheck ./...                   # 0 vulnerabilidades
go build -trimpath -ldflags "-s -w" -o balanza .
npm ci && npx playwright install chromium
node scripts/e2e.js                 # 76 E2E + axe-core
node scripts/capturas.js            # (opcional) renueva docs/img/
```

Atajos: `make test`, `make lint`, `make e2e`, `make build`.

## Flujo de trabajo

1. **Issue primero** para cualquier cosa que no sea un typo: describe
   el caso de negocio y el comportamiento esperado.
2. **Rama** con nombre descriptivo: `fix/kardex-redondeo`,
   `feat/nomina-antiguedad`, `docs/adr-011`.
3. **Commits** en español, imperativo, con prefijo:
   `fix:`, `feat:`, `test:`, `docs:`, `refactor:`.
   Ejemplo: `feat: banda 91-120 en antigüedad de saldos`.
4. **PR pequeño y enfocado**; si toca el dominio, incluye el escenario
   Gherkin nuevo y la prueba que lo cubre.
5. **CI en verde** — el workflow reproduce la batería completa;
   el PR no se revisa con CI en rojo.

## Convenciones de código

- **Comentarios en español**, explicando el *por qué* (el *qué* ya lo
  dice el código). Los invariantes se citan por su código (INV-STOCK,
   RN-05…) igual que en la documentación.
- **Nombres** del dominio en español (`Cierre`, `Kardex`, `Nomina`);
  identificadores técnicos estándar (`ctx`, `err`, `tx`).
- **Sin puntos flotantes en dinero**, jamás: enteros en centavos y las
  funciones del dominio para convertir/formatear.

## Reporte de fallos

Abre un issue con: pasos para reproducir, comportamiento esperado,
comportamiento observado, y (si aplica) el fragmento de bitácora
(`#bitacora` en la app). Nunca pegues claves, claves de cifrado ni
datos personales de trabajadores.
