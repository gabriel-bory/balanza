# Changelog

Formato basado en [Keep a Changelog](https://keepachangelog.com/es-ES/1.1.0/)
y versionado [SemVer](https://semver.org/lang/es/). Las fechas son ISO 8601.

## [0.2.2] — 2026-12-23

Rediseño visual «capa Vidrio» (glassmorphism + imagen de fondo) y demo
pública con el flujo de trabajo completo guiado.

### Añadido

- **Escena de acceso con glassmorphism**: login y cambio de clave ocupan
  pantalla completa sobre una imagen de fondo propia (orbes de luz, veladura
  petróleo, tarjeta de vidrio esmerilado con `backdrop-filter`, borde
  luminoso y destello especular; respaldo opaco `@supports` para navegadores
  sin desenfoque). Botón de mostrar/ocultar la clave con `aria-pressed`,
  pistas de credenciales y `prefers-reduced-motion` respetado.
- **Demo con ocho vistas y flujo guiado**: Comprobantes (libro diario
  explorable con movimientos y sello), Facturas y cartera (matriz de
  antigüedad, documento imprimible con líneas y cobros, filtro por tipo),
  Informes (pestañas: sumas y saldos, estado de resultados, balance general,
  flujo de caja) y Cierre (stepper de cinco pasos, pendientes reales y
  bitácora encadenada). **Flujo de trabajo guiado**: botón flotante con anillo
  de progreso y ocho tareas que se marcan solas al visitar cada vista
  (celebración al completar el ciclo contable).
- Capturas nuevas en `docs/img/` (comprobantes, facturas, informes, tareas,
  login de vidrio) y galería del sitio ampliada.

### Cambiado

- Sistema de diseño v0.2.2 en `web/estilos.css` (la demo hereda la copia
  exacta): sidebar con gradiente y píldora activa, barra superior de vidrio
  claro, botones con gradiente y elevación, tarjetas con línea de luz y barra
  de acento en KPIs, toasts de vidrio oscuro, scrollbars discretos, rejillas
  KPI sin huecos (`kpis-3`/`kpis-4`) y transiciones unificadas.
- `login-nota` y `login-error` dejan de ser globales claros: dentro de la
  tarjeta de vidrio son blancos, en las vistas claras conservan la tinta
  (corrige texto invisible sobre blanco).
- Utilidad `.sr-only` (captions accesibles sin píxeles) y etiquetas de
  detalle en bloque (sin choques etiqueta/valor).
- E2E de la demo ampliada a 40 pruebas: escena de vidrio, ojo de la clave,
  detalle de comprobantes, documento de factura, filtros, pestañas de
  informes, cierre, flujo guiado 8/8, móvil 390 px y axe-core en tres
  contextos (0 graves).

### Corregido

- El foco del botón «Cerrar» arrastraba el scroll del panel de tareas al
  fondo al abrirlo (ahora `preventScroll` + foco en la cabecera).
- `.btn-tareas[hidden]`: el `display` del FAB ya no anula el atributo
  `hidden` (aparecía sobre el login).
- Enrutador de la SPA: `$$("#nav a")` (regresión del selector singular que
  impedía montar cualquier vista).

## [0.2.1] — 2026-12-22

Cuenta de administración del escenario y demo pública interactiva.

### Añadido

- Cuenta `admin` (Administrador) sembrada con la clave documentada
  `Admin1234!`: entra sin paso de cambio obligatorio para operar la
  demostración de un solo paso; los 6 usuarios por rol conservan el
  cambio obligatorio (Bloque A.1). Nuevo método de siembra
  `EstablecerClaveDemo` (puertos + sqlite) que fija el hash sin la
  bandera `debe_cambiar_clave`.
- **Demo interactiva estática** en `docs/demo/` (GitHub Pages y
  Netlify): réplica fiel de la UI real — misma hoja de estilos, mismos
  componentes — alimentada por una **instantánea real de la API**
  (panel, Kardex a costo promedio, nómina con enmascaramiento por rol
  Ley 149/2022, AFT). Autenticación local `admin` / `Admin1234!`,
  WCAG 2.2 AA (axe-core 0 graves, incl. scrollable-region-focusable),
  390 px sin desbordamiento y cero errores de consola (14 pruebas E2E
  propias en `scripts/probar_demo.js`).
- CSP del sitio público: `script-src 'self'` (únicos scripts: los del
  demo, mismo origen; sigue sin CDN, sin inline y sin redes externas).

### Cambiado

- README: tabla de credenciales del escenario y enlace a la demo;
  SECURITY.md: política de credenciales de demostración.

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
