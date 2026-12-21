# Guía de pruebas y auditoría visual

## Batería de pruebas (ISO/IEC 25010)

```bash
# 1) Suite completa Go: 60 pruebas (20 BDD del libro + 15 seguridad API +
#    8 facturación + 5 AFT + 4 inventario + 6 nómina + 2 EXPLAIN QUERY PLAN;
#    cubren los 48 escenarios Gherkin de las 11 features)
go test ./... -count=1

# 2) Linteo (golangci-lint v2.16.0, default: standard → 0 avisos)
golangci-lint run

# 3) Vulnerabilidades de dependencias y stdlib (0 · toolchain go1.26.12)
govulncheck ./...

# 4) E2E con Playwright + axe-core (76 pruebas con 4 roles, 0 fallos,
#    0 violaciones WCAG graves; autogestiona el Core)
node scripts/e2e.js
```

### Cobertura por categoría ISO/IEC 25010

| Categoría | Pruebas | Dónde |
| --- | --- | --- |
| Funcionalidad (exactitud) | **48/48 escenarios Gherkin** de las 11 features D5 | `bdd_test.go`, `facturacion_bdd_test.go`, `aft_bdd_test.go`, `inventario_bdd_test.go`, `nomina_bdd_test.go` |
| Fiabilidad (recuperación) | respaldo cifrado/corrupto, bitácora alterada, sync idempotente | BDD `TestRespaldoCifradoYCorrupto`, `TestSeguridadBitacoraDetectaAlteracion`, `TestSyncCicloCompleto` |
| Seguridad | 15 pruebas OWASP + 76 E2E (anti-XSS, cabeceras, CSRF, límites, Ley 149) | `api_seguridad_test.go`, `scripts/e2e.js` |
| Privacidad (Ley 149/2022) | cifrado AES-256-GCM en reposo, enmascaramiento por rol, exportación con finalidad | `nomina_bdd_test.go` |
| Mantenibilidad | golangci-lint (`default: standard`, 0 avisos) + go vet | CLI del repositorio |
| Portabilidad | binario único Go + SQLite puro (sin CGO) | build matrix implícita |
| Eficiencia | índices verificados con EXPLAIN QUERY PLAN; N+1 eliminados; gzip en respuestas textuales | migración 0003 + `mapaCuentas` + `TestRendimientoCompresionGzip` |
| Usabilidad | auditoría Nielsen/WCAG con matriz ANTES/DESPUÉS + axe-core | matriz de 26 correcciones (abajo) · E2E |

## Matriz de auditoría visual (FASE 4)

Problema detectado (captura ANTES) → heurística/criterio vulnerado → solución
aplicada (verificada en capturas DESPUÉS).

| # | Problema (ANTES) | Criterio | Solución (DESPUÉS) |
| --- | --- | --- | --- |
| 1 | Sidebar de 236 px consume el móvil (390 px): navegación inutilizable | Nielsen 7 · WCAG 2.5.8 | Drawer deslizante con ☰, velo, cierre por Esc y al navegar |
| 2 | Título de vista solapado con selectores en móvil | Nielsen 4 | Barra reordenada: título a fila propia, selects apilados |
| 3 | Tablas cortadas sin pista de desplazamiento | Nielsen 1 · WCAG 1.4.10 | `.tabla-envoltura` + pista «→ desliza» (píldora + degradado que desaparece al final) |
| 4 | Gráficos de barras ilegibles en móvil | WCAG 1.4.4 | Envoltura con scroll horizontal y `min-width` |
| 5 | Código de factura partido en 3 líneas (A01-/2026-/…) | Nielsen 4 | `white-space: nowrap` en `.codigo` |
| 6 | «Ventas y compr…» truncado en selector | Nielsen 6 | Override de `max-width` inline en móvil (campos a ancho completo) |
| 7 | Botones Registrar/Emitir deshabilitados ilegibles y sin motivo visible | Nielsen 5 · WCAG 1.4.3 | Color más oscuro (4:1) + `title` con la razón exacta + estado en vivo junto al botón |
| 8 | Chip «parcial» con contraste 4.2:1 | WCAG 1.4.3 | Paleta AA: textos de chips ≥ 4.5:1 |
| 9 | Modal sin foco inicial, sin trampa de Tab, sin Esc, fondo activo | WCAG 2.1.2/2.4.3 | Foco al primer control, trampa de Tab, Esc cierra, `aria-modal` + fondo `aria-hidden`, foco devuelto |
| 10 | Estado de error minimal («factura no encontrada»), sin salida | Nielsen 9 | Bloque `role=alert` con título, código, ayuda y botones de rescate |
| 11 | Cargando invisible entre vistas | Nielsen 1 | Esqueleto animado + `aria-busy` |
| 12 | «cer/abi» ilegibles en chips de período | Nielsen 6 | Abreviaturas de mes (E F M…) + «abie./cerr./cong.» con tooltip |
| 13 | Gráfico de barras sin valores exactos | Nielsen 1 | `<title>` SVG con cifras al pasar el cursor |
| 14 | KPI de vencidas sin peso de alerta | Nielsen 1 | Tarjeta con borde y valor rojos cuando hay vencidas |
| 15 | «Ultimos comprobantes» siempre vacío (bug API: `p.Ultimos = nil`) | Nielsen 1 | Panel devuelve DTOs; tabla con enlaces y «ver todos» |
| 16 | Anular factura junto a Registrar cobro (destructiva sin separar) | Nielsen 5 | Acción destructiva aislada a la derecha (`btn-destructivo-zona`) |
| 17 | Tablas sin zebra ni encabezado fijo | Nielsen 6 | Zebra + `thead` sticky |
| 18 | Saldo «—» ambiguo en facturas saldadas | Nielsen 6 | «0,00 ✓» explícito |
| 19 | Enlaces «ver/asiento» diminutos sin nombre accesible | WCAG 2.5.8/4.1.2 | Objetivo ≥ 24 px + `aria-label` con la etiqueta del registro |
| 20 | Etiquetas de formulario sin asociar (`label` sin `for`) | WCAG 3.3.2/1.3.1 | Todos los pares label/control asociados por `for`/`id` |
| 21 | Selects de cabecera sin nombre accesible | WCAG 4.1.2 | `<label for=…>` en Usuario y Ejercicio |
| 22 | `aria-label` prohibido en contenedor de toasts | WCAG 4.1.2 | Eliminado (la región viva ya anuncia) |
| 23 | Desbordamiento horizontal móvil (scrollWidth 780) | WCAG 1.4.10 | `min-width: 0` en items de rejilla + rejillas a 1 columna (390 exacto) |
| 24 | Formularios apretados en 2 columnas de 90 px | WCAG 1.4.4 | Una columna bajo 480 px, botones a ancho completo |
| 25 | Objetivos táctiles < 24 px (✕ de borrar línea) | WCAG 2.5.8 | Área mínima en `.enlace` y botones |
| 26 | Botón «Nueva factura» inaccesible desde la lista | Nielsen 7 | Acción «+ Nueva factura» al tope de la vista |

## Capturas

La auditoría visual ANTES/DESPUÉS (42 pantallas por estado: datos poblados,
vacío, filtro sin resultados, error 404, modal de confirmación, desktop y
móvil) se ejecutó con Playwright durante la FASE 4 sobre el escenario
sembrado. La matriz anterior conserva cada problema detectado y su corrección
verificada, y la suite E2E (`scripts/e2e.js`) mantiene la sonda de 390 px
sin desbordamiento en cada vista.
