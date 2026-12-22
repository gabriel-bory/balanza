// Package sqlite implementa el adaptador de persistencia (ADR-003: SQLite en modo WAL
// para la edición MIPYME; mismo esquema lógico migraría a PostgreSQL).
// Migraciones embebidas e idempotentes (ADR-010): se aplican por nombre
// y quedan registradas en _migraciones.
package sqlite

import (
        "context"
        "database/sql"
        "encoding/json"
        "errors"
        "fmt"
        "os"
        "path/filepath"
        "strconv"
        "strings"
        "time"

        _ "modernc.org/sqlite"

        "balanza/internal/nucleo/dominio"
        "balanza/internal/nucleo/puertos"
)

// Abrir crea/abre la base en modo WAL con foreign_keys y busy_timeout.
func Abrir(ruta string) (*DB, error) {
        if err := os.MkdirAll(filepath.Dir(ruta), 0o750); err != nil {
                return nil, err
        }
        dsn := "file:" + ruta + "?_pragma=journal_mode(WAL)&_pragma=busy_timeout(8000)&_pragma=foreign_keys(1)&_pragma=synchronous(NORMAL)"
        db, err := sql.Open("sqlite", dsn)
        if err != nil {
                return nil, err
        }
        // Un escritor a la vez (SQLite); lecturas concurrentes sin límite en WAL.
        db.SetMaxOpenConns(1)
        d := &DB{db: db}
        if err := d.migrar(); err != nil {
                _ = db.Close() // mejor esfuerzo: la apertura ya falló
                return nil, err
        }
        return d, nil
}

// VolcarA — volcarALegible crea una instantánea consistente con VACUUM INTO
// (para el respaldo cifrado). Requiere SQLite >= 3.27.
func (d *DB) VolcarA(ruta string) error {
        if _, err := d.db.Exec("VACUUM INTO ?", ruta); err != nil {
                return err
        }
        return nil
}

// ---------------------------------------------------------------------------
// Migraciones embebidas e idempotentes (ADR-010).
// ---------------------------------------------------------------------------

var migraciones = []struct {
        nombre string
        sql    string
}{
        {"0001_nucleo.sql", `
CREATE TABLE IF NOT EXISTS empresa (
  id TEXT PRIMARY KEY, nombre TEXT NOT NULL, nif TEXT, creado_en TEXT NOT NULL);
CREATE TABLE IF NOT EXISTS usuario (
  id TEXT PRIMARY KEY, nombre TEXT NOT NULL UNIQUE, rol TEXT NOT NULL, creado_en TEXT NOT NULL);
CREATE TABLE IF NOT EXISTS catalogo_version (
  id TEXT PRIMARY KEY, firma TEXT NOT NULL, creado_en TEXT NOT NULL);
CREATE TABLE IF NOT EXISTS cuenta (
  codigo TEXT PRIMARY KEY, nombre TEXT NOT NULL,
  naturaleza TEXT NOT NULL CHECK (naturaleza IN ('deudora','acreedora')),
  clase INTEGER NOT NULL, nivel INTEGER NOT NULL, padre TEXT,
  imputable INTEGER NOT NULL DEFAULT 0, exige_tercero INTEGER NOT NULL DEFAULT 0,
  exige_centro INTEGER NOT NULL DEFAULT 0,
  vigente_desde TEXT NOT NULL, vigente_hasta TEXT);
CREATE TABLE IF NOT EXISTS tercero (
  codigo TEXT PRIMARY KEY, nombre TEXT NOT NULL, tipo TEXT NOT NULL);
CREATE TABLE IF NOT EXISTS centro_costo (
  codigo TEXT PRIMARY KEY, nombre TEXT NOT NULL);
CREATE TABLE IF NOT EXISTS tipo_cambio (
  id TEXT PRIMARY KEY, moneda TEXT NOT NULL, fecha_desde TEXT NOT NULL,
  tasa INTEGER NOT NULL, fuente TEXT NOT NULL, ambito TEXT NOT NULL, creado_en TEXT NOT NULL,
  UNIQUE (moneda, fecha_desde));
CREATE TABLE IF NOT EXISTS ejercicio (
  id TEXT PRIMARY KEY, anio INTEGER NOT NULL UNIQUE, estado TEXT NOT NULL,
  sello TEXT NOT NULL DEFAULT '');
CREATE TABLE IF NOT EXISTS periodo (
  id TEXT PRIMARY KEY, ejercicio_id TEXT NOT NULL REFERENCES ejercicio(id),
  mes INTEGER NOT NULL CHECK (mes BETWEEN 1 AND 12), estado TEXT NOT NULL,
  UNIQUE (ejercicio_id, mes));
CREATE TABLE IF NOT EXISTS comprobante (
  id TEXT PRIMARY KEY, empresa_id TEXT NOT NULL REFERENCES empresa(id),
  tipo TEXT NOT NULL CHECK (tipo IN ('operaciones','cierre','contrapartida','apertura','ajuste')),
  numero_secuencial INTEGER NOT NULL DEFAULT 0,
  fecha TEXT NOT NULL,
  periodo_id TEXT NOT NULL REFERENCES periodo(id), ejercicio_id TEXT NOT NULL,
  estado TEXT NOT NULL CHECK (estado IN ('borrador','registrado','contrapartido')),
  contraparte_de TEXT, descripcion TEXT NOT NULL DEFAULT '',
  moneda TEXT NOT NULL DEFAULT 'CUP',
  usuario_id TEXT NOT NULL, sello TEXT NOT NULL DEFAULT '', creado_en TEXT NOT NULL);
-- Correlativo sin huecos: único por tipo+ejercicio SOLO entre registrados
-- (los borradores no consumen correlativo hasta registrarse; D4 §3.1).
CREATE UNIQUE INDEX IF NOT EXISTS idx_cbte_correlativo ON comprobante(empresa_id, tipo, ejercicio_id, numero_secuencial) WHERE estado IN ('registrado','contrapartido');
CREATE INDEX IF NOT EXISTS idx_comprobante_fecha ON comprobante(fecha);
CREATE INDEX IF NOT EXISTS idx_comprobante_estado ON comprobante(estado);
CREATE TABLE IF NOT EXISTS movimiento (
  id TEXT PRIMARY KEY, comprobante_id TEXT NOT NULL REFERENCES comprobante(id) ON DELETE CASCADE,
  linea INTEGER NOT NULL, cuenta TEXT NOT NULL REFERENCES cuenta(codigo),
  tercero TEXT, centro TEXT, moneda TEXT NOT NULL DEFAULT 'CUP',
  debito INTEGER NOT NULL DEFAULT 0, credito INTEGER NOT NULL DEFAULT 0,
  tasa INTEGER NOT NULL DEFAULT 100,
  debito_cup INTEGER NOT NULL DEFAULT 0, credito_cup INTEGER NOT NULL DEFAULT 0,
  creado_en TEXT NOT NULL);
CREATE INDEX IF NOT EXISTS idx_mov_cuenta ON movimiento(cuenta);
CREATE INDEX IF NOT EXISTS idx_mov_cbte ON movimiento(comprobante_id);
CREATE TABLE IF NOT EXISTS bitacora (
  entrada INTEGER PRIMARY KEY AUTOINCREMENT, momento TEXT NOT NULL,
  usuario TEXT NOT NULL, accion TEXT NOT NULL, agregado TEXT NOT NULL,
  agregado_id TEXT NOT NULL, detalle TEXT NOT NULL,
  hash_previo TEXT NOT NULL, hash_actual TEXT NOT NULL);
CREATE TABLE IF NOT EXISTS outbox_evento (
  id TEXT PRIMARY KEY, agregado TEXT NOT NULL, evento TEXT NOT NULL,
  payload TEXT NOT NULL, estado_envio TEXT NOT NULL DEFAULT 'pendiente',
  creado_en TEXT NOT NULL);
CREATE TABLE IF NOT EXISTS activo_fijo (
  id TEXT PRIMARY KEY, nombre TEXT NOT NULL, cuenta_activo TEXT NOT NULL,
  cuenta_dep_acumulada TEXT NOT NULL, cuenta_gasto TEXT NOT NULL, centro TEXT,
  valor_inicial INTEGER NOT NULL, vida_util_meses INTEGER NOT NULL,
  depreciacion_mensual INTEGER NOT NULL, alta_fecha TEXT NOT NULL,
  activo INTEGER NOT NULL DEFAULT 1);
CREATE TABLE IF NOT EXISTS conciliacion_pendiente (
  id TEXT PRIMARY KEY, periodo_id TEXT NOT NULL, descripcion TEXT NOT NULL,
  importe INTEGER NOT NULL, clasificada INTEGER NOT NULL DEFAULT 0);
CREATE TABLE IF NOT EXISTS cierre_paso (
  id TEXT PRIMARY KEY, ejercicio_id TEXT NOT NULL, mes INTEGER NOT NULL DEFAULT 0,
  paso TEXT NOT NULL, estado TEXT NOT NULL, evidencia TEXT NOT NULL DEFAULT '',
  ejecutado_en TEXT NOT NULL, UNIQUE (ejercicio_id, paso, mes));
CREATE TABLE IF NOT EXISTS sync_paquete (
  uuid TEXT PRIMARY KEY, importado_en TEXT NOT NULL);
CREATE TABLE IF NOT EXISTS nota_diferencia (
  id TEXT PRIMARY KEY, paquete_uuid TEXT NOT NULL, comprobante_ref TEXT NOT NULL,
  moneda TEXT NOT NULL, tasa_paquete INTEGER NOT NULL, tasa_servidor INTEGER NOT NULL,
  delta_cup INTEGER NOT NULL, creado_en TEXT NOT NULL);
`},
        {"0002_facturacion.sql", `
-- Facturación y tesorería (facturacion.feature · RF-010, RF-012, RN-05, RN-13).
CREATE TABLE IF NOT EXISTS serie_factura (
  codigo TEXT PRIMARY KEY, tipo TEXT NOT NULL CHECK (tipo IN ('venta','compra')),
  territorio TEXT NOT NULL, estado TEXT NOT NULL DEFAULT 'activa');
CREATE TABLE IF NOT EXISTS producto (
  codigo TEXT PRIMARY KEY, nombre TEXT NOT NULL, unidad TEXT NOT NULL,
  precio INTEGER NOT NULL, moneda TEXT NOT NULL DEFAULT 'CUP',
  cuenta_ingreso TEXT NOT NULL, cuenta_compra TEXT NOT NULL);
CREATE TABLE IF NOT EXISTS factura (
  id TEXT PRIMARY KEY,
  empresa_id TEXT NOT NULL REFERENCES empresa(id),
  tipo TEXT NOT NULL CHECK (tipo IN ('venta','compra')),
  serie TEXT NOT NULL REFERENCES serie_factura(codigo),
  numero INTEGER NOT NULL,
  tercero TEXT NOT NULL REFERENCES tercero(codigo),
  fecha TEXT NOT NULL, vence TEXT NOT NULL,
  moneda TEXT NOT NULL, condicion TEXT NOT NULL DEFAULT 'credito'
    CHECK (condicion IN ('credito','contado')),
  estado TEXT NOT NULL CHECK (estado IN ('emitida','parcial','cobrada','pagada','anulada')),
  total INTEGER NOT NULL, total_cup INTEGER NOT NULL,
  comprobante_id TEXT NOT NULL REFERENCES comprobante(id),
  descripcion TEXT NOT NULL DEFAULT '',
  usuario_id TEXT NOT NULL, creado_en TEXT NOT NULL,
  -- RN-05: consecutiva sin huecos dentro de la serie (única, aun anulada).
  UNIQUE (serie, numero));
CREATE INDEX IF NOT EXISTS idx_factura_tercero ON factura(tercero);
CREATE INDEX IF NOT EXISTS idx_factura_estado ON factura(estado);
CREATE TABLE IF NOT EXISTS factura_linea (
  id TEXT PRIMARY KEY, factura_id TEXT NOT NULL REFERENCES factura(id) ON DELETE CASCADE,
  linea INTEGER NOT NULL, producto TEXT NOT NULL, descripcion TEXT NOT NULL,
  cantidad INTEGER NOT NULL, precio INTEGER NOT NULL, importe INTEGER NOT NULL);
CREATE TABLE IF NOT EXISTS cobro (
  id TEXT PRIMARY KEY, factura_id TEXT NOT NULL REFERENCES factura(id),
  fecha TEXT NOT NULL, importe INTEGER NOT NULL, moneda TEXT NOT NULL,
  medio TEXT NOT NULL CHECK (medio IN ('caja_cup','caja_usd','banco_cup','banco_mlc')),
  tasa INTEGER NOT NULL DEFAULT 100, importe_cup INTEGER NOT NULL,
  comprobante_id TEXT NOT NULL REFERENCES comprobante(id),
  usuario_id TEXT NOT NULL, creado_en TEXT NOT NULL);
CREATE INDEX IF NOT EXISTS idx_cobro_factura ON cobro(factura_id);
`},
        {"0003_indices_perf.sql", `
-- Índices de rendimiento (FASE 3: EXPLAIN QUERY PLAN sobre el escenario piloto).
-- Panel y cierres filtran por ejercicio; listados de facturas por fecha.
CREATE INDEX IF NOT EXISTS idx_comprobante_ejercicio ON comprobante(ejercicio_id);
CREATE INDEX IF NOT EXISTS idx_comprobante_periodo ON comprobante(periodo_id);
CREATE INDEX IF NOT EXISTS idx_factura_fecha ON factura(fecha);
CREATE INDEX IF NOT EXISTS idx_factura_estado_fecha ON factura(estado, fecha);
`},
        {"0004_minfp_aft_seguridad.sql", `
-- v0.2.0 · Bloque A (seguridad) + Bloque B (MINFP + AFT).

-- Autenticación real: hash PHC argon2id + política de clave inicial.
ALTER TABLE usuario ADD COLUMN hash_clave TEXT NOT NULL DEFAULT '';
ALTER TABLE usuario ADD COLUMN debe_cambiar_clave INTEGER NOT NULL DEFAULT 0;
ALTER TABLE usuario ADD COLUMN intentos_fallidos INTEGER NOT NULL DEFAULT 0;
ALTER TABLE usuario ADD COLUMN bloqueado_hasta TEXT NOT NULL DEFAULT '';

-- Sesiones persistidas: el token vive solo en la cookie HttpOnly; aquí se
-- guarda su SHA-256. Revocable por logout y expiración.
CREATE TABLE IF NOT EXISTS sesion (
  hash_token TEXT PRIMARY KEY,
  usuario_id TEXT NOT NULL REFERENCES usuario(id),
  csrf TEXT NOT NULL,
  creado_en TEXT NOT NULL,
  expira_en TEXT NOT NULL,
  revocada INTEGER NOT NULL DEFAULT 0);
CREATE INDEX IF NOT EXISTS idx_sesion_usuario ON sesion(usuario_id);
CREATE INDEX IF NOT EXISTS idx_sesion_expira ON sesion(expira_en);

-- Catálogo oficial MINFP (RES-494/16) versionado, firmado y con vigencia.
CREATE TABLE IF NOT EXISTS minfp_version (
  id TEXT PRIMARY KEY, version TEXT NOT NULL UNIQUE,
  firma TEXT NOT NULL, vigente_desde TEXT NOT NULL, vigente_hasta TEXT,
  creado_en TEXT NOT NULL);
CREATE INDEX IF NOT EXISTS idx_minfp_vigente ON minfp_version(vigente_desde);
CREATE TABLE IF NOT EXISTS minfp_grupo (
  version_id TEXT NOT NULL REFERENCES minfp_version(id),
  codigo TEXT NOT NULL, nombre TEXT NOT NULL,
  nivel INTEGER NOT NULL DEFAULT 1, verificado INTEGER NOT NULL DEFAULT 1,
  PRIMARY KEY (version_id, codigo));

-- Submayor AFT: el activo muta solo dentro de la transacción de su
-- movimiento; la historia completa vive en aft_movimiento (solo anexión).
ALTER TABLE activo_fijo ADD COLUMN codigo TEXT NOT NULL DEFAULT '';
ALTER TABLE activo_fijo ADD COLUMN tipo TEXT NOT NULL DEFAULT 'Equipos';
ALTER TABLE activo_fijo ADD COLUMN estado TEXT NOT NULL DEFAULT 'vigente'
  CHECK (estado IN ('vigente','baja'));
ALTER TABLE activo_fijo ADD COLUMN fecha_baja TEXT;
ALTER TABLE activo_fijo ADD COLUMN dep_acumulada INTEGER NOT NULL DEFAULT 0;
CREATE UNIQUE INDEX IF NOT EXISTS idx_af_codigo ON activo_fijo(codigo) WHERE codigo != '';
CREATE INDEX IF NOT EXISTS idx_af_estado ON activo_fijo(estado);
CREATE TABLE IF NOT EXISTS aft_movimiento (
  id TEXT PRIMARY KEY,
  activo_id TEXT NOT NULL REFERENCES activo_fijo(id),
  tipo TEXT NOT NULL CHECK (tipo IN ('alta','traslado','depreciacion','baja')),
  fecha TEXT NOT NULL,
  centro_origen TEXT NOT NULL DEFAULT '',
  centro_destino TEXT NOT NULL DEFAULT '',
  importe INTEGER NOT NULL DEFAULT 0,
  dep_acumulada INTEGER NOT NULL DEFAULT 0,
  comprobante_id TEXT REFERENCES comprobante(id),
  detalle TEXT NOT NULL DEFAULT '',
  usuario_id TEXT NOT NULL, creado_en TEXT NOT NULL);
CREATE INDEX IF NOT EXISTS idx_aftm_activo ON aft_movimiento(activo_id);
CREATE INDEX IF NOT EXISTS idx_aftm_tipo_fecha ON aft_movimiento(tipo, fecha);
`},
        {"0005_inventario.sql", `
-- v0.2.0 · Bloque C: Inventarios y kardex a costo promedio ponderado móvil
-- (inventario.feature · RF-013, RF-014, RN-10). El kardex es de solo
-- anexión: cada línea congela existencia y costo DESPUÉS del movimiento.

CREATE TABLE IF NOT EXISTS inv_almacen (
  codigo TEXT PRIMARY KEY, nombre TEXT NOT NULL);
CREATE TABLE IF NOT EXISTS inv_articulo (
  codigo TEXT PRIMARY KEY, nombre TEXT NOT NULL, unidad TEXT NOT NULL,
  almacen TEXT NOT NULL REFERENCES inv_almacen(codigo),
  cuenta_inventario TEXT NOT NULL, cuenta_gasto TEXT NOT NULL,
  centro TEXT NOT NULL DEFAULT '',
  existencia INTEGER NOT NULL DEFAULT 0 CHECK (existencia >= 0),
  costo_promedio INTEGER NOT NULL DEFAULT 0);
CREATE INDEX IF NOT EXISTS idx_inv_art_almacen ON inv_articulo(almacen);
CREATE TABLE IF NOT EXISTS inv_movimiento (
  id TEXT PRIMARY KEY,
  articulo TEXT NOT NULL REFERENCES inv_articulo(codigo),
  tipo TEXT NOT NULL CHECK (tipo IN ('entrada','salida','ajuste')),
  fecha TEXT NOT NULL,
  cantidad INTEGER NOT NULL,
  costo_unitario INTEGER NOT NULL DEFAULT 0,
  importe INTEGER NOT NULL DEFAULT 0,
  existencia_despues INTEGER NOT NULL,
  costo_prom_despues INTEGER NOT NULL,
  comprobante_id TEXT REFERENCES comprobante(id),
  detalle TEXT NOT NULL DEFAULT '',
  usuario_id TEXT NOT NULL, aprobado_por TEXT NOT NULL DEFAULT '',
  creado_en TEXT NOT NULL);
CREATE INDEX IF NOT EXISTS idx_inv_mov_articulo ON inv_movimiento(articulo);
CREATE INDEX IF NOT EXISTS idx_inv_mov_fecha ON inv_movimiento(fecha);
CREATE INDEX IF NOT EXISTS idx_inv_mov_tipo_fecha ON inv_movimiento(tipo, fecha);

-- Ajuste por conteo físico: doble aprobación (escenario 4). El estado
-- pendiente NO toca existencias; al aprobarse se emite el comprobante de la
-- diferencia y el kardex registra el ajuste valorizado.
CREATE TABLE IF NOT EXISTS inv_ajuste (
  id TEXT PRIMARY KEY,
  articulo TEXT NOT NULL REFERENCES inv_articulo(codigo),
  fecha TEXT NOT NULL,
  existencia_libro INTEGER NOT NULL,
  existencia_fisica INTEGER NOT NULL CHECK (existencia_fisica >= 0),
  diferencia INTEGER NOT NULL,
  importe INTEGER NOT NULL DEFAULT 0,
  estado TEXT NOT NULL DEFAULT 'pendiente' CHECK (estado IN ('pendiente','aprobado')),
  comprobante_id TEXT REFERENCES comprobante(id),
  solicitado_por TEXT NOT NULL,
  aprobado_por TEXT NOT NULL DEFAULT '',
  motivo TEXT NOT NULL DEFAULT '',
  creado_en TEXT NOT NULL, aprobado_en TEXT NOT NULL DEFAULT '');
CREATE INDEX IF NOT EXISTS idx_inv_ajuste_estado ON inv_ajuste(estado);
CREATE INDEX IF NOT EXISTS idx_inv_ajuste_articulo ON inv_ajuste(articulo);
`},
        {"0006_nomina.sql", `
-- v0.2.0 · Bloque D: Nómina cubana con catálogo firmado y Ley 149/2022.
-- Los datos personales de identidad (nombre completo y carnet) se guardan
-- CIFRADOS con AES-256-GCM (BLOB opaco; la clave vive fuera de la base).

CREATE TABLE IF NOT EXISTS nom_trabajador (
  id TEXT PRIMARY KEY,
  codigo TEXT NOT NULL UNIQUE,
  nombre_cifrado BLOB NOT NULL,
  ci_cifrada BLOB NOT NULL,
  cargo TEXT NOT NULL, centro TEXT NOT NULL,
  salario_basico INTEGER NOT NULL CHECK (salario_basico >= 0),
  estado TEXT NOT NULL DEFAULT 'activo' CHECK (estado IN ('activo','inactivo')),
  creado_en TEXT NOT NULL);
CREATE INDEX IF NOT EXISTS idx_nom_trab_estado ON nom_trabajador(estado);
CREATE TABLE IF NOT EXISTS nom_concepto (
  codigo TEXT PRIMARY KEY, nombre TEXT NOT NULL,
  tipo TEXT NOT NULL CHECK (tipo IN ('devengo','retencion')),
  base TEXT NOT NULL DEFAULT 'salario_basico',
  cuenta_gasto TEXT NOT NULL DEFAULT '', cuenta_pasivo TEXT NOT NULL DEFAULT '',
  firma TEXT NOT NULL);
CREATE TABLE IF NOT EXISTS nom_tasa (
  id TEXT PRIMARY KEY,
  concepto TEXT NOT NULL REFERENCES nom_concepto(codigo),
  vigente_desde TEXT NOT NULL, tasa_bp INTEGER NOT NULL CHECK (tasa_bp >= 0),
  firma TEXT NOT NULL, creado_en TEXT NOT NULL,
  UNIQUE (concepto, vigente_desde));
CREATE INDEX IF NOT EXISTS idx_nom_tasa_vigente ON nom_tasa(concepto, vigente_desde);
CREATE TABLE IF NOT EXISTS nom_nomina (
  id TEXT PRIMARY KEY,
  ejercicio_id TEXT NOT NULL REFERENCES ejercicio(id),
  periodo_id TEXT NOT NULL REFERENCES periodo(id),
  anio INTEGER NOT NULL, mes INTEGER NOT NULL,
  estado TEXT NOT NULL DEFAULT 'procesada' CHECK (estado IN ('procesada','contabilizada')),
  total_devengado INTEGER NOT NULL DEFAULT 0,
  total_retenciones INTEGER NOT NULL DEFAULT 0,
  total_neto INTEGER NOT NULL DEFAULT 0,
  comprobante_id TEXT REFERENCES comprobante(id),
  procesada_por TEXT NOT NULL, procesada_en TEXT NOT NULL,
  UNIQUE (anio, mes));
CREATE TABLE IF NOT EXISTS nom_linea (
  id TEXT PRIMARY KEY,
  nomina_id TEXT NOT NULL REFERENCES nom_nomina(id) ON DELETE CASCADE,
  trabajador TEXT NOT NULL REFERENCES nom_trabajador(id),
  centro TEXT NOT NULL,
  devengado INTEGER NOT NULL, retenciones INTEGER NOT NULL, neto INTEGER NOT NULL,
  detalle TEXT NOT NULL DEFAULT '');
CREATE INDEX IF NOT EXISTS idx_nom_linea_nomina ON nom_linea(nomina_id);

-- Ley 149/2022: registro de accesos a datos personales (finalidad exigida).
CREATE TABLE IF NOT EXISTS nom_acceso_datos (
  id TEXT PRIMARY KEY, usuario TEXT NOT NULL,
  finalidad TEXT NOT NULL, registros INTEGER NOT NULL, creado_en TEXT NOT NULL);
CREATE INDEX IF NOT EXISTS idx_nom_acceso_usuario ON nom_acceso_datos(usuario);
`},
}

func (d *DB) migrar() error {
        if _, err := d.db.Exec(`CREATE TABLE IF NOT EXISTS _migraciones (
                nombre TEXT PRIMARY KEY, aplicada_en TEXT NOT NULL)`); err != nil {
                return err
        }
        for _, m := range migraciones {
                var existe string
                err := d.db.QueryRow(`SELECT nombre FROM _migraciones WHERE nombre = ?`, m.nombre).Scan(&existe)
                if err == nil {
                        continue // ya aplicada: idempotente
                }
                tx, err := d.db.Begin()
                if err != nil {
                        return err
                }
                if _, err := tx.Exec(m.sql); err != nil {
                        _ = tx.Rollback() // ya retornamos con error
                        return fmt.Errorf("migración %s: %w", m.nombre, err)
                }
                if _, err := tx.Exec(`INSERT INTO _migraciones (nombre, aplicada_en) VALUES (?, ?)`,
                        m.nombre, time.Now().Format(time.RFC3339)); err != nil {
                        _ = tx.Rollback() // ya retornamos con error
                        return err
                }
                if err := tx.Commit(); err != nil {
                        return err
                }
        }
        return nil
}

// ---------------------------------------------------------------------------
// Implementación del puerto Almacen.
// ---------------------------------------------------------------------------

// DB — type forma parte del contrato del paquete (ver D4).
type DB struct{ db *sql.DB }

// asegurar error común de "no encontrado".
var errNoHay = sql.ErrNoRows

// Tx ejecuta fn dentro de una transacción atómica.
func (d *DB) Tx(ctx context.Context, fn func(tx puertos.AlmacenTx) error) error {
        tx, err := d.db.BeginTx(ctx, nil)
        if err != nil {
                return err
        }
        if err := fn(&txDB{tx: tx}); err != nil {
                _ = tx.Rollback() // ya retornamos con error
                return err
        }
        return tx.Commit()
}

// EmpresaActual devuelve id y nombre de la empresa activa.
func (d *DB) EmpresaActual(ctx context.Context) (string, string, error) {
        var id, nombre string
        err := d.db.QueryRowContext(ctx, `SELECT id, nombre FROM empresa LIMIT 1`).Scan(&id, &nombre)
        if err != nil {
                return "", "", err
        }
        return id, nombre, nil
}

// Usuarios lista los usuarios del sistema.
func (d *DB) Usuarios(ctx context.Context) ([]dominio.Usuario, error) {
        filas, err := d.db.QueryContext(ctx, `SELECT id, nombre, rol FROM usuario ORDER BY nombre`)
        if err != nil {
                return nil, err
        }
        defer func() { _ = filas.Close() }()
        var us []dominio.Usuario
        for filas.Next() {
                var u dominio.Usuario
                if err := filas.Scan(&u.ID, &u.Nombre, &u.Rol); err != nil {
                        return nil, err
                }
                us = append(us, u)
        }
        return us, filas.Err()
}

// UsuarioPorNombre resuelve la identidad por nombre de inicio.
func (d *DB) UsuarioPorNombre(ctx context.Context, nombre string) (dominio.Usuario, error) {
        var u dominio.Usuario
        err := d.db.QueryRowContext(ctx, `SELECT id, nombre, rol FROM usuario WHERE nombre = ?`, nombre).
                Scan(&u.ID, &u.Nombre, &u.Rol)
        return u, err
}

// Cuentas devuelve el catálogo completo.
func (d *DB) Cuentas(ctx context.Context) ([]dominio.Cuenta, error) {
        filas, err := d.db.QueryContext(ctx, `SELECT codigo, nombre, naturaleza, clase, nivel,
                COALESCE(padre,''), imputable, exige_tercero, exige_centro, vigente_desde, COALESCE(vigente_hasta,'')
                FROM cuenta ORDER BY codigo`)
        if err != nil {
                return nil, err
        }
        defer func() { _ = filas.Close() }()
        var cs []dominio.Cuenta
        for filas.Next() {
                var c dominio.Cuenta
                var imp, ter, cen int
                if err := filas.Scan(&c.Codigo, &c.Nombre, &c.Naturaleza, &c.Clase, &c.Nivel,
                        &c.Padre, &imp, &ter, &cen, &c.VigenteDesde, &c.VigenteHasta); err != nil {
                        return nil, err
                }
                c.Imputable, c.ExigeTercero, c.ExigeCentro = imp == 1, ter == 1, cen == 1
                cs = append(cs, c)
        }
        return cs, filas.Err()
}

// CuentaPorCodigo resuelve una cuenta del catálogo firmado.
func (d *DB) CuentaPorCodigo(ctx context.Context, codigo string) (dominio.Cuenta, error) {
        var c dominio.Cuenta
        var imp, ter, cen int
        err := d.db.QueryRowContext(ctx, `SELECT codigo, nombre, naturaleza, clase, nivel,
                COALESCE(padre,''), imputable, exige_tercero, exige_centro, vigente_desde, COALESCE(vigente_hasta,'')
                FROM cuenta WHERE codigo = ?`, codigo).
                Scan(&c.Codigo, &c.Nombre, &c.Naturaleza, &c.Clase, &c.Nivel,
                        &c.Padre, &imp, &ter, &cen, &c.VigenteDesde, &c.VigenteHasta)
        if err != nil {
                return c, err
        }
        c.Imputable, c.ExigeTercero, c.ExigeCentro = imp == 1, ter == 1, cen == 1
        return c, nil
}

// Terceros lista clientes, proveedores y organismos.
func (d *DB) Terceros(ctx context.Context) ([]dominio.Tercero, error) {
        filas, err := d.db.QueryContext(ctx, `SELECT codigo, nombre, tipo FROM tercero ORDER BY nombre`)
        if err != nil {
                return nil, err
        }
        defer func() { _ = filas.Close() }()
        var ts []dominio.Tercero
        for filas.Next() {
                var t dominio.Tercero
                if err := filas.Scan(&t.Codigo, &t.Nombre, &t.Tipo); err != nil {
                        return nil, err
                }
                ts = append(ts, t)
        }
        return ts, filas.Err()
}

// Centros lista los centros de costo.
func (d *DB) Centros(ctx context.Context) ([]dominio.CentroCosto, error) {
        filas, err := d.db.QueryContext(ctx, `SELECT codigo, nombre FROM centro_costo ORDER BY codigo`)
        if err != nil {
                return nil, err
        }
        defer func() { _ = filas.Close() }()
        var cs []dominio.CentroCosto
        for filas.Next() {
                var c dominio.CentroCosto
                if err := filas.Scan(&c.Codigo, &c.Nombre); err != nil {
                        return nil, err
                }
                cs = append(cs, c)
        }
        return cs, filas.Err()
}

// Tasas devuelve el historial completo (nunca se edita).
func (d *DB) Tasas(ctx context.Context) ([]dominio.TasaCambio, error) {
        filas, err := d.db.QueryContext(ctx, `SELECT id, moneda, fecha_desde, tasa, fuente, ambito
                FROM tipo_cambio ORDER BY moneda, fecha_desde`)
        if err != nil {
                return nil, err
        }
        defer func() { _ = filas.Close() }()
        var ts []dominio.TasaCambio
        for filas.Next() {
                var t dominio.TasaCambio
                if err := filas.Scan(&t.ID, &t.Moneda, &t.FechaDesde, &t.Tasa, &t.Fuente, &t.Ambito); err != nil {
                        return nil, err
                }
                ts = append(ts, t)
        }
        return ts, filas.Err()
}

// TasaVigente resuelve la tasa de la moneda a una fecha (INV-TASA).
func (d *DB) TasaVigente(ctx context.Context, moneda, fecha string) (dominio.TasaCambio, error) {
        var t dominio.TasaCambio
        err := d.db.QueryRowContext(ctx, `SELECT id, moneda, fecha_desde, tasa, fuente, ambito
                FROM tipo_cambio WHERE moneda = ? AND fecha_desde <= ?
                ORDER BY fecha_desde DESC LIMIT 1`, moneda, fecha).
                Scan(&t.ID, &t.Moneda, &t.FechaDesde, &t.Tasa, &t.Fuente, &t.Ambito)
        return t, err
}

// Ejercicios lista los años fiscales.
func (d *DB) Ejercicios(ctx context.Context) ([]dominio.Ejercicio, error) {
        filas, err := d.db.QueryContext(ctx, `SELECT id, anio, estado, COALESCE(sello,'') FROM ejercicio ORDER BY anio DESC`)
        if err != nil {
                return nil, err
        }
        defer func() { _ = filas.Close() }()
        var es []dominio.Ejercicio
        for filas.Next() {
                var e dominio.Ejercicio
                if err := filas.Scan(&e.ID, &e.Anio, &e.Estado, &e.Sello); err != nil {
                        return nil, err
                }
                es = append(es, e)
        }
        return es, filas.Err()
}

// EjercicioPorID resuelve un ejercicio por identificador.
func (d *DB) EjercicioPorID(ctx context.Context, id string) (dominio.Ejercicio, error) {
        var e dominio.Ejercicio
        err := d.db.QueryRowContext(ctx, `SELECT id, anio, estado, COALESCE(sello,'') FROM ejercicio WHERE id = ?`, id).
                Scan(&e.ID, &e.Anio, &e.Estado, &e.Sello)
        return e, err
}

// EjercicioPorAnio resuelve un ejercicio por año.
func (d *DB) EjercicioPorAnio(ctx context.Context, anio int) (dominio.Ejercicio, error) {
        var e dominio.Ejercicio
        err := d.db.QueryRowContext(ctx, `SELECT id, anio, estado, COALESCE(sello,'') FROM ejercicio WHERE anio = ?`, anio).
                Scan(&e.ID, &e.Anio, &e.Estado, &e.Sello)
        return e, err
}

// Periodos lista los 12 meses de un ejercicio.
func (d *DB) Periodos(ctx context.Context, ejercicioID string) ([]dominio.Periodo, error) {
        filas, err := d.db.QueryContext(ctx, `SELECT id, ejercicio_id, mes, estado FROM periodo
                WHERE ejercicio_id = ? ORDER BY mes`, ejercicioID)
        if err != nil {
                return nil, err
        }
        defer func() { _ = filas.Close() }()
        var ps []dominio.Periodo
        for filas.Next() {
                var p dominio.Periodo
                if err := filas.Scan(&p.ID, &p.EjercicioID, &p.Mes, &p.Estado); err != nil {
                        return nil, err
                }
                ps = append(ps, p)
        }
        return ps, filas.Err()
}

// PeriodoPorID resuelve período y ejercicio.
func (d *DB) PeriodoPorID(ctx context.Context, id string) (dominio.Periodo, dominio.Ejercicio, error) {
        var p dominio.Periodo
        var e dominio.Ejercicio
        err := d.db.QueryRowContext(ctx, `SELECT p.id, p.ejercicio_id, p.mes, p.estado,
                e.id, e.anio, e.estado, COALESCE(e.sello,'')
                FROM periodo p JOIN ejercicio e ON e.id = p.ejercicio_id WHERE p.id = ?`, id).
                Scan(&p.ID, &p.EjercicioID, &p.Mes, &p.Estado, &e.ID, &e.Anio, &e.Estado, &e.Sello)
        return p, e, err
}

// PeriodoPorFecha resuelve el período que contiene la fecha.
func (d *DB) PeriodoPorFecha(ctx context.Context, fecha string) (dominio.Periodo, dominio.Ejercicio, error) {
        var p dominio.Periodo
        var e dominio.Ejercicio
        // Ejercicio activo cuyo rango cubre la fecha; el MVP opera un ejercicio.
        err := d.db.QueryRowContext(ctx, `SELECT p.id, p.ejercicio_id, p.mes, p.estado,
                e.id, e.anio, e.estado, COALESCE(e.sello,'')
                FROM periodo p JOIN ejercicio e ON e.id = p.ejercicio_id
                WHERE ? BETWEEN printf('%d-01-01', e.anio) AND printf('%d-12-31', e.anio)
                  AND p.mes = CAST(substr(?, 6, 2) AS INTEGER)
                ORDER BY e.anio DESC LIMIT 1`, fecha, fecha).
                Scan(&p.ID, &p.EjercicioID, &p.Mes, &p.Estado, &e.ID, &e.Anio, &e.Estado, &e.Sello)
        return p, e, err
}

const columnasComprobante = `c.id, c.empresa_id, c.tipo, c.numero_secuencial, c.fecha, c.periodo_id,
        c.ejercicio_id, c.estado, COALESCE(c.contraparte_de,''), COALESCE(c.descripcion,''),
        c.moneda, c.usuario_id, COALESCE(c.sello,''), c.creado_en`

func (d *DB) escanearComprobante(fila interface{ Scan(destinos ...any) error }) (dominio.Comprobante, error) {
        var c dominio.Comprobante
        err := fila.Scan(&c.ID, &c.EmpresaID, &c.Tipo, &c.NumeroSecuencial, &c.Fecha, &c.PeriodoID,
                &c.EjercicioID, &c.Estado, &c.ContraparteDe, &c.Descripcion,
                &c.Moneda, &c.UsuarioID, &c.Sello, &c.CreadoEn)
        return c, err
}

func (d *DB) cargarMovimientos(ctx context.Context, c *dominio.Comprobante) error {
        filas, err := d.db.QueryContext(ctx, `SELECT id, comprobante_id, linea, cuenta,
                COALESCE(tercero,''), COALESCE(centro,''), moneda, debito, credito, tasa, debito_cup, credito_cup
                FROM movimiento WHERE comprobante_id = ? ORDER BY linea`, c.ID)
        if err != nil {
                return err
        }
        defer func() { _ = filas.Close() }()
        c.Movimientos = nil
        for filas.Next() {
                var m dominio.Movimiento
                if err := filas.Scan(&m.ID, &m.ComprobanteID, &m.Linea, &m.Cuenta,
                        &m.Tercero, &m.Centro, &m.Moneda, &m.Debito, &m.Credito, &m.Tasa,
                        &m.DebitoCUP, &m.CreditoCUP); err != nil {
                        return err
                }
                c.Movimientos = append(c.Movimientos, m)
        }
        return filas.Err()
}

// ComprobantePorID carga el agregado con sus movimientos.
func (d *DB) ComprobantePorID(ctx context.Context, id string) (dominio.Comprobante, error) {
        c, err := d.escanearComprobante(d.db.QueryRowContext(ctx,
                `SELECT `+columnasComprobante+` FROM comprobante c WHERE c.id = ?`, id))
        if err != nil {
                return c, err
        }
        return c, d.cargarMovimientos(ctx, &c)
}

// ComprobantePorEtiqueta resuelve por etiqueta humana (CB-2026-0451).
func (d *DB) ComprobantePorEtiqueta(ctx context.Context, etiqueta string) (dominio.Comprobante, error) {
        // CB-2026-0451 -> tipo operaciones, año 2026, número 451.
        partes := strings.Split(etiqueta, "-")
        if len(partes) != 3 {
                return dominio.Comprobante{}, errNoHay
        }
        pref := map[string]dominio.TipoComprobante{
                "CB": dominio.TOperaciones, "CI": dominio.TCierre, "CT": dominio.TContrapartida,
                "AP": dominio.TApertura, "AJ": dominio.TAjuste,
        }[partes[0]]
        var anio, numero int
        _, _ = fmt.Sscanf(partes[1], "%d", &anio)   // etiqueta canónica CB-2026-0451
        _, _ = fmt.Sscanf(partes[2], "%d", &numero) // 0 si no parsea: la búsqueda no coincide
        c, err := d.escanearComprobante(d.db.QueryRowContext(ctx,
                `SELECT `+columnasComprobante+` FROM comprobante c
                JOIN ejercicio e ON e.id = c.ejercicio_id
                WHERE c.tipo = ? AND e.anio = ? AND c.numero_secuencial = ?`, string(pref), anio, numero))
        if err != nil {
                return c, err
        }
        return c, d.cargarMovimientos(ctx, &c)
}

// Comprobantes lista según el filtro de la UI.
func (d *DB) Comprobantes(ctx context.Context, f puertos.FiltroComprobantes) ([]dominio.Comprobante, error) {
        where := []string{"1=1"}
        args := []any{}
        if f.Desde != "" {
                where = append(where, "c.fecha >= ?")
                args = append(args, f.Desde)
        }
        if f.Hasta != "" {
                where = append(where, "c.fecha <= ?")
                args = append(args, f.Hasta)
        }
        if f.Tipo != "" {
                where = append(where, "c.tipo = ?")
                args = append(args, f.Tipo)
        }
        if f.Estado != "" {
                where = append(where, "c.estado = ?")
                args = append(args, f.Estado)
        }
        if f.Cuenta != "" {
                where = append(where, "c.id IN (SELECT comprobante_id FROM movimiento WHERE cuenta = ?)")
                args = append(args, f.Cuenta)
        }
        limite := f.Limite
        if limite <= 0 {
                limite = 200
        }
        consulta := `SELECT ` + columnasComprobante + ` FROM comprobante c WHERE ` +
                strings.Join(where, " AND ") + ` ORDER BY c.fecha DESC, c.numero_secuencial DESC LIMIT ` +
                strconv.Itoa(limite)
        filas, err := d.db.QueryContext(ctx, consulta, args...)
        if err != nil {
                return nil, err
        }
        defer func() { _ = filas.Close() }()
        var cbs []dominio.Comprobante
        for filas.Next() {
                c, err := d.escanearComprobante(filas)
                if err != nil {
                        return nil, err
                }
                cbs = append(cbs, c)
        }
        if err := filas.Err(); err != nil {
                return nil, err
        }
        for i := range cbs {
                if err := d.cargarMovimientos(ctx, &cbs[i]); err != nil {
                        return nil, err
                }
        }
        return cbs, nil
}

// Bitacora devuelve la cadena completa de auditoría.
func (d *DB) Bitacora(ctx context.Context) ([]dominio.EntradaBitacora, error) {
        filas, err := d.db.QueryContext(ctx, `SELECT entrada, momento, usuario, accion, agregado,
                COALESCE(agregado_id,''), detalle, hash_previo, hash_actual FROM bitacora ORDER BY entrada`)
        if err != nil {
                return nil, err
        }
        defer func() { _ = filas.Close() }()
        var es []dominio.EntradaBitacora
        for filas.Next() {
                var e dominio.EntradaBitacora
                if err := filas.Scan(&e.Entrada, &e.Momento, &e.UsuarioID, &e.Accion, &e.Agregado,
                        &e.AgregadoID, &e.Detalle, &e.HashPrevio, &e.HashActual); err != nil {
                        return nil, err
                }
                es = append(es, e)
        }
        return es, filas.Err()
}

// OutboxPendientes cuenta eventos por sincronizar.
func (d *DB) OutboxPendientes(ctx context.Context) (int, error) {
        var n int
        err := d.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM outbox_evento WHERE estado_envio = 'pendiente'`).Scan(&n)
        return n, err
}

// ActivosFijos lista todos los activos.
func (d *DB) ActivosFijos(ctx context.Context) ([]puertos.ActivoFijo, error) {
        return d.activos(ctx, false)
}

// ActivosFijosVigentes lista los activos no dados de baja.
func (d *DB) ActivosFijosVigentes(ctx context.Context) ([]puertos.ActivoFijo, error) {
        return d.activos(ctx, true)
}

func (d *DB) activos(ctx context.Context, soloVigentes bool) ([]puertos.ActivoFijo, error) {
        q := `SELECT id, COALESCE(codigo,''), nombre, COALESCE(tipo,'Equipos'), cuenta_activo,
                cuenta_dep_acumulada, cuenta_gasto, COALESCE(centro,''),
                valor_inicial, vida_util_meses, depreciacion_mensual, alta_fecha,
                COALESCE(estado,'vigente'), COALESCE(fecha_baja,''), COALESCE(dep_acumulada,0)
                FROM activo_fijo`
        if soloVigentes {
                q += ` WHERE estado = 'vigente'`
        }
        filas, err := d.db.QueryContext(ctx, q)
        if err != nil {
                return nil, err
        }
        defer func() { _ = filas.Close() }()
        var as []puertos.ActivoFijo
        for filas.Next() {
                var a puertos.ActivoFijo
                if err := filas.Scan(&a.ID, &a.Codigo, &a.Nombre, &a.Tipo, &a.CuentaActivo,
                        &a.CuentaDepAcumulada, &a.CuentaGasto, &a.Centro, &a.ValorInicial,
                        &a.VidaUtilMeses, &a.DepreciacionMensual, &a.AltaFecha, &a.Estado,
                        &a.FechaBaja, &a.DepAcumulada); err != nil {
                        return nil, err
                }
                as = append(as, a)
        }
        return as, filas.Err()
}

// ActivoFijoPorID — búsqueda por clave primaria (EXPLAIN: SEARCH por PK).
func (d *DB) ActivoFijoPorID(ctx context.Context, id string) (puertos.ActivoFijo, error) {
        var a puertos.ActivoFijo
        err := d.db.QueryRowContext(ctx, `SELECT id, COALESCE(codigo,''), nombre, COALESCE(tipo,'Equipos'),
                cuenta_activo, cuenta_dep_acumulada, cuenta_gasto, COALESCE(centro,''),
                valor_inicial, vida_util_meses, depreciacion_mensual, alta_fecha,
                COALESCE(estado,'vigente'), COALESCE(fecha_baja,''), COALESCE(dep_acumulada,0)
                FROM activo_fijo WHERE id = ?`, id).
                Scan(&a.ID, &a.Codigo, &a.Nombre, &a.Tipo, &a.CuentaActivo, &a.CuentaDepAcumulada,
                        &a.CuentaGasto, &a.Centro, &a.ValorInicial, &a.VidaUtilMeses,
                        &a.DepreciacionMensual, &a.AltaFecha, &a.Estado, &a.FechaBaja, &a.DepAcumulada)
        if errors.Is(err, sql.ErrNoRows) {
                return a, errNoHay
        }
        return a, err
}

// MovimientosAFT — historia del activo, la más antigua primero (submayor).
func (d *DB) MovimientosAFT(ctx context.Context, activoID string) ([]puertos.MovimientoAFT, error) {
        filas, err := d.db.QueryContext(ctx, `SELECT id, activo_id, tipo, fecha,
                COALESCE(centro_origen,''), COALESCE(centro_destino,''), importe, dep_acumulada,
                COALESCE(comprobante_id,''), detalle, usuario_id, creado_en
                FROM aft_movimiento WHERE activo_id = ? ORDER BY rowid`, activoID) // orden cronológico de inserción (libro de solo anexión)
        if err != nil {
                return nil, err
        }
        defer func() { _ = filas.Close() }()
        var ms []puertos.MovimientoAFT
        for filas.Next() {
                var m puertos.MovimientoAFT
                if err := filas.Scan(&m.ID, &m.ActivoID, &m.Tipo, &m.Fecha, &m.CentroOrigen,
                        &m.CentroDestino, &m.Importe, &m.DepAcumulada, &m.ComprobanteID,
                        &m.Detalle, &m.UsuarioID, &m.CreadoEn); err != nil {
                        return nil, err
                }
                ms = append(ms, m)
        }
        return ms, filas.Err()
}

// CatalogoMINFP — versión vigente con sus grupos (catálogo firmado).
func (d *DB) CatalogoMINFP(ctx context.Context) (puertos.VersionMINFP, error) {
        var v puertos.VersionMINFP
        hoy := time.Now().Format("2006-01-02")
        err := d.db.QueryRowContext(ctx, `SELECT id, version, firma, vigente_desde,
                COALESCE(vigente_hasta,'') FROM minfp_version
                WHERE vigente_desde <= ? ORDER BY vigente_desde DESC LIMIT 1`, hoy).
                Scan(&v.ID, &v.Version, &v.Firma, &v.VigenteDesde, &v.VigenteHasta)
        if errors.Is(err, sql.ErrNoRows) {
                return v, errNoHay
        }
        if err != nil {
                return v, err
        }
        if v.VigenteHasta != "" && v.VigenteHasta < hoy {
                return puertos.VersionMINFP{}, errNoHay // versión cerrada: sin vigencia hoy
        }
        filas, err := d.db.QueryContext(ctx, `SELECT codigo, nombre, nivel, verificado
                FROM minfp_grupo WHERE version_id = ? ORDER BY codigo`, v.ID)
        if err != nil {
                return v, err
        }
        defer func() { _ = filas.Close() }()
        for filas.Next() {
                var g puertos.GrupoMINFP
                var ver int
                if err := filas.Scan(&g.Codigo, &g.Nombre, &g.Nivel, &ver); err != nil {
                        return v, err
                }
                g.Verificado = ver == 1
                v.Grupos = append(v.Grupos, g)
        }
        return v, filas.Err()
}

// ---------------------------------------------------------------------------
// Proyecciones CQRS-lite (ADR-009): recalculadas desde movimiento, jamás
// almacenadas como verdad primaria (RN-14).
// ---------------------------------------------------------------------------

// SaldosPorCuenta proyecta sumas y saldos (CQRS-lite, ADR-009).
func (d *DB) SaldosPorCuenta(ctx context.Context, desde, hasta string, clases []int) ([]puertos.FilaSaldo, error) {
        filtro := ""
        args := []any{desde, desde, hasta}
        if len(clases) > 0 {
                marcas := make([]string, len(clases))
                for i, c := range clases {
                        marcas[i] = "?"
                        args = append(args, c)
                }
                filtro = " AND cu.clase IN (" + strings.Join(marcas, ",") + ")"
        }
        consulta := `
        SELECT cu.codigo, cu.nombre, cu.naturaleza, cu.clase,
                COALESCE(ini.debe, 0), COALESCE(ini.haber, 0),
                COALESCE(mov.debe, 0), COALESCE(mov.haber, 0)
        FROM cuenta cu
        LEFT JOIN (
                SELECT cuenta, SUM(debito_cup) debe, SUM(credito_cup) haber
                FROM movimiento m JOIN comprobante c ON c.id = m.comprobante_id
                WHERE c.estado IN ('registrado','contrapartido') AND c.fecha < ?
                GROUP BY cuenta
        ) ini ON ini.cuenta = cu.codigo
        LEFT JOIN (
                SELECT cuenta, SUM(debito_cup) debe, SUM(credito_cup) haber
                FROM movimiento m JOIN comprobante c ON c.id = m.comprobante_id
                WHERE c.estado IN ('registrado','contrapartido') AND c.fecha BETWEEN ? AND ?
                GROUP BY cuenta
        ) mov ON mov.cuenta = cu.codigo
        WHERE cu.imputable = 1` + filtro + `
        ORDER BY cu.codigo`
        filas, err := d.db.QueryContext(ctx, consulta, args...)
        if err != nil {
                return nil, err
        }
        defer func() { _ = filas.Close() }()
        var out []puertos.FilaSaldo
        for filas.Next() {
                var f puertos.FilaSaldo
                if err := filas.Scan(&f.Cuenta, &f.Nombre, &f.Naturaleza, &f.Clase,
                        &f.SaldoInicialD, &f.SaldoInicialA, &f.Debe, &f.Haber); err != nil {
                        return nil, err
                }
                // Saldo inicial neto por naturaleza.
                if f.SaldoInicialD > f.SaldoInicialA {
                        f.SaldoInicialD -= f.SaldoInicialA
                        f.SaldoInicialA = 0
                } else {
                        f.SaldoInicialA -= f.SaldoInicialD
                        f.SaldoInicialD = 0
                }
                f.SaldoFinalD = f.SaldoInicialD + f.Debe
                f.SaldoFinalA = f.SaldoInicialA + f.Haber
                if f.SaldoFinalD > f.SaldoFinalA {
                        f.SaldoFinalD -= f.SaldoFinalA
                        f.SaldoFinalA = 0
                } else {
                        f.SaldoFinalA -= f.SaldoFinalD
                        f.SaldoFinalD = 0
                }
                out = append(out, f)
        }
        return out, filas.Err()
}

// SaldosPorCuentaCentro proyecta resultado por cuenta y centro.
func (d *DB) SaldosPorCuentaCentro(ctx context.Context, desde, hasta string, clases []int) ([]puertos.FilaSaldoCentro, error) {
        if len(clases) == 0 {
                clases = []int{5, 6}
        }
        marcas := make([]string, len(clases))
        args := make([]any, 0, 2+len(clases))
        args = append(args, desde, hasta)
        for i, c := range clases {
                marcas[i] = "?"
                args = append(args, c)
        }
        q := `SELECT m.cuenta, COALESCE(m.centro,''), cu.clase,
                SUM(m.debito_cup), SUM(m.credito_cup)
                FROM movimiento m
                JOIN comprobante c ON c.id = m.comprobante_id
                JOIN cuenta cu ON cu.codigo = m.cuenta
                WHERE c.estado IN ('registrado','contrapartido')
                AND c.fecha BETWEEN ? AND ?
                AND cu.clase IN (` + strings.Join(marcas, ",") + `)
                GROUP BY m.cuenta, m.centro ORDER BY m.cuenta`
        filas, err := d.db.QueryContext(ctx, q, args...)
        if err != nil {
                return nil, err
        }
        defer func() { _ = filas.Close() }()
        var out []puertos.FilaSaldoCentro
        for filas.Next() {
                var f puertos.FilaSaldoCentro
                if err := filas.Scan(&f.Cuenta, &f.Centro, &f.Clase, &f.Debe, &f.Haber); err != nil {
                        return nil, err
                }
                out = append(out, f)
        }
        return out, filas.Err()
}

// MayorCuenta produce el submayor con saldo acumulado.
func (d *DB) MayorCuenta(ctx context.Context, cuenta, desde, hasta, tercero string) ([]puertos.FilaMayor, int64, int64, error) {
        c, err := d.CuentaPorCodigo(ctx, cuenta)
        if err != nil {
                return nil, 0, 0, err
        }
        if desde == "" {
                desde = "0000-01-01"
        }
        if hasta == "" {
                hasta = "9999-12-31"
        }
        // Saldo inicial (signo: deudor positivo, acreedor negativo).
        var iniD, iniA int64
        err = d.db.QueryRowContext(ctx, `SELECT COALESCE(SUM(m.debito_cup),0), COALESCE(SUM(m.credito_cup),0)
                FROM movimiento m JOIN comprobante c ON c.id = m.comprobante_id
                WHERE m.cuenta = ? AND c.estado IN ('registrado','contrapartido') AND c.fecha < ?`,
                cuenta, desde).Scan(&iniD, &iniA)
        if err != nil {
                return nil, 0, 0, err
        }
        saldo := iniD - iniA
        saldoInicial := saldo

        q := `SELECT c.fecha, c.tipo, c.numero_secuencial, m.cuenta, COALESCE(m.tercero,''),
                COALESCE(c.descripcion,''), m.debito_cup, m.credito_cup
                FROM movimiento m JOIN comprobante c ON c.id = m.comprobante_id
                WHERE m.cuenta = ? AND c.estado IN ('registrado','contrapartido')
                AND c.fecha BETWEEN ? AND ?`
        args := []any{cuenta, desde, hasta}
        if tercero != "" {
                q += ` AND m.tercero = ?`
                args = append(args, tercero)
        }
        q += ` ORDER BY c.fecha, c.numero_secuencial`
        filas, err := d.db.QueryContext(ctx, q, args...)
        if err != nil {
                return nil, 0, 0, err
        }
        defer func() { _ = filas.Close() }()
        var out []puertos.FilaMayor
        var anio int
        for filas.Next() {
                var f puertos.FilaMayor
                var tipo string
                var numero int
                if err := filas.Scan(&f.Fecha, &tipo, &numero, &f.Cuenta, &f.Tercero, &f.Concepto, &f.Debe, &f.Haber); err != nil {
                        return nil, 0, 0, err
                }
                anio = extraerAnio(f.Fecha)
                prefijo := map[string]string{"operaciones": "CB", "cierre": "CI", "contrapartida": "CT",
                        "apertura": "AP", "ajuste": "AJ"}[tipo]
                f.Etiqueta = fmt.Sprintf("%s-%d-%04d", prefijo, anio, numero)
                f.Tipo = tipo
                saldo += f.Debe - f.Haber
                f.Saldo = saldo
                out = append(out, f)
        }
        _ = c
        return out, saldoInicial, saldo, filas.Err()
}

func extraerAnio(fecha string) int {
        var anio int
        _, _ = fmt.Sscanf(fecha, "%d", &anio) // prefijo numérico de la fecha ISO
        return anio
}

// SaldosMensuales proyecta ingresos y gastos mes a mes.
func (d *DB) SaldosMensuales(ctx context.Context, ejercicioID string) ([]puertos.SaldoMensual, error) {
        filas, err := d.db.QueryContext(ctx, `SELECT printf('%02d', p.mes) AS mes,
                COALESCE(SUM(CASE WHEN cu.clase = 5 THEN m.credito_cup - m.debito_cup ELSE 0 END), 0) ingresos,
                COALESCE(SUM(CASE WHEN cu.clase = 6 THEN m.debito_cup - m.credito_cup ELSE 0 END), 0) gastos
                FROM movimiento m
                JOIN comprobante c ON c.id = m.comprobante_id
                JOIN periodo p ON p.id = c.periodo_id
                JOIN cuenta cu ON cu.codigo = m.cuenta
                WHERE c.ejercicio_id = ? AND c.estado IN ('registrado','contrapartido')
                GROUP BY p.mes ORDER BY p.mes`, ejercicioID)
        if err != nil {
                return nil, err
        }
        defer func() { _ = filas.Close() }()
        var out []puertos.SaldoMensual
        for filas.Next() {
                var s puertos.SaldoMensual
                if err := filas.Scan(&s.Mes, &s.Ingresos, &s.Gastos); err != nil {
                        return nil, err
                }
                out = append(out, s)
        }
        return out, filas.Err()
}

// Panel agrega los KPIs del tablero principal.
func (d *DB) Panel(ctx context.Context, ejercicioID string) (puertos.ResumenPanel, error) {
        var r puertos.ResumenPanel
        ej, err := d.EjercicioPorID(ctx, ejercicioID)
        if err != nil {
                return r, err
        }
        r.EjercicioID = ej.ID
        r.Ejercicio = strconv.Itoa(ej.Anio)
        mesHoy := time.Now().Month()
        if strconv.Itoa(time.Now().Year()) != r.Ejercicio {
                mesHoy = 12
        }
        r.PeriodoActual = nombreMes(int(mesHoy))
        // Conteos e importes del ejercicio.
        err = d.db.QueryRowContext(ctx, `SELECT COUNT(*),
                COALESCE(SUM(t.debe),0), COALESCE(SUM(t.haber),0) FROM (
                        SELECT m.comprobante_id, SUM(m.debito_cup) debe, SUM(m.credito_cup) haber
                        FROM movimiento m JOIN comprobante c ON c.id = m.comprobante_id
                        WHERE c.ejercicio_id = ? AND c.estado IN ('registrado','contrapartido')
                        GROUP BY m.comprobante_id) t`, ejercicioID).Scan(&r.ComprobantesAnio, &r.TotalDebitosCUP, &r.TotalCreditosCUP)
        if err != nil {
                return r, err
        }
        r.Descuadre = r.TotalDebitosCUP - r.TotalCreditosCUP
        err = d.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM comprobante c
                JOIN periodo p ON p.id = c.periodo_id
                WHERE c.ejercicio_id = ? AND p.mes = ? AND c.estado IN ('registrado','contrapartido')`,
                ejercicioID, int(mesHoy)).Scan(&r.ComprobantesPeriodo)
        if err != nil {
                return r, err
        }
        filas, err := d.SaldosPorCuenta(ctx, fmt.Sprintf("%d-01-01", ej.Anio), fmt.Sprintf("%d-12-31", ej.Anio), nil)
        if err != nil {
                return r, err
        }
        for _, f := range filas {
                switch {
                case f.Cuenta == "11100000" || f.Cuenta == "11500000" || f.Cuenta == "11200000" || f.Cuenta == "11600000":
                        r.CajaBanco += f.SaldoFinalD - f.SaldoFinalA
                case f.Clase == 5:
                        r.IngresosAnio += f.SaldoFinalA - f.SaldoFinalD
                case f.Clase == 6:
                        r.GastosAnio += f.SaldoFinalD - f.SaldoFinalA
                case strings.HasPrefix(f.Cuenta, "113") || strings.HasPrefix(f.Cuenta, "114"):
                        r.CuentasPorCobrar += f.SaldoFinalD - f.SaldoFinalA
                case f.Clase == 4:
                        r.CuentasPorPagar += f.SaldoFinalA - f.SaldoFinalD
                }
        }
        r.UtilidadAnio = r.IngresosAnio - r.GastosAnio
        r.SaldoPorMes, _ = d.SaldosMensuales(ctx, ejercicioID)
        r.OutboxPendientes, _ = d.OutboxPendientes(ctx)
        bit, _ := d.Bitacora(ctx)
        r.BitacoraEntradas = len(bit)
        var firma string
        err = d.db.QueryRowContext(ctx, `SELECT id FROM catalogo_version ORDER BY creado_en DESC LIMIT 1`).Scan(&firma)
        if err == nil {
                r.CatalogoVersion = firma
        }
        r.Ultimos, _ = d.Comprobantes(ctx, puertos.FiltroComprobantes{Estado: "registrado", Limite: 8})
        // KPIs de facturación (facturacion.feature): ventas del mes y cartera.
        _ = d.db.QueryRowContext(ctx, `SELECT COALESCE(SUM(m.credito_cup - m.debito_cup),0)
                FROM movimiento m JOIN comprobante c ON c.id = m.comprobante_id
                JOIN periodo p ON p.id = c.periodo_id
                WHERE c.ejercicio_id = ? AND p.mes = ? AND c.estado IN ('registrado','contrapartido')
                  AND m.cuenta IN ('51100000','51200000')`, ejercicioID, int(mesHoy)).Scan(&r.VentasMes)
        fact, err := d.Facturas(ctx, puertos.FiltroFacturas{Tipo: "venta"})
        if err == nil {
                for _, f := range fact {
                        if f.Estado != "emitida" && f.Estado != "parcial" {
                                continue
                        }
                        // CobradoCUP viene precalculado en la consulta (sin N+1).
                        pendienteCUP := f.TotalCUP - f.CobradoCUP
                        r.FacturasPendientes++
                        r.PorCobrarFacturas += pendienteCUP
                        if f.Vencida {
                                r.Vencidas++
                                r.ImporteVencido += pendienteCUP
                        }
                }
        }
        return r, nil
}

func nombreMes(m int) string {
        nombres := []string{"", "Enero", "Febrero", "Marzo", "Abril", "Mayo", "Junio",
                "Julio", "Agosto", "Septiembre", "Octubre", "Noviembre", "Diciembre"}
        if m >= 1 && m <= 12 {
                return nombres[m]
        }
        return ""
}

// PendientesCierre lista borradores y conciliaciones que bloquean el mes.
func (d *DB) PendientesCierre(ctx context.Context, ejercicioID string, mes int) ([]puertos.Pendiente, error) {
        var out []puertos.Pendiente
        q := `SELECT p.mes, c.id, COALESCE(c.descripcion,''), c.fecha FROM comprobante c
                JOIN periodo p ON p.id = c.periodo_id
                WHERE c.ejercicio_id = ? AND c.estado = 'borrador'`
        args := []any{ejercicioID}
        if mes > 0 {
                q += ` AND p.mes = ?`
                args = append(args, mes)
        }
        filas, err := d.db.QueryContext(ctx, q, args...)
        if err != nil {
                return nil, err
        }
        defer func() { _ = filas.Close() }()
        for filas.Next() {
                var p puertos.Pendiente
                var id, desc, fecha string
                if err := filas.Scan(&p.Mes, &id, &desc, &fecha); err != nil {
                        return nil, err
                }
                p.Tipo = "borrador"
                p.Ref = id
                p.Detalle = fmt.Sprintf("Comprobante en borrador (%s) del %s", desc, fecha)
                out = append(out, p)
        }
        if err := filas.Err(); err != nil {
                return nil, err
        }
        // Conciliaciones sin clasificar.
        q2 := `SELECT cp.id, cp.descripcion, p.mes, cp.importe FROM conciliacion_pendiente cp
                JOIN periodo p ON p.id = cp.periodo_id
                WHERE cp.clasificada = 0 AND p.ejercicio_id = ?`
        args2 := []any{ejercicioID}
        if mes > 0 {
                q2 += ` AND p.mes = ?`
                args2 = append(args2, mes)
        }
        filas2, err := d.db.QueryContext(ctx, q2, args2...)
        if err != nil {
                return nil, err
        }
        defer func() { _ = filas2.Close() }()
        for filas2.Next() {
                var p puertos.Pendiente
                var importe int64
                if err := filas2.Scan(&p.Ref, &p.Detalle, &p.Mes, &importe); err != nil {
                        return nil, err
                }
                p.Tipo = "conciliacion"
                p.Detalle = fmt.Sprintf("Conciliación bancaria sin clasificar: %s (%s CUP)",
                        p.Detalle, dominio.TextoDesdeCentavos(importe))
                out = append(out, p)
        }
        return out, filas2.Err()
}

// ConciliacionesPendientes lista diferencias bancarias sin clasificar.
func (d *DB) ConciliacionesPendientes(ctx context.Context, periodoID string) ([]puertos.ConciliacionPendiente, error) {
        filas, err := d.db.QueryContext(ctx, `SELECT id, periodo_id, descripcion, importe, clasificada
                FROM conciliacion_pendiente WHERE periodo_id = ? ORDER BY descripcion`, periodoID)
        if err != nil {
                return nil, err
        }
        defer func() { _ = filas.Close() }()
        var out []puertos.ConciliacionPendiente
        for filas.Next() {
                var c puertos.ConciliacionPendiente
                var cl int
                if err := filas.Scan(&c.ID, &c.PeriodoID, &c.Descripcion, &c.Importe, &cl); err != nil {
                        return nil, err
                }
                c.Clasificada = cl == 1
                out = append(out, c)
        }
        return out, filas.Err()
}

// NotasDiferencia lista divergencias de tasa al consolidar paquetes.
func (d *DB) NotasDiferencia(ctx context.Context) ([]puertos.NotaDiferencia, error) {
        filas, err := d.db.QueryContext(ctx, `SELECT id, paquete_uuid, comprobante_ref, moneda,
                tasa_paquete, tasa_servidor, delta_cup, creado_en FROM nota_diferencia ORDER BY creado_en`)
        if err != nil {
                return nil, err
        }
        defer func() { _ = filas.Close() }()
        var out []puertos.NotaDiferencia
        for filas.Next() {
                var n puertos.NotaDiferencia
                if err := filas.Scan(&n.ID, &n.PaqueteUUID, &n.ComprobanteRef, &n.Moneda,
                        &n.TasaPaquete, &n.TasaServidor, &n.DeltaCUP, &n.CreadoEn); err != nil {
                        return nil, err
                }
                out = append(out, n)
        }
        return out, filas.Err()
}

// PaquetesImportados lista los UUID ya aplicados (idempotencia).
func (d *DB) PaquetesImportados(ctx context.Context) ([]string, error) {
        filas, err := d.db.QueryContext(ctx, `SELECT uuid FROM sync_paquete ORDER BY importado_en DESC LIMIT 50`)
        if err != nil {
                return nil, err
        }
        defer func() { _ = filas.Close() }()
        var out []string
        for filas.Next() {
                var u string
                if err := filas.Scan(&u); err != nil {
                        return nil, err
                }
                out = append(out, u)
        }
        return out, filas.Err()
}

// SellosComprobantes devuelve los sellos del ejercicio (evidencia).
func (d *DB) SellosComprobantes(ctx context.Context, ejercicioID string) ([]string, error) {
        filas, err := d.db.QueryContext(ctx, `SELECT sello FROM comprobante
                WHERE ejercicio_id = ? AND estado IN ('registrado','contrapartido')
                ORDER BY tipo, numero_secuencial`, ejercicioID)
        if err != nil {
                return nil, err
        }
        defer func() { _ = filas.Close() }()
        var out []string
        for filas.Next() {
                var s string
                if err := filas.Scan(&s); err != nil {
                        return nil, err
                }
                out = append(out, s)
        }
        return out, filas.Err()
}

// YaSembrado dice si el escenario demo ya existe.
func (d *DB) YaSembrado(ctx context.Context) (bool, error) {
        var n int
        err := d.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM empresa`).Scan(&n)
        return n > 0, err
}

// ---------------------------------------------------------------------------
// Facturación y tesorería: lecturas (facturacion.feature)
// ---------------------------------------------------------------------------

// Series lista las series de factura autorizadas.
func (d *DB) Series(ctx context.Context) ([]puertos.SerieFactura, error) {
        filas, err := d.db.QueryContext(ctx, `SELECT codigo, tipo, territorio, estado
                FROM serie_factura ORDER BY tipo, codigo`)
        if err != nil {
                return nil, err
        }
        defer func() { _ = filas.Close() }()
        var out []puertos.SerieFactura
        for filas.Next() {
                var s puertos.SerieFactura
                if err := filas.Scan(&s.Codigo, &s.Tipo, &s.Territorio, &s.Estado); err != nil {
                        return nil, err
                }
                out = append(out, s)
        }
        return out, filas.Err()
}

// Productos lista el catálogo comercial.
func (d *DB) Productos(ctx context.Context) ([]puertos.Producto, error) {
        filas, err := d.db.QueryContext(ctx, `SELECT codigo, nombre, unidad, precio, moneda,
                cuenta_ingreso, cuenta_compra FROM producto ORDER BY codigo`)
        if err != nil {
                return nil, err
        }
        defer func() { _ = filas.Close() }()
        var out []puertos.Producto
        for filas.Next() {
                var p puertos.Producto
                if err := filas.Scan(&p.Codigo, &p.Nombre, &p.Unidad, &p.Precio, &p.Moneda,
                        &p.CuentaIngreso, &p.CuentaCompra); err != nil {
                        return nil, err
                }
                out = append(out, p)
        }
        return out, filas.Err()
}

// consultaFacturas: SELECT común con saldo, antigüedad y datos del tercero.
// El saldo se calcula con los cobros reales (no se almacena: CQRS-lite).
func (d *DB) consultaFacturas(ctx context.Context, donde string, args []any, limite int) ([]puertos.FilaFactura, error) {
        q := `SELECT f.id, f.serie, f.numero, f.tipo, f.tercero, t.nombre, f.fecha, f.vence,
                        f.moneda, f.condicion, f.estado, f.total, f.total_cup, f.comprobante_id, f.descripcion,
                        COALESCE((SELECT SUM(c.importe) FROM cobro c WHERE c.factura_id = f.id), 0) AS cobrado,
                        COALESCE((SELECT SUM(c.importe_cup) FROM cobro c WHERE c.factura_id = f.id), 0) AS cobrado_cup
                FROM factura f JOIN tercero t ON t.codigo = f.tercero
                WHERE ` + donde + ` ORDER BY f.fecha DESC, f.numero DESC`
        if limite > 0 {
                q += fmt.Sprintf(" LIMIT %d", limite)
        }
        filas, err := d.db.QueryContext(ctx, q, args...)
        if err != nil {
                return nil, err
        }
        defer func() { _ = filas.Close() }()
        hoy := time.Now().Format("2006-01-02")
        var out []puertos.FilaFactura
        for filas.Next() {
                var f puertos.FilaFactura
                var serie string
                var numero int
                if err := filas.Scan(&f.ID, &serie, &numero, &f.Tipo, &f.Tercero, &f.NombreTercero,
                        &f.Fecha, &f.Vence, &f.Moneda, &f.Condicion, &f.Estado, &f.Total, &f.TotalCUP,
                        &f.ComprobanteID, &f.Descripcion, &f.Cobrado, &f.CobradoCUP); err != nil {
                        return nil, err
                }
                f.Etiqueta = fmt.Sprintf("%s-%04d", serie, numero)
                f.Saldo = f.Total - f.Cobrado
                if f.Estado == "anulada" {
                        f.Saldo = 0
                }
                f.Dias = dominio.DiasEntre(f.Fecha, hoy)
                f.Banda = dominio.BandaAntiguedad(f.Dias)
                f.Vencida = f.Saldo > 0 && f.Vence < hoy
                out = append(out, f)
        }
        return out, filas.Err()
}

// Facturas lista según el filtro con saldo y antigüedad.
func (d *DB) Facturas(ctx context.Context, f puertos.FiltroFacturas) ([]puertos.FilaFactura, error) {
        donde, args := "1=1", []any{}
        if f.Tipo != "" {
                donde += " AND f.tipo = ?"
                args = append(args, f.Tipo)
        }
        if f.Estado != "" {
                donde += " AND f.estado = ?"
                args = append(args, f.Estado)
        }
        if f.Tercero != "" {
                donde += " AND f.tercero = ?"
                args = append(args, f.Tercero)
        }
        if f.Desde != "" {
                donde += " AND f.fecha >= ?"
                args = append(args, f.Desde)
        }
        if f.Hasta != "" {
                donde += " AND f.fecha <= ?"
                args = append(args, f.Hasta)
        }
        return d.consultaFacturas(ctx, donde, args, f.Limite)
}

// FacturaPorID carga factura, líneas y cobros.
func (d *DB) FacturaPorID(ctx context.Context, id string) (puertos.FilaFactura, []dominio.FacturaLinea, []puertos.FilaCobro, error) {
        filas, err := d.consultaFacturas(ctx, "f.id = ?", []any{id}, 1)
        if err != nil {
                return puertos.FilaFactura{}, nil, nil, err
        }
        if len(filas) == 0 {
                return puertos.FilaFactura{}, nil, nil, sql.ErrNoRows
        }
        lf, err := d.db.QueryContext(ctx, `SELECT id, factura_id, linea, producto, descripcion,
                cantidad, precio, importe FROM factura_linea WHERE factura_id = ? ORDER BY linea`, id)
        if err != nil {
                return puertos.FilaFactura{}, nil, nil, err
        }
        defer func() { _ = lf.Close() }()
        var lineas []dominio.FacturaLinea
        for lf.Next() {
                var l dominio.FacturaLinea
                if err := lf.Scan(&l.ID, &l.FacturaID, &l.Linea, &l.Producto, &l.Descripcion,
                        &l.Cantidad, &l.Precio, &l.Importe); err != nil {
                        return puertos.FilaFactura{}, nil, nil, err
                }
                lineas = append(lineas, l)
        }
        if err := lf.Err(); err != nil {
                return puertos.FilaFactura{}, nil, nil, err
        }
        cobros, err := d.Cobros(ctx, id)
        return filas[0], lineas, cobros, err
}

func (d *DB) consultaCobros(ctx context.Context, donde string, args []any) ([]puertos.FilaCobro, error) {
        q := `SELECT co.id, co.factura_id, f.serie, f.numero, f.tipo, f.tercero, t.nombre,
                        co.fecha, co.importe, co.moneda, co.medio, co.importe_cup, co.comprobante_id, co.usuario_id
                FROM cobro co
                JOIN factura f ON f.id = co.factura_id
                JOIN tercero t ON t.codigo = f.tercero
                WHERE ` + donde + ` ORDER BY co.fecha DESC, co.creado_en DESC`
        filas, err := d.db.QueryContext(ctx, q, args...)
        if err != nil {
                return nil, err
        }
        defer func() { _ = filas.Close() }()
        var out []puertos.FilaCobro
        for filas.Next() {
                var c puertos.FilaCobro
                var serie string
                var numero int
                if err := filas.Scan(&c.ID, &c.FacturaID, &serie, &numero, &c.TipoFactura,
                        &c.Tercero, &c.NombreTercero, &c.Fecha, &c.Importe, &c.Moneda, &c.Medio,
                        &c.ImporteCUP, &c.ComprobanteID, &c.Usuario); err != nil {
                        return nil, err
                }
                c.Etiqueta = fmt.Sprintf("%s-%04d", serie, numero)
                out = append(out, c)
        }
        return out, filas.Err()
}

// Cobros lista los cobros de una factura.
func (d *DB) Cobros(ctx context.Context, facturaID string) ([]puertos.FilaCobro, error) {
        return d.consultaCobros(ctx, "co.factura_id = ?", []any{facturaID})
}

// TodosCobros lista la tesorería completa del año.
func (d *DB) TodosCobros(ctx context.Context) ([]puertos.FilaCobro, error) {
        return d.consultaCobros(ctx, "1=1", nil)
}

// AntiguedadSaldos — bandas por tercero×moneda + cuadre contra el submayor
// de CxC (11301000/11302000) y CxP (41100000/41200000) por moneda.
// La edad se mide desde la fecha de emisión (facturacion.feature: "emitida
// hace 45 días" cae en 31-60).
func (d *DB) AntiguedadSaldos(ctx context.Context, hasta string) (puertos.ResumenAntiguedad, error) {
        r := puertos.ResumenAntiguedad{Hasta: hasta}
        filas, err := d.db.QueryContext(ctx, `SELECT f.tercero, t.nombre, f.moneda,
                        CAST((julianday(?) - julianday(f.fecha)) AS INTEGER) AS dias,
                        (f.total - COALESCE((SELECT SUM(c.importe) FROM cobro c WHERE c.factura_id = f.id), 0)) AS saldo
                FROM factura f JOIN tercero t ON t.codigo = f.tercero
                WHERE f.tipo = 'venta' AND f.estado IN ('emitida','parcial')`, hasta)
        if err != nil {
                return r, err
        }
        defer func() { _ = filas.Close() }()
        idx := map[string]int{}
        for filas.Next() {
                var ter, nom, mon string
                var dias int
                var saldo int64
                if err := filas.Scan(&ter, &nom, &mon, &dias, &saldo); err != nil {
                        return r, err
                }
                if saldo <= 0 {
                        continue
                }
                clave := ter + "|" + mon
                i, ok := idx[clave]
                if !ok {
                        r.Filas = append(r.Filas, puertos.FilaAntiguedad{Tercero: ter, Nombre: nom, Moneda: mon})
                        i = len(r.Filas) - 1
                        idx[clave] = i
                }
                switch dominio.BandaAntiguedad(dias) {
                case "0-30":
                        r.Filas[i].B0 += saldo
                case "31-60":
                        r.Filas[i].B31 += saldo
                case "61-90":
                        r.Filas[i].B61 += saldo
                default:
                        r.Filas[i].B91 += saldo
                }
                r.Filas[i].Total += saldo
        }
        if err := filas.Err(); err != nil {
                return r, err
        }
        // Cuadre por cuenta×moneda: facturas pendientes vs submayor real.
        // La cuenta de cada factura la decide el mapa contable según su
        // moneda (CUP → nacionales, divisas → en divisas).
        type clave struct{ cuenta, moneda string }
        pend := map[clave]int64{}
        fs, err := d.db.QueryContext(ctx, `SELECT f.tipo, f.moneda,
                        SUM(f.total - COALESCE((SELECT SUM(c.importe) FROM cobro c WHERE c.factura_id = f.id), 0))
                FROM factura f WHERE f.estado IN ('emitida','parcial')
                GROUP BY f.tipo, f.moneda`)
        if err != nil {
                return r, err
        }
        defer func() { _ = fs.Close() }()
        for fs.Next() {
                var tipo, mon string
                var s int64
                if err := fs.Scan(&tipo, &mon, &s); err != nil {
                        _ = fs.Close()
                        return r, err
                }
                cuenta := dominio.CuentaCxCPorMoneda(dominio.Moneda(mon))
                if tipo == "compra" {
                        cuenta = dominio.CuentaCxPPorMoneda(dominio.Moneda(mon))
                }
                pend[clave{cuenta, mon}] += s
        }
        if err := fs.Err(); err != nil {
                return r, err
        }
        cuadres := []puertos.CuadreMoneda{}
        for _, par := range []string{"11301000", "11302000", "41100000", "41200000"} {
                // CxC (deudora): débitos − créditos. CxP (acreedora): créditos −
                // débitos. En ambos casos el resultado positivo es lo pendiente.
                expr := "SUM(debito - credito)"
                if par == "41100000" || par == "41200000" {
                        expr = "SUM(credito - debito)"
                }
                sub, err := d.db.QueryContext(ctx, `SELECT moneda, `+expr+`
                        FROM movimiento WHERE cuenta = ? GROUP BY moneda`, par)
                if err != nil {
                        return r, err
                }
                subm := map[string]int64{}
                for sub.Next() {
                        var mon string
                        var s int64
                        if err := sub.Scan(&mon, &s); err != nil {
                                _ = sub.Close()
                                return r, err
                        }
                        subm[mon] = s
                }
                if err := sub.Err(); err != nil {
                        return r, err
                }
                _ = sub.Close() // lectura completa: el cierre no aporta nada accionable
                monedas := map[string]bool{}
                for m := range subm {
                        monedas[m] = true
                }
                for m := range pend {
                        if m.cuenta == par {
                                monedas[m.moneda] = true
                        }
                }
                for m := range monedas {
                        cuadres = append(cuadres, puertos.CuadreMoneda{Moneda: m, Cuenta: par,
                                Facturas: pend[clave{par, m}], Submayor: subm[m],
                                Cuadra: pend[clave{par, m}] == subm[m]})
                }
        }
        r.Cuadres = cuadres
        return r, nil
}

// Tesoreria — posición por cuenta de efectivo (moneda original y CUP).
func (d *DB) Tesoreria(ctx context.Context) ([]puertos.PosicionTesoreria, error) {
        filas, err := d.db.QueryContext(ctx, `SELECT m.cuenta, cu.nombre, m.moneda,
                        SUM(m.debito - m.credito), SUM(m.debito_cup - m.credito_cup)
                FROM movimiento m JOIN cuenta cu ON cu.codigo = m.cuenta
                WHERE m.cuenta IN ('11100000','11200000','11500000','11600000')
                GROUP BY m.cuenta, m.moneda ORDER BY m.cuenta`)
        if err != nil {
                return nil, err
        }
        defer func() { _ = filas.Close() }()
        medios := map[string]string{"11100000": "caja_cup", "11200000": "caja_usd",
                "11500000": "banco_cup", "11600000": "banco_mlc"}
        var out []puertos.PosicionTesoreria
        for filas.Next() {
                var p puertos.PosicionTesoreria
                if err := filas.Scan(&p.Cuenta, &p.Nombre, &p.Moneda, &p.Saldo, &p.SaldoCUP); err != nil {
                        return nil, err
                }
                p.Medio = medios[p.Cuenta]
                out = append(out, p)
        }
        return out, filas.Err()
}

// FlujoPorMes — entradas y salidas de tesorería por mes (CUP). La apertura NO
// es un flujo: es el saldo inicial del ejercicio (se devuelve aparte).
func (d *DB) FlujoPorMes(ctx context.Context, ejercicioID string) ([]puertos.FilaFlujoMes, int64, error) {
        filas, err := d.db.QueryContext(ctx, `SELECT CAST(strftime('%m', c.fecha) AS INTEGER) AS mes,
                        -- Entrada de dinero = DÉBITO a una cuenta de tesorería (Dr caja/banco);
                        -- salida = crédito (pago desde caja/banco).
                        SUM(m.debito_cup) AS entradas, SUM(m.credito_cup) AS salidas
                FROM movimiento m JOIN comprobante c ON c.id = m.comprobante_id
                WHERE c.ejercicio_id = ? AND c.estado IN ('registrado','contrapartido')
                  AND c.tipo != 'apertura'
                  AND m.cuenta IN ('11100000','11200000','11500000','11600000')
                GROUP BY mes ORDER BY mes`, ejercicioID)
        if err != nil {
                return nil, 0, err
        }
        defer func() { _ = filas.Close() }()
        porMes := map[int]*puertos.FilaFlujoMes{}
        for filas.Next() {
                var mes int
                var ent, sal int64
                if err := filas.Scan(&mes, &ent, &sal); err != nil {
                        return nil, 0, err
                }
                porMes[mes] = &puertos.FilaFlujoMes{Mes: mes, Entradas: ent, Salidas: sal, Neto: ent - sal}
        }
        if err := filas.Err(); err != nil {
                return nil, 0, err
        }
        // Saldo inicial: movimientos de tesorería del comprobante de apertura.
        var saldoInicial int64
        _ = d.db.QueryRowContext(ctx, `SELECT COALESCE(SUM(m.debito_cup - m.credito_cup),0)
                FROM movimiento m JOIN comprobante c ON c.id = m.comprobante_id
                WHERE c.ejercicio_id = ? AND c.tipo = 'apertura'
                  AND c.estado IN ('registrado','contrapartido')
                  AND m.cuenta IN ('11100000','11200000','11500000','11600000')`, ejercicioID).Scan(&saldoInicial)
        var out []puertos.FilaFlujoMes
        var acum int64
        for mes := 1; mes <= 12; mes++ {
                f := puertos.FilaFlujoMes{Mes: mes}
                if p, ok := porMes[mes]; ok {
                        f = *p
                }
                acum += f.Neto
                f.Acumulado = acum
                out = append(out, f)
        }
        return out, saldoInicial, nil
}

// ---------------------------------------------------------------------------
// Transacciones (AlmacenTx)
// ---------------------------------------------------------------------------

type txDB struct{ tx *sql.Tx }

func (t *txDB) InsertarEmpresa(ctx context.Context, id, nombre, nif string) error {
        _, err := t.tx.ExecContext(ctx, `INSERT INTO empresa (id, nombre, nif, creado_en) VALUES (?,?,?,?)`,
                id, nombre, nif, time.Now().Format(time.RFC3339))
        return err
}

func (t *txDB) InsertarUsuario(ctx context.Context, u dominio.Usuario) error {
        _, err := t.tx.ExecContext(ctx, `INSERT INTO usuario (id, nombre, rol, creado_en) VALUES (?,?,?,?)`,
                u.ID, u.Nombre, u.Rol, time.Now().Format(time.RFC3339))
        return err
}

func (t *txDB) InsertarCuenta(ctx context.Context, c dominio.Cuenta) error {
        imp, ter, cen := 0, 0, 0
        if c.Imputable {
                imp = 1
        }
        if c.ExigeTercero {
                ter = 1
        }
        if c.ExigeCentro {
                cen = 1
        }
        _, err := t.tx.ExecContext(ctx, `INSERT INTO cuenta (codigo, nombre, naturaleza, clase, nivel, padre,
                imputable, exige_tercero, exige_centro, vigente_desde, vigente_hasta) VALUES (?,?,?,?,?,?,?,?,?,?,?)`,
                c.Codigo, c.Nombre, c.Naturaleza, c.Clase, c.Nivel, c.Padre, imp, ter, cen, c.VigenteDesde, c.VigenteHasta)
        return err
}

func (t *txDB) InsertarTercero(ctx context.Context, ter dominio.Tercero) error {
        _, err := t.tx.ExecContext(ctx, `INSERT INTO tercero (codigo, nombre, tipo) VALUES (?,?,?)`,
                ter.Codigo, ter.Nombre, ter.Tipo)
        return err
}

func (t *txDB) InsertarCentro(ctx context.Context, c dominio.CentroCosto) error {
        _, err := t.tx.ExecContext(ctx, `INSERT INTO centro_costo (codigo, nombre) VALUES (?,?)`, c.Codigo, c.Nombre)
        return err
}

func (t *txDB) InsertarTasa(ctx context.Context, tas dominio.TasaCambio) error {
        _, err := t.tx.ExecContext(ctx, `INSERT INTO tipo_cambio (id, moneda, fecha_desde, tasa, fuente, ambito, creado_en)
                VALUES (?,?,?,?,?,?,?)`, tas.ID, tas.Moneda, tas.FechaDesde, tas.Tasa, tas.Fuente, tas.Ambito,
                time.Now().Format(time.RFC3339))
        return err
}

func (t *txDB) InsertarCatalogoVersion(ctx context.Context, id, firma string) error {
        _, err := t.tx.ExecContext(ctx, `INSERT INTO catalogo_version (id, firma, creado_en) VALUES (?,?,?)`,
                id, firma, time.Now().Format(time.RFC3339))
        return err
}

func (t *txDB) InsertarEjercicio(ctx context.Context, e dominio.Ejercicio) error {
        _, err := t.tx.ExecContext(ctx, `INSERT INTO ejercicio (id, anio, estado, sello) VALUES (?,?,?,'')`,
                e.ID, e.Anio, e.Estado)
        return err
}

func (t *txDB) InsertarPeriodo(ctx context.Context, p dominio.Periodo) error {
        _, err := t.tx.ExecContext(ctx, `INSERT INTO periodo (id, ejercicio_id, mes, estado) VALUES (?,?,?,?)`,
                p.ID, p.EjercicioID, p.Mes, p.Estado)
        return err
}

func (t *txDB) CambiarEstadoPeriodo(ctx context.Context, periodoID string, estado dominio.EstadoPeriodo) error {
        _, err := t.tx.ExecContext(ctx, `UPDATE periodo SET estado = ? WHERE id = ?`, estado, periodoID)
        return err
}

func (t *txDB) CambiarEstadoEjercicio(ctx context.Context, ejercicioID string, estado dominio.EstadoEjercicio, sello string) error {
        _, err := t.tx.ExecContext(ctx, `UPDATE ejercicio SET estado = ?, sello = ? WHERE id = ?`, estado, sello, ejercicioID)
        return err
}

func (t *txDB) UltimoNumero(ctx context.Context, empresaID string, tipo dominio.TipoComprobante, ejercicioID string) (int, error) {
        var n sql.NullInt64
        err := t.tx.QueryRowContext(ctx, `SELECT MAX(numero_secuencial) FROM comprobante
                WHERE empresa_id = ? AND tipo = ? AND ejercicio_id = ?`, empresaID, string(tipo), ejercicioID).Scan(&n)
        if err != nil || !n.Valid {
                return 0, err
        }
        return int(n.Int64), nil
}

func (t *txDB) InsertarComprobante(ctx context.Context, c *dominio.Comprobante) error {
        _, err := t.tx.ExecContext(ctx, `INSERT INTO comprobante (id, empresa_id, tipo, numero_secuencial, fecha,
                periodo_id, ejercicio_id, estado, contraparte_de, descripcion, moneda, usuario_id, sello, creado_en)
                VALUES (?,?,?,?,?,?,?,?,?,?,?,?,?,?)`,
                c.ID, c.EmpresaID, string(c.Tipo), c.NumeroSecuencial, c.Fecha, c.PeriodoID, c.EjercicioID,
                string(c.Estado), c.ContraparteDe, c.Descripcion, string(c.Moneda), c.UsuarioID, c.Sello, c.CreadoEn)
        if err != nil {
                return err
        }
        for _, m := range c.Movimientos {
                _, err := t.tx.ExecContext(ctx, `INSERT INTO movimiento (id, comprobante_id, linea, cuenta, tercero,
                        centro, moneda, debito, credito, tasa, debito_cup, credito_cup, creado_en)
                        VALUES (?,?,?,?,?,?,?,?,?,?,?,?,?)`,
                        m.ID, m.ComprobanteID, m.Linea, m.Cuenta, m.Tercero, m.Centro, string(m.Moneda),
                        m.Debito, m.Credito, m.Tasa, m.DebitoCUP, m.CreditoCUP, c.CreadoEn)
                if err != nil {
                        return err
                }
        }
        return nil
}

func (t *txDB) ActualizarEstadoComprobante(ctx context.Context, id string, estado dominio.EstadoComprobante) error {
        _, err := t.tx.ExecContext(ctx, `UPDATE comprobante SET estado = ? WHERE id = ?`, string(estado), id)
        return err
}

func (t *txDB) EliminarComprobanteBorrador(ctx context.Context, id string) error {
        res, err := t.tx.ExecContext(ctx, `DELETE FROM comprobante WHERE id = ? AND estado = 'borrador'`, id)
        if err != nil {
                return err
        }
        n, _ := res.RowsAffected()
        if n == 0 {
                return dominio.ErrInmut()
        }
        return nil
}

func (t *txDB) BitacoraUltima(ctx context.Context) (*dominio.EntradaBitacora, error) {
        var e dominio.EntradaBitacora
        err := t.tx.QueryRowContext(ctx, `SELECT entrada, hash_actual FROM bitacora
                ORDER BY entrada DESC LIMIT 1`).Scan(&e.Entrada, &e.HashActual)
        if errors.Is(err, sql.ErrNoRows) {
                return nil, dominio.ErrBitacoraVacia
        }
        if err != nil {
                return nil, err
        }
        return &e, nil
}

func (t *txDB) InsertarBitacora(ctx context.Context, e *dominio.EntradaBitacora) error {
        _, err := t.tx.ExecContext(ctx, `INSERT INTO bitacora (momento, usuario, accion, agregado, agregado_id,
                detalle, hash_previo, hash_actual) VALUES (?,?,?,?,?,?,?,?)`,
                e.Momento, e.UsuarioID, e.Accion, e.Agregado, e.AgregadoID, e.Detalle, e.HashPrevio, e.HashActual)
        return err
}

func (t *txDB) InsertarOutbox(ctx context.Context, ev dominio.EventoDominio) error {
        _, err := t.tx.ExecContext(ctx, `INSERT INTO outbox_evento (id, agregado, evento, payload, estado_envio, creado_en)
                VALUES (?,?,?,?, 'pendiente', ?)`, ev.ID, ev.Agregado, ev.Evento, ev.Payload,
                time.Now().Format(time.RFC3339))
        return err
}

func (t *txDB) InsertarActivoFijo(ctx context.Context, a puertos.ActivoFijo) error {
        act := 0 // columna legada activo: 1 mientras esté vigente
        if a.Vigente() {
                act = 1
        }
        _, err := t.tx.ExecContext(ctx, `INSERT INTO activo_fijo (id, codigo, nombre, tipo, cuenta_activo,
                cuenta_dep_acumulada, cuenta_gasto, centro, valor_inicial, vida_util_meses,
                depreciacion_mensual, alta_fecha, activo, estado, fecha_baja, dep_acumulada)
                VALUES (?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?)`,
                a.ID, a.Codigo, a.Nombre, a.Tipo, a.CuentaActivo, a.CuentaDepAcumulada, a.CuentaGasto,
                a.Centro, a.ValorInicial, a.VidaUtilMeses, a.DepreciacionMensual, a.AltaFecha,
                act, a.Estado, a.FechaBaja, a.DepAcumulada)
        return err
}

// InsertarMovimientoAFT — libro de solo anexión del submayor AFT.
func (t *txDB) InsertarMovimientoAFT(ctx context.Context, m puertos.MovimientoAFT) error {
        _, err := t.tx.ExecContext(ctx, `INSERT INTO aft_movimiento (id, activo_id, tipo, fecha,
                centro_origen, centro_destino, importe, dep_acumulada, comprobante_id, detalle,
                usuario_id, creado_en) VALUES (?,?,?,?,?,?,?,?,?,?,?,?)`,
                m.ID, m.ActivoID, m.Tipo, m.Fecha, m.CentroOrigen, m.CentroDestino, m.Importe,
                m.DepAcumulada, nullSiVacia(m.ComprobanteID), m.Detalle, m.UsuarioID, m.CreadoEn)
        return err
}

// ActualizarActivoFijo — muta solo el estado operativo del submayor
// (centro, baja, acumulada); el valor original y la cuota son inmutables.
func (t *txDB) ActualizarActivoFijo(ctx context.Context, id, estado, centro string, depAcumulada int64, fechaBaja string) error {
        act := 0
        if estado == "vigente" {
                act = 1
        }
        _, err := t.tx.ExecContext(ctx, `UPDATE activo_fijo SET estado = ?, centro = ?,
                dep_acumulada = ?, fecha_baja = ?, activo = ? WHERE id = ?`,
                estado, centro, depAcumulada, fechaBaja, act, id)
        return err
}

// InsertarMINFPVersion — alta de la versión firmada del clasificador.
func (t *txDB) InsertarMINFPVersion(ctx context.Context, v puertos.VersionMINFP) error {
        _, err := t.tx.ExecContext(ctx, `INSERT INTO minfp_version (id, version, firma,
                vigente_desde, vigente_hasta, creado_en) VALUES (?,?,?,?,?,?)`,
                v.ID, v.Version, v.Firma, v.VigenteDesde, nullSiVacia(v.VigenteHasta), ahoraSQLite())
        return err
}

// InsertarMINFPGrupo — grupos del clasificador de la versión dada.
func (t *txDB) InsertarMINFPGrupo(ctx context.Context, versionID string, g puertos.GrupoMINFP) error {
        ver := 0
        if g.Verificado {
                ver = 1
        }
        _, err := t.tx.ExecContext(ctx, `INSERT INTO minfp_grupo (version_id, codigo, nombre,
                nivel, verificado) VALUES (?,?,?,?,?)`, versionID, g.Codigo, g.Nombre, g.Nivel, ver)
        return err
}

func (t *txDB) InsertarConciliacion(ctx context.Context, cp puertos.ConciliacionPendiente) error {
        cl := 0
        if cp.Clasificada {
                cl = 1
        }
        _, err := t.tx.ExecContext(ctx, `INSERT INTO conciliacion_pendiente (id, periodo_id, descripcion, importe, clasificada)
                VALUES (?,?,?,?,?)`, cp.ID, cp.PeriodoID, cp.Descripcion, cp.Importe, cl)
        return err
}

func (t *txDB) ClasificarConciliacion(ctx context.Context, id string) error {
        _, err := t.tx.ExecContext(ctx, `UPDATE conciliacion_pendiente SET clasificada = 1 WHERE id = ?`, id)
        return err
}

func (t *txDB) InsertarCierrePaso(ctx context.Context, ejercicioID string, mes int, paso, estado, evidencia string) error {
        // Idempotente por paso y mes: reemplaza el estado previo.
        if _, err := t.tx.ExecContext(ctx, `DELETE FROM cierre_paso WHERE ejercicio_id = ? AND paso = ? AND mes = ?`,
                ejercicioID, paso, mes); err != nil {
                return err
        }
        _, err := t.tx.ExecContext(ctx, `INSERT INTO cierre_paso (id, ejercicio_id, mes, paso, estado, evidencia, ejecutado_en)
                VALUES (?,?,?,?,?,?,?)`, dominio.NuevoUUID(), ejercicioID, mes, paso, estado, evidencia,
                time.Now().Format(time.RFC3339))
        return err
}

func (t *txDB) PasoCierre(ctx context.Context, ejercicioID, paso string, mes int) (string, string, error) {
        var estado, evidencia string
        err := t.tx.QueryRowContext(ctx, `SELECT estado, evidencia FROM cierre_paso
                WHERE ejercicio_id = ? AND paso = ?`, ejercicioID, paso).Scan(&estado, &evidencia)
        if err == sql.ErrNoRows {
                return "", "", errNoHay
        }
        return estado, evidencia, err
}

func (t *txDB) InsertarNotaDiferencia(ctx context.Context, n puertos.NotaDiferencia) error {
        _, err := t.tx.ExecContext(ctx, `INSERT INTO nota_diferencia (id, paquete_uuid, comprobante_ref, moneda,
                tasa_paquete, tasa_servidor, delta_cup, creado_en) VALUES (?,?,?,?,?,?,?,?)`,
                n.ID, n.PaqueteUUID, n.ComprobanteRef, n.Moneda, n.TasaPaquete, n.TasaServidor, n.DeltaCUP, n.CreadoEn)
        return err
}

func (t *txDB) RegistrarPaqueteImportado(ctx context.Context, uuid string) error {
        _, err := t.tx.ExecContext(ctx, `INSERT INTO sync_paquete (uuid, importado_en) VALUES (?,?)`,
                uuid, time.Now().Format(time.RFC3339))
        return err
}

func (t *txDB) PaqueteYaImportado(ctx context.Context, uuid string) (bool, error) {
        var n int
        err := t.tx.QueryRowContext(ctx, `SELECT COUNT(*) FROM sync_paquete WHERE uuid = ?`, uuid).Scan(&n)
        return n > 0, err
}

func (t *txDB) ComprobanteExiste(ctx context.Context, id string) (bool, error) {
        var n int
        err := t.tx.QueryRowContext(ctx, `SELECT COUNT(*) FROM comprobante WHERE id = ?`, id).Scan(&n)
        return n > 0, err
}

// ─── Facturación y tesorería: escrituras ───

func (t *txDB) InsertarSerie(ctx context.Context, s puertos.SerieFactura) error {
        _, err := t.tx.ExecContext(ctx, `INSERT INTO serie_factura (codigo, tipo, territorio, estado)
                VALUES (?,?,?,?)`, s.Codigo, s.Tipo, s.Territorio, s.Estado)
        return err
}

func (t *txDB) InsertarProducto(ctx context.Context, p puertos.Producto) error {
        _, err := t.tx.ExecContext(ctx, `INSERT INTO producto (codigo, nombre, unidad, precio, moneda,
                cuenta_ingreso, cuenta_compra) VALUES (?,?,?,?,?,?,?)`,
                p.Codigo, p.Nombre, p.Unidad, p.Precio, p.Moneda, p.CuentaIngreso, p.CuentaCompra)
        return err
}

func (t *txDB) UltimoNumeroFactura(ctx context.Context, serie string) (int, error) {
        var n sql.NullInt64
        err := t.tx.QueryRowContext(ctx, `SELECT MAX(numero) FROM factura WHERE serie = ?`, serie).Scan(&n)
        if err != nil || !n.Valid {
                return 0, err
        }
        return int(n.Int64), nil
}

func (t *txDB) InsertarFactura(ctx context.Context, f *dominio.Factura, lineas []dominio.FacturaLinea) error {
        _, err := t.tx.ExecContext(ctx, `INSERT INTO factura (id, empresa_id, tipo, serie, numero, tercero,
                fecha, vence, moneda, condicion, estado, total, total_cup, comprobante_id, descripcion,
                usuario_id, creado_en) VALUES (?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?)`,
                f.ID, f.EmpresaID, string(f.Tipo), f.Serie, f.Numero, f.Tercero, f.Fecha, f.Vence,
                string(f.Moneda), f.Condicion, string(f.Estado), f.Total, f.TotalCUP, f.ComprobanteID,
                f.Descripcion, f.UsuarioID, f.CreadoEn)
        if err != nil {
                return err
        }
        for i := range lineas {
                if _, err := t.tx.ExecContext(ctx, `INSERT INTO factura_linea (id, factura_id, linea, producto,
                        descripcion, cantidad, precio, importe) VALUES (?,?,?,?,?,?,?,?)`,
                        lineas[i].ID, lineas[i].FacturaID, lineas[i].Linea, lineas[i].Producto,
                        lineas[i].Descripcion, lineas[i].Cantidad, lineas[i].Precio, lineas[i].Importe); err != nil {
                        return err
                }
        }
        return nil
}

func (t *txDB) ActualizarEstadoFactura(ctx context.Context, id string, estado dominio.EstadoFactura) error {
        _, err := t.tx.ExecContext(ctx, `UPDATE factura SET estado = ? WHERE id = ?`, string(estado), id)
        return err
}

func (t *txDB) InsertarCobro(ctx context.Context, c *dominio.Cobro) error {
        _, err := t.tx.ExecContext(ctx, `INSERT INTO cobro (id, factura_id, fecha, importe, moneda, medio,
                tasa, importe_cup, comprobante_id, usuario_id, creado_en) VALUES (?,?,?,?,?,?,?,?,?,?,?)`,
                c.ID, c.FacturaID, c.Fecha, c.Importe, string(c.Moneda), string(c.Medio),
                c.Tasa, c.ImporteCUP, c.ComprobanteID, c.UsuarioID, c.CreadoEn)
        return err
}

// Cerrar cierra la base.
func (d *DB) Cerrar() error { return d.db.Close() }

// Ruta devuelve la ruta del archivo para respaldo (no usado directamente).
func (d *DB) Ruta() string { return "" }

// VolcarJSON helper de diagnóstico.
func VolcarJSON(v any) string {
        b, _ := json.MarshalIndent(v, "", "  ")
        return string(b)
}

// ---------------------------------------------------------------------------
// Sesiones y credenciales (puerto AlmacenSesiones · Bloque A v0.2.0).
// Todas las consultas usan índices/PK: verificado con EXPLAIN QUERY PLAN.
// ---------------------------------------------------------------------------

// nullSiVacia: ” de Go → NULL de SQL (vigencia indefinida).
func nullSiVacia(s string) any {
        if s == "" {
                return nil
        }
        return s
}

// ahoraSQLite — instante ISO para filas nuevas.
func ahoraSQLite() string { return time.Now().Format(time.RFC3339) }

// CredencialesPorNombre — hash PHC + política de bloqueo del usuario.
// Búsqueda por índice UNIQUE(usuario.nombre).
func (d *DB) CredencialesPorNombre(ctx context.Context, nombre string) (puertos.CredencialesUsuario, error) {
        var c puertos.CredencialesUsuario
        var debe, intentos int
        err := d.db.QueryRowContext(ctx, `SELECT id, nombre, rol, hash_clave, debe_cambiar_clave,
                intentos_fallidos, COALESCE(bloqueado_hasta,'') FROM usuario WHERE nombre = ?`, nombre).
                Scan(&c.ID, &c.Nombre, &c.Rol, &c.HashClave, &debe, &intentos, &c.BloqueadoHasta)
        if errors.Is(err, sql.ErrNoRows) {
                return c, errNoHay
        }
        c.DebeCambiarClave = debe == 1
        c.IntentosFallidos = intentos
        return c, err
}

// CredencialesPorID — resolución de la sesión activa por PK de usuario.
func (d *DB) CredencialesPorID(ctx context.Context, id string) (puertos.CredencialesUsuario, error) {
        var c puertos.CredencialesUsuario
        var debe, intentos int
        err := d.db.QueryRowContext(ctx, `SELECT id, nombre, rol, hash_clave, debe_cambiar_clave,
                intentos_fallidos, COALESCE(bloqueado_hasta,'') FROM usuario WHERE id = ?`, id).
                Scan(&c.ID, &c.Nombre, &c.Rol, &c.HashClave, &debe, &intentos, &c.BloqueadoHasta)
        if errors.Is(err, sql.ErrNoRows) {
                return c, errNoHay
        }
        c.DebeCambiarClave = debe == 1
        c.IntentosFallidos = intentos
        return c, err
}

// CambiarClaveUsuario — sustituye el hash y desactiva el cambio obligatorio.
func (d *DB) CambiarClaveUsuario(ctx context.Context, usuarioID, hash string) error {
        _, err := d.db.ExecContext(ctx, `UPDATE usuario SET hash_clave = ?, debe_cambiar_clave = 0,
                intentos_fallidos = 0, bloqueado_hasta = '' WHERE id = ?`, hash, usuarioID)
        return err
}

// EstablecerClaveInicial — siembra/administración: fija el hash y exige el
// cambio obligatorio en el primer inicio de sesión (Bloque A.1).
func (t *txDB) EstablecerClaveInicial(ctx context.Context, usuarioID, hash string) error {
        _, err := t.tx.ExecContext(ctx, `UPDATE usuario SET hash_clave = ?, debe_cambiar_clave = 1,
                intentos_fallidos = 0, bloqueado_hasta = '' WHERE id = ?`, hash, usuarioID)
        return err
}

// EstablecerClaveDemo — siembra: fija el hash SIN exigir cambio obligatorio.
// Diferencia deliberada con EstablecerClaveInicial: la cuenta «admin» de la
// demostración (v0.2.1) entra de un solo paso para poder operar el escenario
// público; el resto de usuarios conserva el cambio obligatorio (Bloque A.1).
// En una instalación real, cámbiela en el primer uso (SECURITY.md).
func (t *txDB) EstablecerClaveDemo(ctx context.Context, usuarioID, hash string) error {
        _, err := t.tx.ExecContext(ctx, `UPDATE usuario SET hash_clave = ?, debe_cambiar_clave = 0,
                intentos_fallidos = 0, bloqueado_hasta = '' WHERE id = ?`, hash, usuarioID)
        return err
}

// RegistrarIntentoFallido — incrementa el contador; al 5.º bloquea 15 min.
func (d *DB) RegistrarIntentoFallido(ctx context.Context, usuarioID, bloqueadoHasta string) error {
        if bloqueadoHasta == "" {
                _, err := d.db.ExecContext(ctx, `UPDATE usuario SET intentos_fallidos = intentos_fallidos + 1
                        WHERE id = ?`, usuarioID)
                return err
        }
        _, err := d.db.ExecContext(ctx, `UPDATE usuario SET intentos_fallidos = intentos_fallidos + 1,
                bloqueado_hasta = ? WHERE id = ?`, bloqueadoHasta, usuarioID)
        return err
}

// ReiniciarIntentos — login correcto: contador a cero.
func (d *DB) ReiniciarIntentos(ctx context.Context, usuarioID string) error {
        _, err := d.db.ExecContext(ctx, `UPDATE usuario SET intentos_fallidos = 0, bloqueado_hasta = ''
                WHERE id = ?`, usuarioID)
        return err
}

// CrearSesion — persiste el hash del token con su CSRF y expiración.
func (d *DB) CrearSesion(ctx context.Context, s puertos.Sesion) error {
        rev := 0
        if s.Revocada {
                rev = 1
        }
        _, err := d.db.ExecContext(ctx, `INSERT INTO sesion (hash_token, usuario_id, csrf, creado_en,
                expira_en, revocada) VALUES (?,?,?,?,?,?)`,
                s.HashToken, s.UsuarioID, s.CSRF, s.CreadoEn, s.ExpiraEn, rev)
        return err
}

// SesionPorHash — búsqueda por PK (token hasheado).
func (d *DB) SesionPorHash(ctx context.Context, hash string) (puertos.Sesion, error) {
        var s puertos.Sesion
        var rev int
        err := d.db.QueryRowContext(ctx, `SELECT hash_token, usuario_id, csrf, creado_en, expira_en,
                revocada FROM sesion WHERE hash_token = ?`, hash).
                Scan(&s.HashToken, &s.UsuarioID, &s.CSRF, &s.CreadoEn, &s.ExpiraEn, &rev)
        if errors.Is(err, sql.ErrNoRows) {
                return s, errNoHay
        }
        s.Revocada = rev == 1
        return s, err
}

// RevocarSesion — logout: la cookie deja de ser válida de inmediato.
func (d *DB) RevocarSesion(ctx context.Context, hash string) error {
        _, err := d.db.ExecContext(ctx, `UPDATE sesion SET revocada = 1 WHERE hash_token = ?`, hash)
        return err
}

// QueryPlan — EXPLAIN QUERY PLAN de una consulta (pruebas de rendimiento:
// garantiza 0 TABLE SCAN en las consultas nuevas).
func (d *DB) QueryPlan(consulta string) ([]string, error) {
        filas, err := d.db.Query("EXPLAIN QUERY PLAN " + consulta)
        if err != nil {
                return nil, err
        }
        defer func() { _ = filas.Close() }()
        var planes []string
        for filas.Next() {
                var id, padre, uso int
                var detalle string
                if err := filas.Scan(&id, &padre, &uso, &detalle); err != nil {
                        return nil, err
                }
                planes = append(planes, detalle)
        }
        return planes, filas.Err()
}
