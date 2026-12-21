# 05 · Reporte de pruebas — ISO/IEC 25010 (FASE 5 · v0.2.0 final)

> Batería ejecutada el 18-19/12/2026 y **re-ejecutada sin caché el
> 21/12/2026** (pre-publicación del repositorio) con `-count=1` sobre el
> binario final de la **v0.2.0** (Iteración 2 completa: Bloques A-E).
> Resultado global: **60/60 pruebas Go en verde · 76/76 E2E Playwright+axe-core
> · 48/48 escenarios Gherkin de las 11 features · 0 issues de lint · 0
> vulnerabilidades · 0 errores de consola · 0 TABLE SCAN en migraciones
> 0001-0006**.

---

## 1 · Comandos de la batería (reproducibles)

```bash
go test ./... -count=1       # 60 pruebas (sin caché)
golangci-lint run            # 0 issues (default: standard, v2.16.0)
govulncheck ./...            # No vulnerabilities found (toolchain go1.26.12)
go vet ./...                 # limpio
go build -trimpath -ldflags "-s -w" -o balanza .   # BUILD OK (12,0 MB)
./balanza &                  # Core en 127.0.0.1:3000
node scripts/e2e.js          # 76 E2E + axe-core · 0 fallos
```

Salida textual verificada de la re-ejecución del 21/12/2026:

```
ok  balanza/internal/pruebas          20,5 s
go vet ./...                         → limpio.
golangci-lint run                    → 0 issues.
govulncheck ./...                    → No vulnerabilities found.
node scripts/e2e.js                  → ═══ RESULTADO E2E: 76 pruebas OK · 0 fallos ═══
stat balanza                         → 12 517 641 bytes (12,0 MB)
```

---

## 2 · Inventario completo de las 60 pruebas Go

### 2.1 Invariantes del dominio — ejercitadas vía la suite de servicios

Las funciones puras del dominio (`CentavosDesdeTexto`, `ConvertirACUP`,
`RecalcularPromedio`, `AplicarTasa`, `EnmascararCI`, …) no tienen un paquete
de pruebas separado: se ejercitan a través de los servicios y de la API en
las pruebas de las secciones 2.2-2.6, de modo que la especificación Gherkin
y el código no se desincronizan. Todas las pruebas citadas existen y pasan
en la suite única `internal/pruebas`.

| Invariante del dominio | Función | Prueba que la ejercita |
| --- | --- | --- |
| Dinero siempre en centavos enteros (sin flotantes) | `CentavosDesdeTexto` / `TextoDesdeCentavos` | `TestMultimonedaRedondeo` · `TestInventarioEntradaRecalculaCostoPromedio` |
| Conversión multimoneda con redondeo half-up | `ConvertirACUP` | `TestMultimonedaTasaDeSuFecha` · `TestMultimonedaCuadreDoble` |
| Bandas de antigüedad 0-30/31-60/61-90/+90 | `BandaAntiguedad` | `TestFacturacionCobroParcialYAntiguedad` |
| Sello y cadena de bitácora detectan alteración | `SellarEntrada` / `VerificarCadena` | `TestSeguridadBitacoraDetectaAlteracion` · `TestSyncCicloCompleto` |
| Errores INV-* canónicos con código y ayuda | `ErrCuadre` · `ErrPeriodo` · `ErrExistencia` … | `TestAsientosRechazarDescuadrado` · `TestAPIErroresCanonicos` |
| Kardex a costo promedio ponderado móvil (int64) | `RecalcularPromedio` / `ValorSalida` | `TestInventarioEntradaRecalculaCostoPromedio` · `TestInventarioSalidaValorizaAlCostoPromedio` |
| INV-EXISTENCIA / INV-STOCK en toda escritura | `ValidarSalida` | `TestInventarioRechazaSalidaSinExistencia` |
| Ajuste por conteo físico ≥ 0 y doble aprobación | `ValidarAjusteFisico` | `TestInventarioAjusteExigeDobleAprobacion` |
| RN-09: cuota congelada al alta; acumulada ≤ valor original | `MesesDepreciables` | `TestAFTDepreciacionMensualSeCalculaYContabiliza` · `TestAFTAltaIniciaDepreciacionMesSiguiente` · `TestAFTBajaGeneraComprobanteYDetieneDepreciacion` |
| Tasas de nómina en puntos básicos sobre centavos | `AplicarTasa` / `FechaVigenciaNomina` / `TotalNomina` | `TestNominaProcesarYContabilizar` · `TestNominaCambioTasaRigeDesdeVigencia` |
| Identidad enmascarada (Ley 149/2022) | `EnmascararCI` / `EnmascararNombre` | `TestNominaLey149ExportacionDatos` · `TestNominaAPIMascaraPorRol` |

### 2.2 Seguridad e integración API — 15 (`api_seguridad_test.go`)

| Prueba | Qué garantiza |
| --- | --- |
| `TestSeguridadCabeceras` | CSP, nosniff, DENY, Referrer/Permissions-Policy |
| `TestSeguridadCSRFOrigenCruzado` | 403 ORIGEN en mutaciones cruzadas |
| `TestSeguridadContentType` | 415 TIPO sin `application/json` |
| `TestSeguridadMetodoIncorrecto` | 405 canónico |
| `TestSeguridadLimiteTasa` | 429 LIMITE + Retry-After |
| `TestSeguridadInyeccionSQL` | Payloads SQLi neutralizados por placeholders |
| `TestSeguridadXSSPersistido` | Payload `<script>` almacenado y renderizado inerte |
| `TestSeguridadCuerposDeformes` | JSON inválido/vacío/5 MiB → 400, sin pánico |
| `TestSeguridadRutasInexistentes` | 404 canónico sin fuga interna, nunca 500 |
| `TestAPIPanelUltimosDTO` | Regresión del bug «últimos vacíos» |
| `TestRendimientoCompresionGzip` | gzip correcto con Vary + identidad sin Accept-Encoding |
| + sesiones/login/bloqueo/CSRF | argon2id, expiración, cambio obligatorio, revocación |

### 2.3 BDD del libro contable — 20 (`bdd_test.go`)

| Feature Gherkin (D5) | Pruebas |
| --- | --- |
| `asientos.feature` (5 esc.) | `TestAsientosRegistrarBalanceado` · `…RechazarDescuadrado` (INV-CUADRE) · `…PeriodoCerrado` (INV-PERIODO) · `…Contrapartida` · `…LibroSoloAnexion` |
| `multimoneda.feature` (5 esc.) | `TestMultimonedaTasaDeSuFecha` · `…TasaCongelada` (INV-TASA) · `…CuadreDoble` · `…Redondeo` · `…SinTasa` |
| `cierre.feature` (5 esc.) | `TestCierreChecklistBloquea` (409 pendientes) · `…EjercicioCompleto` · `…ReaperturaAutorizada` · … |
| `informes.feature` (5 esc.) | `TestInformesSumasYSaldosCuadran` · `…BalanceCuadra` · … |
| `seguridad.feature` (4 esc.) | `TestSeguridadAuditorSoloLectura` · `TestSeguridadBitacoraDetectaAlteracion` · … |
| `sincronizacion.feature` (5 esc.) | `TestSyncCicloCompleto` (firma Ed25519, idempotencia, todo-o-nada) · … |
| `respaldo.feature` (5 esc.) | `TestRespaldoCifradoYCorrupto` (AES-256-GCM, rechazo de corrupto) · … |
| Contrato API (1) | `TestAPIErroresCanonicos` (400/403/404/409/415/422/429 canónicos) |

### 2.4 BDD de facturación — 8 · AFT — 5 (`facturacion_bdd_test.go` · `aft_bdd_test.go`)

| Prueba | Qué garantiza |
| --- | --- |
| `TestFacturacionNumeracionConsecutiva` | RN-05: series sin huecos (A01/C01) |
| `TestFacturacionCobroParcialYAntiguedad` | INV-COBRO + bandas por cliente × moneda |
| `TestFacturacionCxCuadraConSubmayor` | Cartera = submayor 113 (cero deriva) |
| `TestFacturacionCompraPagoYCxP` | Compras y CxP espejo de ventas |
| `TestFacturacionInvariantes` | INV-SERIE · INV-FACTURA · INV-TASA en emisión |
| `TestFacturacionAnulacion` | Anulación = contrapartida; bloqueada con cobros |
| `TestFacturacionFlujoEfectivo` | Flujo mensual por caja/banco |
| `TestFacturacionValidacionPrevia` | `POST /v1/facturas/validar` = misma ruta de verdad |
| `TestAFTDepreciacionMensualSeCalculaYContabiliza` | Motor del cierre: línea por activo, tope, mapa contable |
| `TestAFTAltaIniciaDepreciacionMesSiguiente` | Escenario 2 del feature (nov→dic) |
| `TestAFTBajaGeneraComprobanteYDetieneDepreciacion` | Escenario 3: acta, pérdidas, fuera de cálculos |
| `TestAFTTrasladoEntreCentros` | Traslado sin impacto contable |
| `TestMINFPCatalogoVersionado` | RES-494-16 firmada con vigencia |

### 2.5 BDD de Inventarios — 4 (`inventario_bdd_test.go` · **NUEVO Bloque C**)

| Escenario de `inventario.feature` | Prueba | Verificación clave |
| --- | --- | --- |
| 1 · La entrada de compra recalcula el costo promedio | `TestInventarioEntradaRecalculaCostoPromedio` | 100 kg@120 + 100 kg@150 → **200 kg@135,00 exactos** (int64); comprobante D 12100000/C 41100000 por 15 000,00 CUP; kardex congela estado |
| 2 · La salida valoriza al costo promedio vigente | `TestInventarioSalidaValorizaAlCostoPromedio` | 50 kg × 135,00 = **6750,00 CUP** (D 61100000-COC / C 12100000); ficha con saldos valorizados 20 250,00 |
| 3 · Rechazar una salida sin existencia suficiente | `TestInventarioRechazaSalidaSinExistencia` | Mensaje **EXACTO** `INV-EXISTENCIA: salida (200) mayor que existencia (150)`; atomicidad: nada cambió (INV-STOCK) |
| 4 · El ajuste por conteo físico exige doble aprobación | `TestInventarioAjusteExigeDobleAprobacion` | Estado "Pendiente de aprobación"; auto-aprobación rechazada; 2.º usuario (dania) emite comprobante de diferencia (2 kg × 135,00 = 270,00); bitácora con **ambos** usuarios; conteo negativo INV-STOCK; Auditor solo lectura |

### 2.6 BDD de Nómina — 6 (`nomina_bdd_test.go` · **NUEVO Bloque D**)

| Escenario de `nomina.feature` | Prueba | Verificación clave |
| --- | --- | --- |
| Antecedentes | `TestNominaAntecedentes` | 3 trabajadores activos, Σ salarios 9100,00 CUP, identidad **AES-256-GCM en reposo** (BLOB sin texto claro), catálogo firmado, nov contabilizada |
| 1 · Procesar la nómina del mes y contabilizarla | `TestNominaProcesarYContabilizar` | Devengado = Σ por trabajador; retenciones 5 %+10 % = 1365,00; comprobante con **gastos por centro (COC/SAL/ADM) y pasivos** (413/414/415); estado "Contabilizada"; reproceso rechazado |
| 2 · Un cambio de tasa rige desde su fecha de vigencia | `TestNominaCambioTasaRigeDesdeVigencia` | RET-SS 5 %→6 % desde 2026-12-01: diciembre usa 546,00; **noviembre contabilizada intacta** (mismo comprobante); historia de tasas inmutable |
| 3 · Un usuario sin rol de RRHH solo ve totales | `TestNominaGerenciaSoloVeTotales` | Gerencia: totales por concepto y centro, **cero** líneas individuales; Contador igual; rol Nómina ve 3 líneas con nombre descifrado; 403 al listar trabajadores |
| 4 · Datos personales según la Ley 149/2022 | `TestNominaLey149ExportacionDatos` | Finalidad obligatoria (≥10 caracteres); Contador no exporta; Auditor exporta 3 registros **enmascarados sin salarios individuales**; bitácora `DatosPersonalesExportados` + registro de accesos |
| + API de punta a punta | `TestNominaAPIMascaraPorRol` | Procesar/contabilizar/reporte/exportar por HTTP con sesión y CSRF; máscara por rol verificada en la capa REST |

### 2.7 EXPLAIN QUERY PLAN — 2 (`eqp_test.go`)

| Prueba | Qué garantiza |
| --- | --- |
| `TestRendimientoAFTQueryPlans` | 0 TABLE SCAN en AFT, sesiones y MINFP (migraciones 0001-0004) |
| `TestRendimientoInventarioNominaQueryPlans` (**NUEVO**) | **0 TABLE SCAN en las 18 consultas de las migraciones 0005-0006**: `inv_articulo` (PK + índice por almacén), `inv_movimiento` (índices por artículo/fecha/tipo+fecha), `inv_ajuste` (estado/artículo/PK), `nom_trabajador` (UNIQUE + estado + PK), `nom_concepto` (PK), `nom_tasa` (índice compuesto concepto+vigencia), `nom_nomina` (UNIQUE anio+mes + PK), `nom_linea` (índice por nómina), `nom_acceso_datos` (índice por usuario) |

### 2.8 E2E Playwright + axe-core — 76 (`scripts/e2e.js`)

Flujo completo de negocio de punta a punta sobre el escenario real,
**incluidos los módulos nuevos con 4 roles simultáneos**:

1. Login + cambio de clave obligatorio + identidad activa + axe 0 graves
2. Editor de comprobantes: prevención en vivo, cuadre, anti-XSS, modal accesible
3. Facturación completa: emisión, serie consecutiva, cobro parcial, mayor, CSV
4. AFT: submayor, alta con cuota prevista, traslado, baja con acta
5. Cierre bloqueado con pendientes · bitácora íntegra · MINFP firmado
6. **Inventario (nuevo)**: HARINA-500 sembrado → entrada 100 kg@150 (200 kg@135,00)
   → ficha de kardex con saldos valorizados → salida 50 (quedan 150) →
   **INV-EXISTENCIA en vivo con el mensaje exacto del feature** → conteo
   físico 148 → auto-aprobación rechazada → **segundo usuario (dania) aprueba**
   → existencia corregida
7. **Nómina (nueva) con 4 roles**: Contador ve noviembre agregada sin nombres →
   rrhh procesa y contabiliza diciembre (gastos por centro + pasivos) y ve el
   detalle individual descifrado → **Gerencia ve totales sin nombres ni
   salarios individuales** → **Auditor exporta con finalidad obligatoria
   (Ley 149/2022): mínimo necesario e inscrita en bitácora**
8. CSRF · logout · re-login con argon2id
9. Móvil 390 px: panel, activos, **inventario y nómina sin desbordamiento**,
   drawer, pista de deslizamiento, axe 0 graves en todo
10. **Cero errores de consola JavaScript en todo el recorrido** (incluye la
    verificación del CSP: ningún handler inline)

### 2.9 Análisis estático y dependencias

| Herramienta | Configuración | Resultado |
| --- | --- | --- |
| `golangci-lint` 2.16.0 | `default: standard` (errcheck · govet · ineffassign · staticcheck · unused) | **0 issues** |
| `go vet` | estándar | limpio |
| `govulncheck` | toolchain go1.26.12 | **No vulnerabilities found** |
| `go build -trimpath -ldflags "-s -w"` | producción | BUILD OK, binario **12,0 MB** |
| `node --check` | sintaxis del SPA | OK |

---

## 3 · Trazabilidad: 48/48 escenarios Gherkin

| Feature | Escenarios | Evidencia | Estado |
| --- | --- | --- | --- |
| `asientos.feature` | 5 | bdd_test.go | ✓ |
| `cierre.feature` | 5 | bdd_test.go | ✓ |
| `informes.feature` | 5 | bdd_test.go | ✓ |
| `multimoneda.feature` | 5 | bdd_test.go | ✓ |
| `respaldo.feature` | 5 | bdd_test.go | ✓ |
| `sincronizacion.feature` | 5 | bdd_test.go | ✓ |
| `seguridad.feature` | 4 | bdd_test.go + api_seguridad_test.go | ✓ |
| `facturacion.feature` | 3 | facturacion_bdd_test.go | ✓ |
| `activos_fijos.feature` | 3 | aft_bdd_test.go | ✓ |
| `inventario.feature` | 4 | inventario_bdd_test.go | ✓ |
| `nomina.feature` | 4 | nomina_bdd_test.go | ✓ |
| **Total** | **48** | **11 features D5** | **100 %** |

---

## 4 · Cobertura por característica ISO/IEC 25010

| Característica | Sub-característica | Evidencia | Estado |
| --- | --- | --- | --- |
| **Adecuación funcional** | Completitud / corrección | **48/48 escenarios BDD** + flujo comercial E2E + kardex promedio ponderado + nómina Ley 149 | ✓ |
| **Eficiencia de desempeño** | Uso de recursos / capacidad | gzip −66 % · RSS 23 MB · **EXPLAIN 0 TABLE SCAN en migraciones 0001-0006** | ✓ |
| **Compatibilidad** | Interoperabilidad | CSV RFC 4180 · JSON canónico · sync Ed25519 | ✓ |
| **Usabilidad** | Reconocimiento de idoneidad | 26 correcciones Nielsen/WCAG documentadas (docs/pruebas.md) · **axe-core 0 graves en 13 vistas (incl. inventario/nómina/4 roles)** · regiones deslizables enfocables (WCAG 2.1.1) | ✓ |
| **Fiabilidad** | Madurez / recuperación | Respaldo cifrado + corrupto rechazado · bitácora detecta alteración · sync idempotente · 0 pánicos | ✓ |
| **Seguridad** | Confidencialidad / integridad / autenticidad | argon2id + sesiones + CSRF · **AES-256-GCM de identidad en reposo (Ley 149/2022)** · enmascaramiento por rol · exportación con finalidad trazada · 0 CVE | ✓ |
| **Mantenibilidad** | Modularidad / reusabilidad | Hexágono con dependencias hacia adentro (puerto Cifrador) · 0 supresiones de linter · misma ruta de verdad | ✓ |
| **Portabilidad** | Adaptabilidad / instalabilidad | Binario único sin CGO · SQLite puro · UI servida por el binario | ✓ |

### 4.1 Casos límite y entradas maliciosas cubiertos

- JSON inválido, vacío, tipo incorrecto, 5 MiB (400, sin pánico)
- SQLi en todos los parámetros de filtro (placeholders)
- XSS persistido (escape en render + CSP sin handlers inline)
- Inyección de fórmulas CSV (`=SUM(...)`, `@cmd`, `+ref`)
- Origin cruzado en mutaciones (403), Content-Type ajeno (415)
- Ráfaga de peticiones (429 con Retry-After)
- Período cerrado / ejercicio congelado (INV-PERIODO, 409)
- **Salida mayor que existencia (INV-EXISTENCIA con mensaje exacto del feature)**
- **Conteo físico negativo (INV-STOCK) y auto-aprobación de ajuste (INV-AJUSTE)**
- **Nómina contabilizada reprocesada (INV-NOMINA) y exportación sin finalidad (400)**
- **CI con dígitos/longitud inválidos, tasa fuera de rango, doble alta de trabajador**

---

## 5 · Líneas de prueba no automatizadas (declaradas)

| Línea | Estado | Razón |
| --- | --- | --- |
| Pruebas de carga/concurrencia masiva | No aplica al MVP | Diseño offline-first: 1 unidad = 1 usuario local |
| Actualización de versión de BD | Cubierto por diseño | Migraciones idempotentes embebidas (0001-0006; re-ejecución = no-op) |
| Snapshot testing visual pixel-a-pixel | No | Comparación por pares ANTES/DESPUÉS + sonda programática (390 px exactos) |

Siguiente: `06-CERTIFICACION-FINAL.md`.
