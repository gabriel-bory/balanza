// Adaptador SQLite · módulos de Inventarios y Nómina (migraciones 0005 y
// 0006, Bloques C y D de v0.2.0). Mismo paquete que sqlite.go: consultas
// indexadas verificadas con EXPLAIN QUERY PLAN (0 TABLE SCAN, eqp_test.go).

package sqlite

import (
	"context"
	"database/sql"
	"errors"

	"balanza/internal/nucleo/puertos"
)

// ---------------------------------------------------------------------------
// Inventarios y kardex: lecturas
// ---------------------------------------------------------------------------

// AlmacenesInv — catálogo de almacenes físicos.
func (d *DB) AlmacenesInv(ctx context.Context) ([]puertos.AlmacenInv, error) {
	filas, err := d.db.QueryContext(ctx, `SELECT codigo, nombre FROM inv_almacen ORDER BY codigo`)
	if err != nil {
		return nil, err
	}
	defer func() { _ = filas.Close() }()
	var out []puertos.AlmacenInv
	for filas.Next() {
		var a puertos.AlmacenInv
		if err := filas.Scan(&a.Codigo, &a.Nombre); err != nil {
			return nil, err
		}
		out = append(out, a)
	}
	return out, filas.Err()
}

// Articulos — fichas del inventario con existencia y costo promedio.
func (d *DB) Articulos(ctx context.Context) ([]puertos.Articulo, error) {
	filas, err := d.db.QueryContext(ctx, `SELECT codigo, nombre, unidad, almacen, cuenta_inventario,
                        cuenta_gasto, centro, existencia, costo_promedio FROM inv_articulo ORDER BY codigo`)
	if err != nil {
		return nil, err
	}
	defer func() { _ = filas.Close() }()
	var out []puertos.Articulo
	for filas.Next() {
		var a puertos.Articulo
		if err := filas.Scan(&a.Codigo, &a.Nombre, &a.Unidad, &a.Almacen, &a.CuentaInventario,
			&a.CuentaGasto, &a.Centro, &a.Existencia, &a.CostoPromedio); err != nil {
			return nil, err
		}
		out = append(out, a)
	}
	return out, filas.Err()
}

// ArticuloPorCodigo — ficha por PK del catálogo de inventario.
func (d *DB) ArticuloPorCodigo(ctx context.Context, codigo string) (puertos.Articulo, error) {
	var a puertos.Articulo
	err := d.db.QueryRowContext(ctx, `SELECT codigo, nombre, unidad, almacen, cuenta_inventario,
                        cuenta_gasto, centro, existencia, costo_promedio FROM inv_articulo WHERE codigo = ?`, codigo).
		Scan(&a.Codigo, &a.Nombre, &a.Unidad, &a.Almacen, &a.CuentaInventario,
			&a.CuentaGasto, &a.Centro, &a.Existencia, &a.CostoPromedio)
	if errors.Is(err, sql.ErrNoRows) {
		return a, errNoHay
	}
	return a, err
}

// KardexArticulo — ficha del artículo: historial de solo anexión ordenado.
func (d *DB) KardexArticulo(ctx context.Context, codigo string) ([]puertos.MovimientoKardex, error) {
	filas, err := d.db.QueryContext(ctx, `SELECT id, articulo, tipo, fecha, cantidad, costo_unitario,
                        importe, existencia_despues, costo_prom_despues, COALESCE(comprobante_id,''), detalle,
                        usuario_id, aprobado_por, creado_en FROM inv_movimiento WHERE articulo = ? ORDER BY creado_en, rowid`, codigo)
	if err != nil {
		return nil, err
	}
	defer func() { _ = filas.Close() }()
	var out []puertos.MovimientoKardex
	for filas.Next() {
		var m puertos.MovimientoKardex
		if err := filas.Scan(&m.ID, &m.Articulo, &m.Tipo, &m.Fecha, &m.Cantidad, &m.CostoUnitario,
			&m.Importe, &m.ExistenciaDespues, &m.CostoPromDespues, &m.ComprobanteID, &m.Detalle,
			&m.UsuarioID, &m.AprobadoPor, &m.CreadoEn); err != nil {
			return nil, err
		}
		out = append(out, m)
	}
	return out, filas.Err()
}

// AjustesInventario — ajustes por conteo físico (estado vacío = todos).
func (d *DB) AjustesInventario(ctx context.Context, estado string) ([]puertos.AjusteInventario, error) {
	consulta := `SELECT id, articulo, fecha, existencia_libro, existencia_fisica, diferencia, importe,
                        estado, COALESCE(comprobante_id,''), solicitado_por, aprobado_por, motivo, creado_en, aprobado_en
                        FROM inv_ajuste`
	var args []any
	if estado != "" {
		consulta += ` WHERE estado = ?`
		args = append(args, estado)
	}
	consulta += ` ORDER BY creado_en, rowid`
	filas, err := d.db.QueryContext(ctx, consulta, args...)
	if err != nil {
		return nil, err
	}
	defer func() { _ = filas.Close() }()
	var out []puertos.AjusteInventario
	for filas.Next() {
		var a puertos.AjusteInventario
		if err := filas.Scan(&a.ID, &a.Articulo, &a.Fecha, &a.ExistenciaLibro, &a.ExistenciaFisica,
			&a.Diferencia, &a.Importe, &a.Estado, &a.ComprobanteID, &a.SolicitadoPor, &a.AprobadoPor,
			&a.Motivo, &a.CreadoEn, &a.AprobadoEn); err != nil {
			return nil, err
		}
		out = append(out, a)
	}
	return out, filas.Err()
}

// AjustePorID — ajuste por PK.
func (d *DB) AjustePorID(ctx context.Context, id string) (puertos.AjusteInventario, error) {
	var a puertos.AjusteInventario
	err := d.db.QueryRowContext(ctx, `SELECT id, articulo, fecha, existencia_libro, existencia_fisica,
                        diferencia, importe, estado, COALESCE(comprobante_id,''), solicitado_por, aprobado_por,
                        motivo, creado_en, aprobado_en FROM inv_ajuste WHERE id = ?`, id).
		Scan(&a.ID, &a.Articulo, &a.Fecha, &a.ExistenciaLibro, &a.ExistenciaFisica,
			&a.Diferencia, &a.Importe, &a.Estado, &a.ComprobanteID, &a.SolicitadoPor, &a.AprobadoPor,
			&a.Motivo, &a.CreadoEn, &a.AprobadoEn)
	if errors.Is(err, sql.ErrNoRows) {
		return a, errNoHay
	}
	return a, err
}

// ---------------------------------------------------------------------------
// Inventarios y kardex: escrituras (dentro de la transacción atómica)
// ---------------------------------------------------------------------------

// InsertarAlmacenInv — alta de almacén físico.
func (t *txDB) InsertarAlmacenInv(ctx context.Context, a puertos.AlmacenInv) error {
	_, err := t.tx.ExecContext(ctx, `INSERT INTO inv_almacen (codigo, nombre) VALUES (?,?)`, a.Codigo, a.Nombre)
	return err
}

// InsertarArticulo — alta de la ficha con su estado inicial.
func (t *txDB) InsertarArticulo(ctx context.Context, a puertos.Articulo) error {
	_, err := t.tx.ExecContext(ctx, `INSERT INTO inv_articulo (codigo, nombre, unidad, almacen,
                        cuenta_inventario, cuenta_gasto, centro, existencia, costo_promedio) VALUES (?,?,?,?,?,?,?,?,?)`,
		a.Codigo, a.Nombre, a.Unidad, a.Almacen, a.CuentaInventario, a.CuentaGasto, a.Centro,
		a.Existencia, a.CostoPromedio)
	return err
}

// InsertarMovimientoKardex — anexa la línea del kardex (solo anexión).
// Sin comprobante vinculado (p. ej. inventario inicial) la referencia queda
// NULL: la FK exige un comprobante real o nada (mismo patrón de AFT).
func (t *txDB) InsertarMovimientoKardex(ctx context.Context, m puertos.MovimientoKardex) error {
	_, err := t.tx.ExecContext(ctx, `INSERT INTO inv_movimiento (id, articulo, tipo, fecha, cantidad,
                        costo_unitario, importe, existencia_despues, costo_prom_despues, comprobante_id, detalle,
                        usuario_id, aprobado_por, creado_en) VALUES (?,?,?,?,?,?,?,?,?,?,?,?,?,?)`,
		m.ID, m.Articulo, m.Tipo, m.Fecha, m.Cantidad, m.CostoUnitario, m.Importe,
		m.ExistenciaDespues, m.CostoPromDespues, nullSiVacia(m.ComprobanteID), m.Detalle, m.UsuarioID,
		m.AprobadoPor, m.CreadoEn)
	return err
}

// ActualizarArticulo — existencia y costo promedio vigentes tras el movimiento.
func (t *txDB) ActualizarArticulo(ctx context.Context, codigo string, existencia, costoPromedio int64) error {
	_, err := t.tx.ExecContext(ctx, `UPDATE inv_articulo SET existencia = ?, costo_promedio = ?
                        WHERE codigo = ?`, existencia, costoPromedio, codigo)
	return err
}

// InsertarAjusteInventario — conteo físico pendiente de doble aprobación.
func (t *txDB) InsertarAjusteInventario(ctx context.Context, a puertos.AjusteInventario) error {
	_, err := t.tx.ExecContext(ctx, `INSERT INTO inv_ajuste (id, articulo, fecha, existencia_libro,
                        existencia_fisica, diferencia, importe, estado, solicitado_por, motivo, creado_en)
                        VALUES (?,?,?,?,?,?,?,?,?,?,?)`,
		a.ID, a.Articulo, a.Fecha, a.ExistenciaLibro, a.ExistenciaFisica, a.Diferencia,
		a.Importe, a.Estado, a.SolicitadoPor, a.Motivo, a.CreadoEn)
	return err
}

// ActualizarAjusteInventario — aprobar: estado, aprobador, comprobante y momento.
// Sin comprobante (diferencia cero) la referencia queda NULL, no cadena vacía.
func (t *txDB) ActualizarAjusteInventario(ctx context.Context, id, estado, aprobadoPor, comprobanteID, aprobadoEn string) error {
	_, err := t.tx.ExecContext(ctx, `UPDATE inv_ajuste SET estado = ?, aprobado_por = ?,
                        comprobante_id = ?, aprobado_en = ? WHERE id = ?`, estado, aprobadoPor,
		nullSiVacia(comprobanteID), aprobadoEn, id)
	return err
}

// ---------------------------------------------------------------------------
// Nómina: lecturas
// ---------------------------------------------------------------------------

// Trabajadores — todos los trabajadores (los BLOB cifrados viajan opacos).
func (d *DB) Trabajadores(ctx context.Context) ([]puertos.Trabajador, error) {
	filas, err := d.db.QueryContext(ctx, `SELECT id, codigo, nombre_cifrado, ci_cifrada, cargo, centro,
                        salario_basico, estado, creado_en FROM nom_trabajador ORDER BY codigo`)
	if err != nil {
		return nil, err
	}
	defer func() { _ = filas.Close() }()
	var out []puertos.Trabajador
	for filas.Next() {
		var tr puertos.Trabajador
		if err := filas.Scan(&tr.ID, &tr.Codigo, &tr.NombreCifrado, &tr.CICifrada, &tr.Cargo,
			&tr.Centro, &tr.SalarioBasico, &tr.Estado, &tr.CreadoEn); err != nil {
			return nil, err
		}
		out = append(out, tr)
	}
	return out, filas.Err()
}

// TrabajadorPorID — ficha por PK (identidad cifrada).
func (d *DB) TrabajadorPorID(ctx context.Context, id string) (puertos.Trabajador, error) {
	var tr puertos.Trabajador
	err := d.db.QueryRowContext(ctx, `SELECT id, codigo, nombre_cifrado, ci_cifrada, cargo, centro,
                        salario_basico, estado, creado_en FROM nom_trabajador WHERE id = ?`, id).
		Scan(&tr.ID, &tr.Codigo, &tr.NombreCifrado, &tr.CICifrada, &tr.Cargo,
			&tr.Centro, &tr.SalarioBasico, &tr.Estado, &tr.CreadoEn)
	if errors.Is(err, sql.ErrNoRows) {
		return tr, errNoHay
	}
	return tr, err
}

// ConceptosNomina — catálogo de conceptos firmado.
func (d *DB) ConceptosNomina(ctx context.Context) ([]puertos.ConceptoNomina, error) {
	filas, err := d.db.QueryContext(ctx, `SELECT codigo, nombre, tipo, base, cuenta_gasto, cuenta_pasivo,
                        firma FROM nom_concepto ORDER BY tipo, codigo`)
	if err != nil {
		return nil, err
	}
	defer func() { _ = filas.Close() }()
	var out []puertos.ConceptoNomina
	for filas.Next() {
		var c puertos.ConceptoNomina
		if err := filas.Scan(&c.Codigo, &c.Nombre, &c.Tipo, &c.Base, &c.CuentaGasto,
			&c.CuentaPasivo, &c.Firma); err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	return out, filas.Err()
}

// ConceptoPorCodigo — concepto por PK del catálogo firmado.
func (d *DB) ConceptoPorCodigo(ctx context.Context, codigo string) (puertos.ConceptoNomina, error) {
	var c puertos.ConceptoNomina
	err := d.db.QueryRowContext(ctx, `SELECT codigo, nombre, tipo, base, cuenta_gasto, cuenta_pasivo,
                        firma FROM nom_concepto WHERE codigo = ?`, codigo).
		Scan(&c.Codigo, &c.Nombre, &c.Tipo, &c.Base, &c.CuentaGasto, &c.CuentaPasivo, &c.Firma)
	if errors.Is(err, sql.ErrNoRows) {
		return c, errNoHay
	}
	return c, err
}

// TasasConcepto — historia completa de tasas (nunca se edita, RN-11).
func (d *DB) TasasConcepto(ctx context.Context) ([]puertos.TasaConcepto, error) {
	filas, err := d.db.QueryContext(ctx, `SELECT id, concepto, vigente_desde, tasa_bp, firma, creado_en
                        FROM nom_tasa ORDER BY concepto, vigente_desde`)
	if err != nil {
		return nil, err
	}
	defer func() { _ = filas.Close() }()
	var out []puertos.TasaConcepto
	for filas.Next() {
		var tc puertos.TasaConcepto
		if err := filas.Scan(&tc.ID, &tc.Concepto, &tc.VigenteDesde, &tc.TasaBP, &tc.Firma, &tc.CreadoEn); err != nil {
			return nil, err
		}
		out = append(out, tc)
	}
	return out, filas.Err()
}

// TasaConceptoVigente — última tasa publicada del concepto con vigencia a la
// fecha (índice concepto+vigente_desde: 0 TABLE SCAN verificado en eqp_test).
func (d *DB) TasaConceptoVigente(ctx context.Context, concepto, fecha string) (puertos.TasaConcepto, error) {
	var tc puertos.TasaConcepto
	err := d.db.QueryRowContext(ctx, `SELECT id, concepto, vigente_desde, tasa_bp, firma, creado_en
                        FROM nom_tasa WHERE concepto = ? AND vigente_desde <= ? ORDER BY vigente_desde DESC LIMIT 1`,
		concepto, fecha).Scan(&tc.ID, &tc.Concepto, &tc.VigenteDesde, &tc.TasaBP, &tc.Firma, &tc.CreadoEn)
	if errors.Is(err, sql.ErrNoRows) {
		return tc, errNoHay
	}
	return tc, err
}

// NominaPorPeriodo — nómina del mes (error canónico si no existe).
func (d *DB) NominaPorPeriodo(ctx context.Context, anio, mes int) (puertos.Nomina, error) {
	var n puertos.Nomina
	err := d.db.QueryRowContext(ctx, `SELECT id, ejercicio_id, periodo_id, anio, mes, estado,
                        total_devengado, total_retenciones, total_neto, COALESCE(comprobante_id,''), procesada_por,
                        procesada_en FROM nom_nomina WHERE anio = ? AND mes = ?`, anio, mes).
		Scan(&n.ID, &n.EjercicioID, &n.PeriodoID, &n.Anio, &n.Mes, &n.Estado,
			&n.TotalDevengado, &n.TotalRetenciones, &n.TotalNeto, &n.ComprobanteID, &n.ProcesadaPor, &n.ProcesadaEn)
	if errors.Is(err, sql.ErrNoRows) {
		return n, errNoHay
	}
	return n, err
}

// NominaPorID — nómina por PK.
func (d *DB) NominaPorID(ctx context.Context, id string) (puertos.Nomina, error) {
	var n puertos.Nomina
	err := d.db.QueryRowContext(ctx, `SELECT id, ejercicio_id, periodo_id, anio, mes, estado,
                        total_devengado, total_retenciones, total_neto, COALESCE(comprobante_id,''), procesada_por,
                        procesada_en FROM nom_nomina WHERE id = ?`, id).
		Scan(&n.ID, &n.EjercicioID, &n.PeriodoID, &n.Anio, &n.Mes, &n.Estado,
			&n.TotalDevengado, &n.TotalRetenciones, &n.TotalNeto, &n.ComprobanteID, &n.ProcesadaPor, &n.ProcesadaEn)
	if errors.Is(err, sql.ErrNoRows) {
		return n, errNoHay
	}
	return n, err
}

// LineasNomina — líneas por trabajador del período (sin datos personales).
func (d *DB) LineasNomina(ctx context.Context, nominaID string) ([]puertos.LineaNomina, error) {
	filas, err := d.db.QueryContext(ctx, `SELECT l.id, l.nomina_id, l.trabajador, l.centro, l.devengado,
                        l.retenciones, l.neto, l.detalle FROM nom_linea l JOIN nom_trabajador t ON t.id = l.trabajador
                        WHERE l.nomina_id = ? ORDER BY t.codigo`, nominaID)
	if err != nil {
		return nil, err
	}
	defer func() { _ = filas.Close() }()
	var out []puertos.LineaNomina
	for filas.Next() {
		var l puertos.LineaNomina
		if err := filas.Scan(&l.ID, &l.NominaID, &l.TrabajadorID, &l.Centro, &l.Devengado,
			&l.Retenciones, &l.Neto, &l.Detalle); err != nil {
			return nil, err
		}
		out = append(out, l)
	}
	return out, filas.Err()
}

// AccesosDatosPersonales — registro Ley 149/2022 de exportaciones.
func (d *DB) AccesosDatosPersonales(ctx context.Context) ([]puertos.AccesoDatos, error) {
	filas, err := d.db.QueryContext(ctx, `SELECT id, usuario, finalidad, registros, creado_en
                        FROM nom_acceso_datos ORDER BY creado_en, rowid`)
	if err != nil {
		return nil, err
	}
	defer func() { _ = filas.Close() }()
	var out []puertos.AccesoDatos
	for filas.Next() {
		var a puertos.AccesoDatos
		if err := filas.Scan(&a.ID, &a.Usuario, &a.Finalidad, &a.Registros, &a.CreadoEn); err != nil {
			return nil, err
		}
		out = append(out, a)
	}
	return out, filas.Err()
}

// ---------------------------------------------------------------------------
// Nómina: escrituras
// ---------------------------------------------------------------------------

// InsertarTrabajador — alta con identidad cifrada (AES-256-GCM en el seg).
func (t *txDB) InsertarTrabajador(ctx context.Context, tr puertos.Trabajador) error {
	_, err := t.tx.ExecContext(ctx, `INSERT INTO nom_trabajador (id, codigo, nombre_cifrado, ci_cifrada,
                        cargo, centro, salario_basico, estado, creado_en) VALUES (?,?,?,?,?,?,?,?,?)`,
		tr.ID, tr.Codigo, tr.NombreCifrado, tr.CICifrada, tr.Cargo, tr.Centro,
		tr.SalarioBasico, tr.Estado, tr.CreadoEn)
	return err
}

// InsertarConceptoNomina — concepto del catálogo firmado.
func (t *txDB) InsertarConceptoNomina(ctx context.Context, c puertos.ConceptoNomina) error {
	_, err := t.tx.ExecContext(ctx, `INSERT INTO nom_concepto (codigo, nombre, tipo, base, cuenta_gasto,
                        cuenta_pasivo, firma) VALUES (?,?,?,?,?,?,?)`,
		c.Codigo, c.Nombre, c.Tipo, c.Base, c.CuentaGasto, c.CuentaPasivo, c.Firma)
	return err
}

// InsertarTasaConcepto — publica una tasa con vigencia (historia inmutable).
func (t *txDB) InsertarTasaConcepto(ctx context.Context, tc puertos.TasaConcepto) error {
	_, err := t.tx.ExecContext(ctx, `INSERT INTO nom_tasa (id, concepto, vigente_desde, tasa_bp, firma,
                        creado_en) VALUES (?,?,?,?,?,?)`,
		tc.ID, tc.Concepto, tc.VigenteDesde, tc.TasaBP, tc.Firma, tc.CreadoEn)
	return err
}

// InsertarNomina — nómina procesada con sus líneas.
func (t *txDB) InsertarNomina(ctx context.Context, n *puertos.Nomina, lineas []puertos.LineaNomina) error {
	if _, err := t.tx.ExecContext(ctx, `INSERT INTO nom_nomina (id, ejercicio_id, periodo_id, anio, mes,
                        estado, total_devengado, total_retenciones, total_neto, procesada_por, procesada_en)
                        VALUES (?,?,?,?,?,?,?,?,?,?,?)`,
		n.ID, n.EjercicioID, n.PeriodoID, n.Anio, n.Mes, n.Estado, n.TotalDevengado,
		n.TotalRetenciones, n.TotalNeto, n.ProcesadaPor, n.ProcesadaEn); err != nil {
		return err
	}
	return insertarLineasNomina(ctx, t.tx, lineas)
}

// ReemplazarNomina — reproceso de una nómina calculada (estado procesada):
// sustituye líneas y totales; jamás toca una contabilizada (lo valida el servicio).
func (t *txDB) ReemplazarNomina(ctx context.Context, n *puertos.Nomina, lineas []puertos.LineaNomina) error {
	if _, err := t.tx.ExecContext(ctx, `DELETE FROM nom_linea WHERE nomina_id = ?`, n.ID); err != nil {
		return err
	}
	if _, err := t.tx.ExecContext(ctx, `UPDATE nom_nomina SET total_devengado = ?, total_retenciones = ?,
                        total_neto = ?, procesada_por = ?, procesada_en = ? WHERE id = ? AND estado = 'procesada'`,
		n.TotalDevengado, n.TotalRetenciones, n.TotalNeto, n.ProcesadaPor, n.ProcesadaEn, n.ID); err != nil {
		return err
	}
	return insertarLineasNomina(ctx, t.tx, lineas)
}

// insertarLineasNomina — anexa las líneas del período.
func insertarLineasNomina(ctx context.Context, tx *sql.Tx, lineas []puertos.LineaNomina) error {
	for _, l := range lineas {
		if _, err := tx.ExecContext(ctx, `INSERT INTO nom_linea (id, nomina_id, trabajador, centro,
                                devengado, retenciones, neto, detalle) VALUES (?,?,?,?,?,?,?,?)`,
			l.ID, l.NominaID, l.TrabajadorID, l.Centro, l.Devengado, l.Retenciones, l.Neto, l.Detalle); err != nil {
			return err
		}
	}
	return nil
}

// ActualizarNominaContabilizada — sella el estado y enlaza el comprobante.
func (t *txDB) ActualizarNominaContabilizada(ctx context.Context, id, estado, comprobanteID string) error {
	_, err := t.tx.ExecContext(ctx, `UPDATE nom_nomina SET estado = ?, comprobante_id = ? WHERE id = ?`,
		estado, comprobanteID, id)
	return err
}

// InsertarAccesoDatos — Ley 149/2022: la exportación queda registrada.
func (t *txDB) InsertarAccesoDatos(ctx context.Context, a puertos.AccesoDatos) error {
	_, err := t.tx.ExecContext(ctx, `INSERT INTO nom_acceso_datos (id, usuario, finalidad, registros,
                        creado_en) VALUES (?,?,?,?,?)`,
		a.ID, a.Usuario, a.Finalidad, a.Registros, a.CreadoEn)
	return err
}
