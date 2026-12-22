# Changelog

Formato basado en [Keep a Changelog](https://keepachangelog.com/es-ES/1.1.0/)
y versionado [SemVer](https://semver.org/lang/es/). Las fechas son ISO 8601.

## [0.2.0] — 2026-12-21

Certificación de producción (Bloques A–E). Informe completo en
`audit-docs/06-CERTIFICACION-FINAL.md`.

### Añadido

- **Bloque A — hardening de producción**: autenticación real con argon2id
  (PHC) y sesiones firmadas HMAC-SHA256 en cookie HttpOnly; CSRF
  sincronizador; bloqueo anti fuerza bruta; TLS local autofirmado
  (`-tls-auto`) con HSTS; respaldo cifrado AES-256-GCM con KDF argon2id
  (formato BLZ2, lectura retrocompatible BLZ1).
- **Bloque B — MINFP y AFT**: catálogo oficial MINFP RES-494/16
  versionado y firmado (Ed25519); Activos Fijos Tangibles con altas,
  traslados, bajas y depreciación mensual enlazada al cierre (INV-AFT).
- **Bloque C — Inventarios**: Kardex de solo anexión a costo promedio
  ponderado con aritmética int64 exacta; INV-STOCK prohíbe saldos
  negativos; ajustes con aprobación de dos personas.
- **Bloque D — Nómina cubana y Ley 149/2022**: catálogo firmado de
  conceptos, tasas de aportes con vigencia por período, contabilización
  por centro de costo, datos personales cifrados (AES-256-GCM) y
  enmascaramiento por rol con bitácora de exportaciones.
- Migraciones 0005 (inventario) y 0006 (nómina) con 0 TABLE SCAN.
- 48 escenarios Gherkin nuevos (11 features en total): 60 pruebas Go.
- Suite E2E ampliada a 76 pruebas con axe-core (WCAG 2.2 AA) en
  escritorio y móvil 390 px, 4 roles.
- Sitio público estático (`docs/`) publicable en GitHub Pages y Netlify.

### Corregido

- Limpieza de 5 hallazgos de golangci-lint (3 `errcheck` de `rand.Read`
  y 1 `staticcheck` S1005, más el chequeo en dominio) — batería en 0 avisos.

## [0.1.0-mvp] — 2026-12-18

Primera certificación (MVP contable + comercial).

### Añadido

- Núcleo contable hexagonal en Go: libro de solo anexión, comprobantes
  con numeración consecutiva, contrapartidas, mayor e informes.
- Flujo comercial completo: facturas de venta/compra en CUP/USD/MLC,
  cobros y pagos parciales/totales, cartera con bandas de antigüedad.
- Ciclo contable: cierre guiado con checklist, estados NCIF,
  reapertura autorizada.
- Sincronización store-and-forward con paquetes firmados Ed25519.
- SPA sin dependencias servida por el binario (`go:embed`).
- Batería inicial: 24 pruebas Go + 30 E2E Playwright.
