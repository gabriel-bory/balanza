# Balanza — contabilidad offline-first para MIPYMES cubanas

[![Estado CI](https://github.com/gabriel-bory/balanza/actions/workflows/ci.yml/badge.svg)](https://github.com/gabriel-bory/balanza/actions/workflows/ci.yml)
[![Release](https://img.shields.io/github/v/release/gabriel-bory/balanza?label=release)](https://github.com/gabriel-bory/balanza/releases)
[![Go](https://img.shields.io/badge/Go-1.26-0A463F?logo=go)](https://go.dev/)
[![Licencia](https://img.shields.io/badge/licencia-copyright%20%C2%A9%202026%20Gabriel%20Bory-4E5D59)](LICENSE)

🌐 **Sitio del proyecto:** <https://gabriel-bory.github.io/balanza/> · 📦 **Binarios:** [Releases](https://github.com/gabriel-bory/balanza/releases)

Implementación ejecutable de la suite de documentación D0–D5: el núcleo
contable de **Balanza**, sucesor de VERSAT, con el flujo comercial completo
(facturación → contabilidad → finanzas → cierre) **+ v0.2.0 de producción**:

- **Bloque A — hardening**: autenticación real (argon2id + sesiones firmadas +
  CSRF sincronizador + TLS local) y respaldo cifrado (AES-256-GCM, KDF
  argon2id, formato BLZ2 retrocompatible con v0.1.0).
- **Bloque B — catálogo oficial MINFP RES-494/16** versionado y firmado +
  **Activos Fijos Tangibles** (altas/traslados/bajas con depreciación
  enlazada al cierre).
- **Bloque C — inventarios**: Kardex de solo anexión a **costo promedio
  ponderado** (aritmética int64 exacta) con INV-STOCK (prohibido el saldo
  negativo) y ajustes con aprobación de dos personas.
- **Bloque D — nómina cubana**: catálogo firmado de conceptos, tasas de
  aportes con vigencia y **Ley 149/2022**: datos personales cifrados
  (AES-256-GCM) y enmascarados por rol (principio del mínimo necesario).

Auditoría técnica integral: **golangci-lint 0 avisos · govulncheck 0
vulnerabilidades · 60 pruebas Go + 76 E2E en verde · axe-core 0 violaciones
WCAG 2.2 AA graves · EXPLAIN QUERY PLAN 0 TABLE SCAN**. Certificación
completa en `audit-docs/`.

## Stack (congelado en D3, matrices ponderadas)

| Decisión | Elección | ADR |
| --- | --- | --- |
| Estilo | Monolito modular | ADR-001 (4,65) |
| Lenguaje/Core | **Go, binario único** | Matriz D3-4 (4,65) |
| Base de datos | **SQLite en modo WAL** | ADR-003 (4,80) |
| UI | Navegador del sistema, servida por el Core (SPA sin dependencias) | ADR-002 |
| Libro | Solo anexión; corrección por contrapartida | ADR-004 |
| Sync | Paquetes firmados Ed25519 store-and-forward | ADR-005 |
| Catálogos | Versionados y firmados (PUC-2026.2-demo + MINFP RES-494-16) | ADR-006 |
| Núcleo | Arquitectura hexagonal | ADR-008 |
| Saldos | Proyecciones CQRS-lite recalculables | ADR-009 |
| Esquema | Migraciones embebidas idempotentes (**0001–0006**) | ADR-010 |
| Seguridad | argon2id (PHC) · sesiones HMAC-SHA256 HttpOnly · CSRF sincronizador · TLS autofirmado | Bloque A |

## La interfaz en 30 segundos

| Panel | Comprobante en vivo |
| --- | --- |
| ![Panel de control](docs/img/panel.png) | ![Editor de comprobantes con cuadre en vivo](docs/img/nuevo.png) |

| Kardex valorizado | Nómina con máscaras (Ley 149/2022) |
| --- | --- |
| ![Inventario a costo promedio](docs/img/inventario.png) | ![Nómina enmascarada por rol](docs/img/nomina.png) |

Móvil a 390 px con drawer de navegación: [`docs/img/movil.png`](docs/img/movil.png).
Galería completa en el [sitio del proyecto](https://gabriel-bory.github.io/balanza/).

## Requisitos y ejecución

- **Go 1.26+** (toolchain probada: go1.26.12, sin CGO).
- Para los E2E: **Node.js 18+**. `npm i` instala Playwright y axe-core; `npx playwright install` descarga el navegador la primera vez.

```bash
go run .                          # UI y API en http://localhost:3000
                                   # login: admin / Admin1234! (sin cambio obligatorio)
                                   # o cualquiera por rol: ernesto, dania, alejandro,
                                   # marisol, rrhh, gerente — clave inicial Balanza*2026
                                   # con cambio obligatorio en el primer inicio
go run . -tls-auto                # HTTPS con certificado autofirmado local (+HSTS)
go run . -resembrar               # restablece el escenario demo

go test ./... -count=1            # 60 pruebas: BDD + seguridad + AFT + inventario + nómina + EQP
golangci-lint run                 # 0 avisos
govulncheck ./...                 # 0 vulnerabilidades
go vet ./...

go build -trimpath -ldflags "-s -w" -o balanza .   # binario único (~12 MB, cero dependencias)

npm i                             # una sola vez (solo para E2E)
node scripts/e2e.js                # 76 E2E + axe-core (autogestiona el Core y sus datos)
```

El binario compilado nunca se versiona: `go build` lo genera en un paso y
`git push` no lo sube (ver `.gitignore`).

### Credenciales y demo en línea

| Cuenta | Clave | Comportamiento |
| --- | --- | --- |
| `admin` (Administrador) | `Admin1234!` | entra directo, sin cambio obligatorio |
| `ernesto` · `dania` · `alejandro` · `marisol` · `rrhh` · `gerente` | `Balanza*2026` | cambio obligatorio en el primer inicio (Bloque A.1) |

Además del binario local hay una **demo interactiva en línea**
(`https://gabriel-bory.github.io/balanza/demo/`, también publicada por
Netlify): réplica fiel de esta misma UI con una **instantánea real de la
API** — panel, libro diario explorable, facturas y cartera con documento,
informes financieros en pestañas, Kardex, nómina con enmascaramiento por
rol, AFT y cierre — tomada del binario v0.2.2, más un **flujo de trabajo
guiado** de ocho tareas que recorre el ciclo contable completo. La
autenticación del demo acepta `admin` / `Admin1234!`.
En una instalación real cambie ambas claves en el primer uso (SECURITY.md).

El escenario sembrado es la empresa piloto **Cafetería El Faro**: ejercicio
2026, enero–noviembre cerrados (con depreciación mensual), diciembre abierto
con 3 pendientes de cierre, comprobantes en CUP/USD/MLC, una contrapartida de
ejemplo y bitácora encadenada completa. Además, el **flujo comercial
completo**: facturas de venta (A01-2026) y compra (C01-2026) con numeración
consecutiva, cobros y pagos parciales/totales, una anulada con contrapartida,
cartera en CUP/USD/MLC para las bandas de antigüedad y cuadre exacto facturas
↔ submayores, inventario con Kardex valorizado y nómina de noviembre
contabilizada.

## El flujo completo de negocio

- **Facturación** — nueva factura (venta/compra, crédito/contado,
  CUP/USD/MLC) con **asiento automático previsto en vivo** según el mapa
  contable, numeración consecutiva sin huecos (RN-05) y tasa congelada.
- **Cobros y pagos** — tesorería enlazada a facturas: parciales o totales,
  por caja/banco con medio restringido a la moneda, cada uno con su
  comprobante (INV-COBRO protege el saldo).
- **Contabilidad** — editor de comprobantes con cuadre en vivo y
  validación contra el Core (la misma ruta del registro), borradores,
  contrapartidas, mayor con saldo acumulado y filtro por tercero.
- **Inventarios** — entradas/salidas con costo promedio ponderado en vivo,
  Kardex de solo anexión, ajustes con aprobador distinto y submayor
  valorizado; INV-STOCK impide la salida sin existencia.
- **Nómina** — procesamiento por mes con tasas vigentes al período,
  contabilización (gastos por centro + pasivos por pagar), exportación de
  datos personales con finalidad registrada (Ley 149/2022) y máscaras por
  rol.
- **Finanzas** — antigüedad de saldos por bandas (0-30/31-60/61-90/+90) por
  cliente × moneda con verificación en vivo contra el submayor, posición de
  tesorería por cuenta y moneda, y flujo de efectivo mensual.
- **Ciclo contable** — cierre guiado (checklist → mes → cancelación →
  estados NCIF → congelar), reapertura autorizada, tasas con vigencia,
  sincronización por paquetes firmados, respaldo cifrado y bitácora
  verificable.

## Los 5 endpoints críticos (D4-20)

- `POST /v1/comprobantes` — 422 con INV-* exactos
- `GET /v1/mayor?cuenta=&desde=&hasta=&tercero=` — 400/404 canónicos
- `POST /v1/ejercicios/{id}/cierre` — 409 pendientes, 403 permisos
- `POST /v1/sync/paquetes` — 400 firma inválida, 200 idempotente
- `GET /v1/informes/{nombre}?formato=csv|json` — 404/409

## Seguridad de producción (OWASP · Bloque A)

- **Autenticación real** (`POST /v1/auth/login|logout|cambiar-clave`):
  claves hasheadas con **argon2id PHC** (t=2, m=19 MiB, OWASP), sesiones
  firmadas **HMAC-SHA256** en cookie `HttpOnly; SameSite=Strict`, expiración
  configurable (`-sesion-horas`), cambio obligatorio de clave inicial y
  bloqueo anti-fuerza-bruta (5 intentos → 15 min). La cabecera demo
  `X-Usuario` fue retirada: sin sesión válida no hay identidad.
- **CSRF sincronizador**: las mutaciones exigen `X-Csrf` con el token de la
  sesión, además de la verificación de Origin del blindaje previo.
- **Criptografía de respaldos**: AES-256-GCM con **KDF argon2id** (sal de
  16 B en cabecera, formato BLZ2); lectura retrocompatible de respaldos
  v0.1.0 (BLZ1/SHA-256).
- **Datos personales (Ley 149/2022)**: nombre, NIT e identidad cifrados con
  AES-256-GCM por una clave propia del dato; las API enmascaran por rol y
  toda exportación queda en bitácora con su finalidad.
- **TLS local**: `-tls-auto` genera certificado X.509 autofirmado ECDSA
  P-256 (SAN localhost + hostname + IPs de la LAN, 825 días) en el primer
  arranque; `-tls-cert/-tls-key` para un par propio; HSTS al activar TLS.
- Capa previa conservada: CSP estricta, `nosniff`, frame-deny,
  `Referrer-Policy`, `Permissions-Policy`, Content-Type JSON obligatorio
  (415), rate limiting (429 + Retry-After), respuestas canónicas sin fuga
  de SQL, CSV neutralizado y permisos por rol auditados en bitácora.
  Ver `docs/seguridad.md`.

## Activos fijos y catálogo MINFP (Bloque B)

- **Submayor AFT de solo anexión** (`#activos`): altas (compra contra
  caja/banco o aportación de socios), traslados internos entre centros y
  bajas con acta obligatoria; cada operación escribe libro contable +
  submayor + bitácora en UNA transacción atómica.
- **Depreciación enlazada al cierre**: cuota congelada al alta (valor ÷
  vida útil), inicia el **mes siguiente** al alta, tope al valor original
  (INV-AFT), una línea por activo y comprobante agrupado por el mapa
  contable; idempotente por mes.
- **Bajas**: depreciación acumulada al mes de la baja + pérdida/ganancia +
  rescate; el activo sale de los cálculos futuros con historia íntegra.
- **Catálogo MINFP RES-494/16** (NCIF Sección IV): versionado, firmado y
  con vigencia (`GET /v1/minfp`, `GET /v1/minfp/verificar`); grupos 100
  Activo … 900 Cuentas de Orden con trazabilidad de verificación.

## Accesibilidad y diseño (WCAG 2.2 AA · Nielsen/Norman)

Drawer de navegación en móvil, modal con trampa de foco y cierre por Esc,
foco visible global, contraste ≥ 4.5:1, tablas deslizables con pista
«→ desliza», zebra y encabezados fijos, esqueleto de carga, estados de error
con salidas de rescate, objetivos táctiles ≥ 24 px y etiquetas asociadas.
La vista **Ayuda** contiene el recorrido guiado completo y la auditoría
heurística visible. Ver `docs/pruebas.md`.

## Estructura (hexágono)

```
internal/nucleo/dominio      agregados, invariantes INV-*, sellos, bitácora,
                             facturación, AFT, inventario, nómina
internal/nucleo/puertos      interfaces del almacén (SQLite/PostgreSQL)
internal/nucleo/servicios    registro, contrapartida, informes, cierre, sync,
                             respaldo, facturación/tesorería, AFT, inventario
                             (kardex a costo promedio) y nómina (Ley 149)
internal/adaptadores/sqlite  WAL + migraciones embebidas (0001–0006) + proyecciones
internal/adaptadores/httpapi /v1 + middleware de seguridad + UI embebida
internal/adaptadores/seg     claves Ed25519, sesiones HMAC y cifrador
                             AES-256-GCM de datos personales (Ley 149)
internal/semillas            escenario Cafetería El Faro (contable + comercial)
internal/pruebas             60 pruebas: 20 BDD libro/cierre/sync/respaldo/informes ·
                             15 seguridad API · 8 facturación · 5 AFT ·
                             4 inventario · 6 nómina · 2 EXPLAIN QUERY PLAN
web/                         SPA sin dependencias (offline, cero CDN)
docs/                        arquitectura, ER, flujos, navegación, seguridad,
                             pruebas (diagramas Mermaid) + sitio público
                             estático (index.html · GitHub Pages / Netlify)
audit-docs/                  informe de pruebas ISO 25010 y certificación final
scripts/                     E2E (Playwright + axe-core) y capturas de la UI
.github/workflows/           CI (batería completa en cada push) y Release
                             (binarios linux/windows/macOS en cada tag)
Makefile                     atajos: make test · lint · e2e · build
```

## Documentación

- `docs/arquitectura.md` — hexágono y ciclos de vida (Mermaid)
- `docs/modelo-datos.md` — ER, índices y ciclo de vida de los datos
- `docs/flujos.md` — procesos de negocio de extremo a extremo
- `docs/navegacion.md` — mapa de vistas, estados y permisos por rol
- `docs/seguridad.md` — OWASP: controles, pruebas y límites honestos
- `docs/pruebas.md` — guía de la batería y matriz de auditoría visual
- `audit-docs/` — `05-REPORTE-PRUEBAS-ISO25010.md` y `06-CERTIFICACION-FINAL.md`

La guía completa para probar todo está dentro de la app: vista **Ayuda**.

## Comunidad y licencia

- **[Contribuir](CONTRIBUTING.md)** — las 5 reglas innegociables, la batería
  completa y el flujo de PR.
- **[Seguridad](SECURITY.md)** — cómo reportar hallazgos y qué superficie
  está protegida.
- **[Código de conducta](CODE_OF_CONDUCT.md)** y **[Changelog](CHANGELOG.md)**.
- **[Licencia](LICENSE)** — © 2026 Gabriel Bory. Se puede ver, estudiar,
  compilar y usar; la redistribución y el uso comercial por terceros
  requieren autorización (cambiable a código abierto por el titular).

