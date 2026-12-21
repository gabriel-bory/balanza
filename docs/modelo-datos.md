# Modelo de datos (D4 · migraciones 0001-0006)

## Entidad-Relación

```mermaid
erDiagram
    EMPRESA ||--o{ COMPROBANTE : emite
    EJERCICIO ||--o{ PERIODO : contiene
    PERIODO ||--o{ COMPROBANTE : agrupa
    COMPROBANTE ||--|{ MOVIMIENTO : "solo anexión"
    CUENTA ||--o{ MOVIMIENTO : recibe
    SERIE_FACTURA ||--o{ FACTURA : autoriza
    TERCERO ||--o{ FACTURA : cliente/proveedor
    FACTURA ||--|{ FACTURA_LINEA : detalla
    FACTURA ||--o{ COBRO : "cobros/pagos"
    COMPROBANTE ||--o{ FACTURA : "asiento automático"
    COMPROBANTE ||--o{ COBRO : "asiento de tesorería"

    EMPRESA { string id PK string nombre string nif }
    CUENTA { string codigo PK string nombre string naturaleza int clase bool imputable bool exige_tercero bool exige_centro string vigente_desde string vigente_hasta }
    TERCERO { string codigo PK string nombre string tipo }
    CENTRO_COSTO { string codigo PK string nombre }
    TIPO_CAMBIO { string id PK string moneda string fecha_desde int tasa string fuente }
    EJERCICIO { string id PK int anio string estado string sello }
    PERIODO { string id PK string ejercicio_id FK int mes string estado }
    COMPROBANTE { string id PK string tipo int numero_secuencial string fecha string estado string contraparte_de string sello }
    MOVIMIENTO { string id PK string comprobante_id FK string cuenta int linea int debito_cup int credito_cup int tasa }
    BITACORA { int entrada PK string hash_previo string hash_actual string accion string usuario }
    SERIE_FACTURA { string codigo PK string tipo string territorio string estado }
    PRODUCTO { string codigo PK string nombre int precio string cuenta_ingreso string cuenta_compra }
    FACTURA { string id PK string serie string numero int total int total_cup string estado string vence string comprobante_id }
    FACTURA_LINEA { string id PK string factura_id FK string producto int cantidad int precio int importe }
    COBRO { string id PK string factura_id FK string medio int importe int importe_cup string comprobante_id }
    OUTBOX_EVENTO { string id PK string agregado string evento string estado_envio }
```

## Índices (auditoría FASE 3 · EXPLAIN QUERY PLAN)

| Índice | Tabla | Consulta que acelera |
| --- | --- | --- |
| `idx_cbte_correlativo` (único, parcial) | comprobante | correlativo sin huecos por tipo+ejercicio (RN-05) |
| `idx_comprobante_fecha` / `_estado` / `_ejercicio` / `_periodo` | comprobante | listados, panel y cierres por período |
| `idx_mov_cuenta` / `idx_mov_cbte` | movimiento | mayor y carga del agregado |
| `idx_factura_tercero` / `_estado` / `_fecha` / `_estado_fecha` | factura | cartera por cliente, estado y rango |
| `idx_cobro_factura` | cobro | saldo de una factura (INV-COBRO) |
| `UNIQUE (serie, numero)` | factura | numeración consecutiva (RN-05) |

## Ciclo de vida de los datos

```mermaid
flowchart LR
    A["Entrada por API/UI<br/>validada INV-*"] --> B["Transacción SQLite<br/>(atómica: todo o nada)"]
    B --> C["Libro de solo anexión<br/>comprobante + movimientos"]
    B --> D["Factura/Cobro<br/>documento comercial"]
    B --> E["Bitácora encadenada<br/>hash_previo → hash_actual"]
    B --> F["Outbox de eventos<br/>para sincronización"]
    C --> G["Proyecciones CQRS-lite<br/>saldos, mayor, panel (recalculables)"]
    D --> G
    G --> H["Informes NCIF<br/>409 si no cuadran"]
    F --> I["Paquete firmado Ed25519<br/>store-and-forward (ADR-005)"]
    E --> J["Verificación de integridad<br/>punta a punta en la UI"]
```

Las proyecciones **nunca** se editan (RN-14): se recalculan desde el libro, por
lo que una restauración o consolidación siempre produce las mismas cifras.


## Migración 0004 (v0.2.0 · MINFP + AFT + seguridad)

- `usuario`: `hash_clave` (PHC argon2id), `debe_cambiar_clave`,
  `intentos_fallidos`, `bloqueado_hasta`.
- `sesion` (nueva): `hash_token` PK (SHA-256 del token de la cookie),
  `usuario_id`, `csrf`, `creado_en`, `expira_en`, `revocada`; índices por
  usuario y expiración.
- `minfp_version` / `minfp_grupo` (nuevas): clasificador MINFP RES-494/16
  versionado, firmado y con vigencia (`vigente_desde`/`vigente_hasta`);
  índice por `vigente_desde` (EXPLAIN: SEARCH, 0 TABLE SCAN).
- `activo_fijo`: `codigo` (único parcial), `tipo`, `estado`
  (`vigente|baja`), `fecha_baja`, `dep_acumulada`; índice por estado.
- `aft_movimiento` (nueva): libro de solo anexión del submayor
  (`alta|traslado|depreciacion|baja`) con `comprobante_id` opcional (FK);
  índices por activo y por tipo+fecha.

## Migración 0005 (v0.2.0 · Bloque C: Inventarios)

```mermaid
erDiagram
    INV_ALMACEN ||--o{ INV_ARTICULO : custodia
    INV_ARTICULO ||--o{ INV_MOVIMIENTO : "kardex (solo anexión)"
    INV_ARTICULO ||--o{ INV_AJUSTE : "conteo físico"
    COMPROBANTE ||--o{ INV_MOVIMIENTO : "asiento vinculado"

    INV_ALMACEN { string codigo PK string nombre }
    INV_ARTICULO { string codigo PK string nombre string unidad string almacen FK int existencia int costo_promedio string cuenta_inventario string cuenta_gasto }
    INV_MOVIMIENTO { string id PK string articulo FK string tipo int cantidad int costo_unitario int importe int existencia_despues int costo_prom_despues string comprobante_id FK string aprobado_por }
    INV_AJUSTE { string id PK string articulo FK int existencia_libro int existencia_fisica int diferencia int importe string estado string solicitado_por string aprobado_por string comprobante_id FK }
```

- Costo promedio ponderado **móvil** en `int64`: el promedio se recalcula
  SOLO en las entradas; las salidas consumen al promedio vigente.
- Cada línea del kardex congela `existencia_despues` y `costo_prom_despues`
  (la ficha siempre cuadra con el libro).
- Índices: `idx_inv_art_almacen`, `idx_inv_mov_articulo`, `idx_inv_mov_fecha`,
  `idx_inv_mov_tipo_fecha`, `idx_inv_ajuste_estado`, `idx_inv_ajuste_articulo`
  — EXPLAIN QUERY PLAN: **0 TABLE SCAN** (`eqp_test.go`).
- INV-STOCK por doble vía: `CHECK (existencia >= 0)` en la tabla y validación
  previa `INV-EXISTENCIA`/`INV-STOCK` en el dominio.

## Migración 0006 (v0.2.0 · Bloque D: Nómina · Ley 149/2022)

```mermaid
erDiagram
    NOM_CONCEPTO ||--o{ NOM_TASA : "historia con vigencia"
    NOM_TRABAJADOR ||--o{ NOM_LINEA : "devenga/retiene"
    NOM_NOMINA ||--|{ NOM_LINEA : "detalla el período"
    NOM_NOMINA ||--o| COMPROBANTE : "asiento al contabilizar"

    NOM_TRABAJADOR { string id PK string codigo blob nombre_cifrado "AES-256-GCM" blob ci_cifrada "AES-256-GCM" string cargo string centro int salario_basico string estado }
    NOM_CONCEPTO { string codigo PK string nombre string tipo string base string cuenta_gasto string cuenta_pasivo string firma }
    NOM_TASA { string id PK string concepto FK string vigente_desde int tasa_bp string firma }
    NOM_NOMINA { string id PK int anio int mes string estado int total_devengado int total_retenciones int total_neto string comprobante_id FK }
    NOM_LINEA { string id PK string nomina_id FK string trabajador FK string centro int devengado int retenciones int neto string detalle }
    NOM_ACCESO_DATOS { string id PK string usuario string finalidad int registros }
```

- **La identidad (nombre y CI) vive cifrada en reposo** (AES-256-GCM, nonce
  por registro); la clave de 32 bytes vive en `datos/clave-datos.key`, fuera
  de la base. El almacén jamás ve texto claro.
- `nom_tasa`: historia inmutable — `UNIQUE (concepto, vigente_desde)`; un
  cambio rige desde su fecha y una nómina contabilizada permanece intacta.
- `nom_acceso_datos`: registro Ley 149/2022 de cada exportación con su
  finalidad (principio de mínimo necesario).
- Índices: `idx_nom_trab_estado`, `idx_nom_tasa_vigente` (compuesto
  concepto+vigente_desde), `idx_nom_linea_nomina`, `idx_nom_acceso_usuario`,
  `UNIQUE (anio, mes)` en `nom_nomina` — EXPLAIN: **0 TABLE SCAN**.
