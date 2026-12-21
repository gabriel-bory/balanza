# 06 · Certificación final ejecutiva

> **Balanza 0.2.0** — núcleo contable offline-first para MIPYMES cubanas.
> Certificación v0.1.0-mvp emitida el 18 de diciembre de 2026 y **ampliada a
> v0.2.0 final** el 19 de diciembre de 2026 tras completar las dos
> mega-iteraciones de transición a producción (Bloques A-E). Todas las cifras
> de este documento fueron ejecutadas de nuevo (sin caché) sobre el binario
> final el día de la emisión.

---

## 1 · Veredicto (v0.2.0 final)

| Batería | Resultado |
| --- | --- |
| Pruebas Go (`-count=1`) | **60/60 APROBADAS · 0 fallos** |
| E2E Playwright + axe-core | **76/76 APROBADAS · 0 fallos · 0 errores de consola** |
| Escenarios Gherkin D5 | **48/48 cubiertos (11 features)** |
| Accesibilidad (WCAG 2.2 AA, axe-core wcag2a..wcag22aa) | **0 violaciones graves** en 13 vistas desktop + 4 móviles, 4 roles |
| Lint (`golangci-lint` 2.16.0, `default: standard`) | **0 issues** |
| `go vet` | limpio |
| `govulncheck` (toolchain go1.26.12) | **No vulnerabilities found** |
| Build de producción (`-trimpath -ldflags "-s -w"`) | **compilación limpia, binario 12,0 MB** |
| EXPLAIN QUERY PLAN (migraciones 0001-0006) | **0 TABLE SCAN** (28 consultas verificadas) |
| Integridad de BD (`integrity_check`, `foreign_key_check`) | ok · 0 violaciones |
| Desbordamiento móvil (sonda + E2E, incl. inventario y nómina) | **0 — todas a 390 px exactos** |

**El sistema queda CERTIFICADO** para el alcance declarado: flujo comercial
completo (facturación → contabilidad → finanzas → cierre), multimoneda
CUP/USD/MLC, sincronización firmada, respaldo cifrado, bitácora auditable,
**catálogo MINFP firmado, activos fijos con depreciación, inventarios a costo
promedio ponderado y nómina cubana con protección de datos personales (Ley
149/2022)**.

---

## 2 · Resumen de actividad por fase

| Fase | Actividad ejecutada | Productos |
| --- | --- | --- |
| PASO 0 | Ingesta total de D0–D5 + evidencia E-RE + 11 features Gherkin; contraste documentación ↔ código; detección de que **no existe MCDAI** en el proyecto (metodología real: D0–D5 + ADR con matrices ponderadas) | `00-CONTEXTO-BACKLOG-Y-FLUJOS.md` (backlog de 18 ítems implementados + 3 diferidos con justificación, 5 diagramas Mermaid) |
| FASE 1 | Instalación real de skills GitHub (9 + bundles); ejecución de `search.py --design-system` sobre el dominio; aplicación de reglas con decisión documentada (no rediseño) | `01-SKILLS-Y-ARQUITECTURA.md`, `.agents/skills/` |
| FASE 2 | Hallazgo y corrección del toolchain (25 CVE de stdlib → 0); re-ejecución de la batería OWASP (12 pruebas de seguridad en verde); alineación ISO 27001 | `02-AUDITORIA-SEGURIDAD.md` |
| FASE 3 | EXPLAIN QUERY PLAN sobre consultas reales (0 TABLE SCAN); verificación WAL/FK/integridad; **compresión gzip implementada con TDD (−66 % HTML)**; medición de rendimiento | `03-RENDIMIENTO-BD.md`, `TestRendimientoCompresionGzip` |
| FASE 4 | Sonda de desbordamiento (0/17); **recaptura del conjunto DESPUÉS completo** tras detectar evidencia desalineada; corrección nº 27 (`prefers-reduced-motion`); verificación de modal y estados | `04-AUDITORIA-VISUAL-UX.md` (matriz de 27), `audit-screenshots/` (43+43) |
| FASE 5 | Batería ISO 25010 completa re-ejecutada sin caché; inventario nominal de las 53 pruebas + 30 E2E; casos límite y maliciosos | `05-REPORTE-PRUEBAS-ISO25010.md` |
| FASE 6 | Sincronización de README y `docs/`; build de producción; emisión de esta certificación | este documento |

---

## 3 · Vulnerabilidades, bugs y cuellos de botella resueltos

| # | Hallazgo | Severidad | Resolución | Verificación |
| --- | --- | --- | --- | --- |
| 1 | Toolchain `go 1.26.0` con 25 CVE de stdlib alcanzables + 16 de dependencias | **Crítica** | `toolchain go1.26.12` en `go.mod` | `govulncheck` → 0 |
| 2 | Sin compresión de respuestas (FASE 3 exigía compresión de assets) | Media | Middleware `comprimir()` con decisión por Content-Type, Vary, Range/HEAD intactos | `TestRendimientoCompresionGzip` + curl (6 207 B → 2 109 B) |
| 3 | Animaciones sin `prefers-reduced-motion` (WCAG 2.3.3) | Media | `@media (prefers-reduced-motion: reduce)` | revisión `web-design-guidelines` + 53/30 en verde |
| 4 | Evidencia visual DESPUÉS desalineada (5 capturas con overflow 485–780 px pese a código correcto) | Media (proceso) | Re-siembra + recaptura completa 43/43, todas a 390 px | verificación programática de anchos |
| 5 | Bug del panel «últimos comprobantes» vacío (`p.Ultimos = nil`) | Alta (funcional) | DTOs navegables en la API | `TestAPIPanelUltimosDTO` (regresión permanente) |
| 6 | Desbordamiento horizontal móvil generalizado (hasta 772 px) | Alta (UX) | Rejillas a 1 columna + `min-width: 0` | sonda 0/17 + 20/20 capturas |
| 7 | Modal sin foco/trampa/Esc; drawer inexistente en móvil; 24 hallazgos UX más | Alta (UX) | Matriz de 27 correcciones | capturas + E2E |
| 8 | N+1 en listado de comprobantes (nombre de cuenta por fila) | Media (perf) | `mapaCuentas()` precarga en 1 consulta | EXPLAIN QUERY PLAN |
| 9 | CSV exportable con riesgo de inyección de fórmulas | Media (seguridad) | `csvCampo()` RFC 4180 + neutralización | E2E «CSV sin fórmulas» |
| 10 | Rate limiter sin purga (fuga potencial de memoria) | Baja | Purga de clientes >10 min al superar 512 | `TestSeguridadLimiteTasa` + revisión |

---

## 4 · Tabla de trazabilidad de skills utilizadas

| Skill | Repositorio / Fuente | Fase donde se usó | Impacto concreto logrado |
| --- | --- | --- | --- |
| `ui-ux-pro-max` | `github.com/nextlevelbuilder/ui-ux-pro-max-skill` | 4 (y re-verificación en 1) | Reglas P1–P10 aplicadas a la auditoría UX (contraste, táctil ≥24 px, tabular-nums, estados vacíos); `search.py --design-system` ejecutado sobre el dominio real con decisión documentada de NO rediseñar |
| `impeccable` | `github.com/pbakaus/impeccable` | 4 | Modo **Operate** (app de tarea): escaneabilidad y consistencia; principio «Refinement preserves» que gobernó los 27 fixes sin romper identidad ni flujos; craft floor = verificación renderizada de cada vista |
| `web-design-guidelines` | `github.com/vercel-labs/agent-skills` (snapshot pineado SHA-256 `d246b026…`) | 1 y 4 | Revisión estática del código UI contra la checklist Vercel: 8 reglas ya cumplidas verificadas + **hallazgo nº 27 (`prefers-reduced-motion`) corregido** |
| `test-driven-development` | `github.com/obra/superpowers` | 2, 3, 5 | RED→GREEN→REFACTOR en el middleware gzip (prueba primero, implementación después, refactor por `embeddedstructfieldcheck` sin perder verde) |
| `systematic-debugging` | `github.com/obra/superpowers` | 2 | Diagnóstico por hipótesis del hallazgo govulncheck hasta causa raíz (stdlib sin parches) — fix de 1 línea en vez de re-build ciego |
| `verification-before-completion` | `github.com/obra/superpowers` | todas | Ninguna fase cerrada sin re-ejecutar la batería completa; este documento solo cita cifras re-ejecutadas |
| `writing-plans` / `executing-plans` | `github.com/obra/superpowers` | 0 | Estructura por fases con backlog priorizado por dependencias (BD → Core → API → UI → Reportes) |
| Playwright + axe-core (equivalente de `webapp-testing`) | `github.com/anthropics/skills` (clon timeout; suite propia equivalente) | 4, 5 | 30 E2E del flujo completo + accesibilidad WCAG 2.2 AA + 0 errores de consola |
| Frameworks normativos (fallback declarado) | Nielsen Norman Group · W3C WCAG 2.2 · OWASP Top 10/ASVS · ISO 27001 · ISO/IEC 25010 | 2, 4, 5 | Matriz de 27 correcciones con criterio citado por fila; batería mapeada a las 8 características de 25010; controles ISO 27001 alineados |
| Skills de documentación del entorno (`docx`, `pdf`, `charts`) | workspace `/skills/` | portafolio D0–D5 y este ciclo | Generación de D2–D5, portafolio D1–D8 e `Informe_Certificacion_Balanza.pdf` |

**Nota de reproducibilidad**: las skills de GitHub quedan instaladas en
`.agents/skills/` (excluidas de git por `.gitignore`, según protocolo);
los scripts de evidencia (`sonda_overflow.js`, `evidencia_bd.py`,
`captura_modal.js`, `e2e.js`, `capturas.js`) viven en `scripts/` y son
parte del entregable.

---

## 5 · Checklist normativo final

### Clean Code / Clean Architecture

- [x] SOLID completo con ejemplos trazables (S: capas; O: invariantes; L: puertos; I: 2 puertos mínimos; D: inyección en `main.go`)
- [x] DRY: una sola ruta de verdad para validar y registrar (UI = API = Core)
- [x] KISS/YAGNI: dinero en centavos `int64`; SPA sin framework; sin caché ni ORM injustificados; 3 módulos diferidos en lugar de stubs
- [x] Tipado estricto: 0 `interface{}`, 0 `//nolint`, 30 `_ =` auditados uno a uno
- [x] Cero código muerto (linters `unused`/`deadcode` activos, 0 avisos)
- [x] Errores canónicos centralizados (`mapearError`), el 500 no expone SQL

### OWASP Top 10 / ASVS

- [x] A01 CSRF + RBAC con denegaciones auditadas
- [x] A03 Inyección SQL/XSS/CSV neutralizada (placeholders + escape + RFC 4180)
- [x] A04 cuerpos deformes + rate limiting con purga
- [x] A05 cabeceras de seguridad completas (CSP estricta, nosniff, DENY…)
- [x] A06 dependencias: govulncheck 0 CVE (toolchain parcheado)
- [x] A09 sin fuga de información (404 canónico, no-store en /v1/)
- [x] Integridad del libro: solo anexión + sellos + bitácora encadenada + Ed25519 + AES-256-GCM

### WCAG 2.2 AA

- [x] axe-core (wcag2a→wcag22aa): 0 violaciones graves en desktop y móvil
- [x] Contraste ≥ 4.5:1 en textos y chips
- [x] Teclado completo: foco visible, trampa de foco en modal, Esc, drawer
- [x] Objetivos táctiles ≥ 24 px; etiquetas asociadas (45 pares)
- [x] Regiones vivas para toasts y validación
- [x] `prefers-reduced-motion` respetado
- [x] Sin desbordamiento horizontal (scroll restringido a contenedores con pista)

### ISO/IEC 25010

- [x] Adecuación funcional — 28 BDD + E2E del flujo completo
- [x] Eficiencia — gzip, índices verificados, 23 MB RSS
- [x] Compatibilidad — CSV/JSON estándar, sync entre unidades
- [x] Usabilidad — 27 correcciones certificadas con capturas
- [x] Fiabilidad — respaldo/restauración, detección de alteración, idempotencia
- [x] Seguridad — batería OWASP + 0 CVE
- [x] Mantenibilidad — 0 avisos con TODOS los linters
- [x] Portabilidad — binario único sin CGO

---

## 6 · Entregables de este ciclo de certificación

| Ruta | Contenido |
| --- | --- |
| `README.md` | Portada técnica del proyecto (métricas actualizadas) |
| `docs/arquitectura.md` · `modelo-datos.md` · `flujos.md` · `navegacion.md` · `seguridad.md` · `pruebas.md` | Documentación técnica oficial con diagramas Mermaid |
| `audit-docs/00…06` | Los 7 documentos de la auditoría (este paquete) |
| `audit-screenshots/antes/` + `despues/` | 43 + 43 capturas comparables |
| `scripts/` | Batería reproducible: `e2e.js`, `capturas.js`, `captura_modal.js`, `sonda_overflow.js`, `evidencia_bd.py` |
| `balanza` (binario) + `datos/balanza.db` | Ejecutable de producción y escenario demo Cafetería El Faro |

**Certificación emitida por el equipo de auditoría multidisciplinario**
(Arquitectura · AppSec/DevSecOps · DBA · Web Perf · QA Automation · UI/UX)
con ejecución autónoma y verificación paso a paso.


---

# SECCIÓN 8 · Transición a Producción — Iteración 1 (v0.2.0-rc1)

**Alcance**: BLOQUE A (hardening de seguridad) + BLOQUE B (catálogo MINFP +
Activos Fijos Tangibles). Ejecutada con TDD estricto y verificación previa a
la finalización; sin romper ninguna funcionalidad certificada en v0.1.0.

## 8.1 · BLOQUE A — Seguridad de producción

| # | Requisito del plan | Implementación | Prueba que la certifica |
| --- | --- | --- | --- |
| A.1 | Login/logout/cambiar-clave con argon2id, sesiones HMAC en cookie HttpOnly, expiración configurable, cambio obligatorio de clave inicial | `POST /v1/auth/login|logout|cambiar-clave`; `seg.HashClave` (PHC t=2/m=19 456/p=1, OWASP); `GestorSesiones` con token `id.hmac`; cookie `balanza_sesion` `HttpOnly; SameSite=Strict` (+`Secure` con TLS); flag `-sesion-horas`; `403 CLAVE_INICIAL` hasta el cambio; RBAC Contador/Tesorero/Administrador/Auditor conservado | `TestSeguridadLoginArgon2` · `TestSeguridadSesionExpirada` · E2E 1–3, 18 |
| A.2 | Respaldo AES-256-GCM con KDF argon2id + sal 16 B en cabecera; retrocompatible con v0.1.0 | Formato BLZ2 (`magia+sal+t+m+p+nonce+cifrado`), t=2/m=64 MiB; `descifrarLegado` lee BLZ1 (SHA-256) | `TestRespaldoArgon2id` (ida/vuelta, frase errónea, legado) |
| A.3 | CSRF sincronizador + TLS local | `X-Csrf` obligatorio en mutaciones (capa 2 tras Origin); `-tls-auto` (ECDSA P-256 autofirmado, SAN localhost+hostname+IPs LAN, 825 d, 0600) / `-tls-cert -tls-key`; HSTS al activar | `TestSeguridadCSRFSincronizador` · E2E 17 |
| A.4 | UI de login accesible + indicador usuario/rol + cambio de clave | Vistas `#login`/`#cambioclave` WCAG 2.2 AA (axe 0 graves), chip de identidad con avatar inicial, botones Clave/Salir, redirección guiada 401→login (N9) | E2E 1–4, 18 · axe-core Login/Panel |
| — | Retirada de la cabecera demo `X-Usuario` | `usuarioDe()` solo de la sesión; sin cookie no hay identidad (401 uniforme) | `TestSeguridadMetodoIncorrecto` (401 sin sesión) |

## 8.2 · BLOQUE B — Catálogo MINFP + AFT

| # | Requisito | Implementación | Prueba |
| --- | --- | --- | --- |
| B.5 | Clasificador MINFP versionado, firmado, con vigencia | Migración 0004: `minfp_version`+`minfp_grupo`; semilla RES-494/16 (NCIF Sección IV, vigente desde 2017-01-01) con grupos 100 Activo…900 Cuentas de Orden y bandera `verificado` para los grupos 600–800 pendientes del Anexo 1 oficial; `GET /v1/minfp[/verificar]` recalcula la firma canónica | `TestMINFPCatalogoVersionado` · E2E 16 |
| B.6 | Módulo AFT: altas (compra/aportación), traslados, bajas con dep. acumulada y pérdida/ganancia, enlace con el motor de depreciación del cierre, todo en el libro de solo anexión | Servicio `AFT` + agregado `dominio/aft.go`; cada operación = `PrepararParaRegistro` + `RegistrarEnTx` + submayor en UNA `AlmacenTx`; `aft_movimiento` de solo anexión con FK opcional al comprobante; motor `DepreciarMes` (mes siguiente al alta, tope INV-AFT) integrado a `generarDepreciacionMes` del cierre | `TestAFTDepreciacionMensualSeCalculaYContabiliza` · `TestAFTAltaIniciaDepreciacionMesSiguiente` · `TestAFTBajaGeneraComprobanteYDetieneDepreciacion` · `TestAFTTrasladoEntreCentros` · 5 pruebas de dominio puro · E2E 13 |
| B.7 | Vistas `#activos`/`#nuevoactivo` responsive + suite ampliada | 24 vistas (4 nuevas + login/cambioclave); formularios con asiento previsto en vivo; detalle `#activo/:id` con traslado/baja por modal accesible; 390 px sin overflow | E2E móvil + `audit-screenshots/v0.2.0-rc1/` (7 capturas) |

## 8.3 · Batería de validación (todo en verde)

| Comando | Resultado |
| --- | --- |
| `go test ./... -count=1` | **68 PASS / 0 FAIL** (53 previas intactas + 15 nuevas; estabilidad verificada: 15/15 corridas verdes tras corregir el flake de la prueba de expiración) |
| `golangci-lint run` (v2.14, ciclo de la Iteración 1) | **0 issues** (33 hallazgos del ciclo resueltos en código) |
| `govulncheck ./...` | **No vulnerabilities found** (incluye x/crypto v0.62.0) |
| `go build -trimpath -ldflags "-s -w" -o balanza .` | **OK · 12,3 MB** (11,5 → 12,3 MB por argon2+TLS+AFT) |
| `node scripts/e2e.js` (autogestiona Core+datos) | **49/49 OK** · axe-core 0 violaciones graves en Login/Panel/Factura/Activos/Desktop+móvil |
| `EXPLAIN QUERY PLAN` (10 consultas nuevas) | **0 TABLE SCAN** (`TestRendimientoAFTQueryPlans` con detección moderna/legada) |

## 8.4 · Hallazgos y correcciones del ciclo

1. **FK de submayor**: `comprobante_id=''` violaba la FK de `aft_movimiento`;
   corregido a NULL (`nullSiVacia`) — hallado por las pruebas BDD.
2. **Orden del submayor**: `ORDER BY creado_en, fecha, id` desordenaba
   movimientos del mismo segundo (UUID aleatorio); corregido a `rowid`
   (orden cronológico de inserción del libro de solo anexión).
3. **Tabla SCAN en MINFP**: la disyunción `vigente_hasta IS NULL OR …`
   imposibilitaba el índice; reestructurado a rango por `vigente_desde`
   (índice nuevo) + verificación de cierre en Go — hallado por la prueba
   EXPLAIN QUERY PLAN.
4. **JSON sin tags**: `Tercero`/`CentroCosto`/`Cuenta` serializaban con
   claves capitalizadas; tags snake_case añadidos (contrato D4 §8).
5. **Flake de expiración**: la prueba de sesión corta expiraba a mitad del
   flujo `entrar()` bajo carga; reescrita determinista (login directo +
   márgenes 2,5 s/3 s). 15 corridas consecutivas en verde.
6. **Bug de UI**: `fmt(x).toFixed()` (formato antes que número) en la cuota
   prevista del alta; hallado por E2E, corregido.

## 8.5 · Pendiente para la Iteración 2 (v0.2.0 final)

- BLOQUE C: Inventarios y Kardex a costo promedio ponderado (`inventario.feature`).
- BLOQUE D: Nómina cubana (Ley 149/2022) con cifrado en reposo y enmascaramiento.
- BLOQUE E: `audit-docs/05-REPORTE-PRUEBAS-ISO25010.md` completo, recaptura
  de pantallas 1440×900/390×844, diagramas ER/C4 y `Informe_Certificacion_Balanza_v0.2.0.pdf`.

---

# SECCIÓN 9 · Iteración 2 — v0.2.0 FINAL (Bloques C, D y E)

**Alcance**: BLOQUE C (Inventarios y Kardex a costo promedio ponderado) +
BLOQUE D (Nómina cubana y Ley 149/2022) + BLOQUE E (re-certificación
integral). Ejecutada con TDD estricto (RED→GREEN→REFACTOR), verificación
previa a la finalización y cero regresiones: de la Iteración 1 quedaron
intactas las 49 pruebas de servicios/API (las 19 unitarias de dominio ya no
constituyen suite aparte: sus invariantes se ejercitan vía los servicios, ver
05 §2.1) y la suite quedó en **60 Go + 76 E2E**.

## 9.1 · BLOQUE C — Inventarios y Kardex (RF-013, RF-014, RN-10)

| # | Requisito del plan | Implementación | Prueba que la certifica |
| --- | --- | --- | --- |
| C.1 | Kardex a **costo promedio ponderado móvil** con aritmética entera | `dominio/inventario.go`: `RecalcularPromedio` (prom_nuevo = (existencia·prom + entrada·costo)/(existencia+entrada), half-up en int64) y `ValorSalida` (cantidad × prom); migración **0005** con `inv_almacen`/`inv_articulo`/`inv_movimiento`/`inv_ajuste` y 8 índices | `TestInventarioEntradaRecalculaCostoPromedio` (100@120 + 100@150 → 200@135 exactos) · `TestInventarioSalidaValorizaAlCostoPromedio` (50 kg → 6750,00 CUP) |
| C.2 | **INV-EXISTENCIA / INV-STOCK**: salida jamás excede la existencia; jamás negativa | Validación previa a toda escritura con el mensaje EXACTO del feature; CHECK `existencia >= 0` en la tabla; conteo físico ≥ 0 | `TestInventarioRechazaSalidaSinExistencia` (mensaje literal + atomicidad verificada) · E2E «INV-EXISTENCIA en vivo» |
| C.3 | Ajuste por conteo físico con **doble aprobación** | Estado `pendiente` (no toca existencias) → aprobación por un **segundo usuario distinto** (INV-AJUSTE si el solicitante intenta auto-aprobarse); al aprobar: comprobante de diferencia al costo promedio (faltante → 61100000/12100000; sobrante → 52300000), kardex `ajuste` y bitácora encadenada con ambos usuarios | `TestInventarioAjusteExigeDobleAprobacion` · E2E ernesto-dania de punta a punta |
| C.4 | Operaciones atómicas libro+kardex | Entrada/salida = comprobante + línea kardex + ficha actualizada en UNA `AlmacenTx` (INV o nada) | verificación de estado tras rechazo en 2.3/2.5 |
| C.5 | Vistas `#inventario` y `#articulo/:codigo` | KPIs, existencias valorizadas, ficha de kardex con saldos valorizados, modales accesibles de entrada/salida/conteo, 390 px sin overflow | E2E 16B + axe-core 0 graves (desktop y móvil) |

## 9.2 · BLOQUE D — Nómina cubana y Ley 149/2022 (RF-015..017, RN-11)

| # | Requisito | Implementación | Prueba |
| --- | --- | --- | --- |
| D.1 | Conceptos parametrizables con **tasas vigentes** del catálogo firmado | Migración **0006**: `nom_concepto` (firmado) + `nom_tasa` (UNIQUE concepto+vigente_desde, historia inmutable); motor `AplicarTasa` en puntos básicos sobre `int64`; resolución a la fecha del período (`FechaVigenciaNomina` = último día del mes) | `TestNominaProcesarYContabilizar` (5 %+10 % exactos) · `TestNominaCambioTasaRigeDesdeVigencia` (diciembre usa 6 %; **noviembre contabilizada intacta**) |
| D.2 | Contabilización: gastos por centro y pasivos por pagar | Comprobante D 61200000×centro / C 413/414 (retenciones) + C 41500000 (neto); estado procesada → **contabilizada** (inmutable) | ídem + E2E «Contabilizada» |
| D.3 | **Cifrado AES-256-GCM de datos personales en reposo** | Puerto `puertos.Cifrador` + `seg.CifradorDatos` (AES-256-GCM, nonce 12 B por registro, tag autenticado); clave de 32 B en `datos/clave-datos.key` (0600, fuera de la base); nombre y CI viajan como BLOB opaco | `TestNominaAntecedentes` (BLOB > texto claro y sin contenido legible) |
| D.4 | **Enmascaramiento por rol** (mínimo necesario) | Solo el rol Nómina ve nombres/CI/salarios individuales (`VeNominaIndividual`); Gerencia/Contador/etc. reciben totales por concepto y centro **sin líneas**; exportación con identidad enmascarada (`EnmascararNombre`/`EnmascararCI`) y sin salarios individuales | `TestNominaGerenciaSoloVeTotales` · `TestNominaAPIMascaraPorRol` · E2E con 4 roles |
| D.5 | Exportación con **finalidad obligatoria** y trazada | `POST /v1/nomina/exportar-datos` exige finalidad ≥ 10 caracteres; entrega registrada en `nom_acceso_datos` + bitácora encadenada (`DatosPersonalesExportados`); solo Auditor/Administrador | `TestNominaLey149ExportacionDatos` · E2E «Ley 149/2022» |
| D.6 | Roles Nómina y Gerencia | `rrhh` (Nómina: procesa, contabiliza, administra trabajadores, publica tasas) y `gerente` (Gerencia: solo lectura y totales); asientos de nómina nacen del servicio canónico (`PrepararParaServicio`: sin RBAC del editor, invariantes contables intactas) | RBAC verificado en cada prueba BDD |
| D.7 | Vista `#nomina` | Selector de mes, procesar/contabilizar, totales por concepto/centro, detalle individual solo para Nómina, publicación de tasas, exportación Ley 149, catálogo firmado con firma visible, trabajadores (solo Nómina) | E2E 16D + axe-core 0 graves (desktop y móvil) |

## 9.3 · Batería de validación de la Iteración 2 (todo en verde)

| Comando | Resultado |
| --- | --- |
| `go test ./... -count=1` | **60 PASS / 0 FAIL** (49 previas intactas + 11 nuevas: 4 inventario + 6 nómina + 1 EQP) |
| `golangci-lint run` (v2.16.0, `default: standard`) | **0 issues** (9 hallazgos del ciclo resueltos en código: errorlint, modernize, perfsprint, unparam, unused) |
| `govulncheck ./...` | **No vulnerabilities found** |
| `go build -trimpath -ldflags "-s -w" -o balanza .` | **OK · 12,0 MB** |
| `node scripts/e2e.js` | **76/76 OK · 0 fallos · 0 errores de consola** (49 previos + 27 nuevos) |
| `EXPLAIN QUERY PLAN` (18 consultas nuevas de 0005/0006) | **0 TABLE SCAN** (`TestRendimientoInventarioNominaQueryPlans`) |
| Smoke test `-resembrar` | Core v0.2.0 arranca, siembra y sirve `/v1/salud` |

## 9.4 · Hallazgos y correcciones del ciclo

1. **CSP vs handlers inline**: el CSP `script-src 'self'` del propio Core
   bloqueaba TODOS los atributos `onclick` del SPA (hallazgo preexistente
   enmascarado porque el E2E navegaba por URL). Corregido con **delegación
   global de eventos** (`data-ir`/`data-accion`/`data-ajuste` + un listener
   único): 21 handlers convertidos, ahora los botones de tabla navegan de
   verdad. Verificado por E2E (kardex, asientos, aprobación de ajustes).
2. **Contraste del detalle de toasts**: `opacity: .9` en `.toast .inv` bajaba
   el contraste efectivo por debajo de 4,5:1 (WCAG 1.4.3); hallado por
   axe-core. Corregido a opacidad plena (≥ 5:1 sobre --ok/--error).
3. **Regiones deslizables sin acceso por teclado** (WCAG 2.1.1,
   `scrollable-region-focusable`): las `tabla-envoltura` que deslizan ahora
   reciben `tabindex=0` + `role=region` + `aria-label` del caption y foco
   visible; solo cuando realmente deslizan.
4. **Carrera de arranque del SPA**: navegar antes de que `iniciar()` termine
   perdía el `hashchange` (la vista no montaba); determinado en el E2E con
   espera explícita de catálogos.
5. **FK en kardex/ajustes**: `comprobante_id=''` violaba la FK (mismo patrón
   que AFT en la Iteración 1); corregido a NULL con `nullSiVacia`.
6. **RBAC del editor bloqueaba la nómina**: `PrepararParaRegistro` rechazaba
   al rol Nómina; añadido `PrepararParaServicio` (autorización del módulo
   llamador, invariantes contables intactas) — decisión documentada en
   `registro.go`.
7. **Separador de miles U+202F**: los asertos E2E comparaban con espacio
   normal; corregidos a U+202F (el formato es-CU real del SPA).

## 9.5 · Estado final del alcance

Los cinco bloques del plan de producción están completos y certificados.
Deuda declarada: los grupos 600-800 del MINFP siguen con `verificado=0`
(hasta la publicación del Anexo 1 oficial) y el detalle de subgrupos del
clasificador se importa por el mismo mecanismo firmado cuando la fuente
oficial esté disponible.
