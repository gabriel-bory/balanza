package pruebas

import (
        "crypto/rand"
        "path/filepath"
        "strings"
        "testing"

        "balanza/internal/adaptadores/seg"
        "balanza/internal/adaptadores/sqlite"
        "balanza/internal/semillas"
)

// TestRendimientoAFTQueryPlans — EXPLAIN QUERY PLAN: 0 TABLE SCAN en las
// consultas nuevas de AFT, sesiones y MINFP (regla del proyecto, FASE 3).
func TestRendimientoAFTQueryPlans(t *testing.T) {
        ruta := filepath.Join(t.TempDir(), "balanza.db")
        clave := make([]byte, 32)
        if _, err := rand.Read(clave); err != nil {
                t.Fatalf("rand: %v", err)
        }
        cif, errC := seg.NuevoCifradorDatos(clave)
        if errC != nil {
                t.Fatalf("cifrador: %v", errC)
        }
        if err := semillas.Rehacer(ruta, cif); err != nil {
                t.Fatalf("sembrar: %v", err)
        }
        db, err := sqlite.Abrir(ruta)
        if err != nil {
                t.Fatalf("abrir: %v", err)
        }
        defer func() { _ = db.Cerrar() }()
        consultas := []string{
                `SELECT id, codigo, nombre FROM activo_fijo WHERE id = 'x'`,
                `SELECT * FROM activo_fijo WHERE estado = 'vigente'`,
                `SELECT * FROM aft_movimiento WHERE activo_id = 'x' ORDER BY rowid`,
                `SELECT * FROM sesion WHERE hash_token = 'x'`,
                `SELECT * FROM sesion WHERE usuario_id = 'x'`,
                `SELECT * FROM minfp_version WHERE vigente_desde <= '2026-12-18' ORDER BY vigente_desde DESC LIMIT 1`,
                `SELECT * FROM minfp_grupo WHERE version_id = 'x' ORDER BY codigo`,
                `SELECT id, nombre, rol, hash_clave FROM usuario WHERE nombre = 'x'`,
                `SELECT id, nombre, rol, hash_clave FROM usuario WHERE id = 'x'`,
                `SELECT * FROM aft_movimiento WHERE tipo = 'depreciacion' AND fecha >= '2026-01-01'`,
        }
        for _, q := range consultas {
                filas, err := db.QueryPlan(q)
                if err != nil {
                        t.Fatalf("EXPLAIN %q: %v", q, err)
                }
                for _, linea := range filas {
                        t.Logf("PLAN %s => %s", q, linea)
                        if contieneTablaScan(linea) {
                                t.Errorf("TABLE SCAN en %q: %s", q, linea)
                        }
                }
        }
}

// TestRendimientoInventarioNominaQueryPlans — EXPLAIN QUERY PLAN: 0 TABLE
// SCAN en TODAS las consultas de las migraciones 0005 (inventario) y 0006
// (nómina). Regla del proyecto: ningún listado nuevo recorre la tabla.
func TestRendimientoInventarioNominaQueryPlans(t *testing.T) {
        ruta := filepath.Join(t.TempDir(), "balanza.db")
        clave := make([]byte, 32)
        if _, err := rand.Read(clave); err != nil {
                t.Fatalf("rand: %v", err)
        }
        cif, errC := seg.NuevoCifradorDatos(clave)
        if errC != nil {
                t.Fatalf("cifrador: %v", errC)
        }
        if err := semillas.Rehacer(ruta, cif); err != nil {
                t.Fatalf("sembrar: %v", err)
        }
        db, err := sqlite.Abrir(ruta)
        if err != nil {
                t.Fatalf("abrir: %v", err)
        }
        defer func() { _ = db.Cerrar() }()
        consultas := []string{
                // 0005 · Inventarios: catálogo, kardex y ajustes.
                `SELECT codigo, nombre FROM inv_almacen WHERE codigo = 'PRI'`,
                `SELECT * FROM inv_articulo WHERE codigo = 'HARINA-500'`,
                `SELECT * FROM inv_articulo WHERE almacen = 'PRI' ORDER BY codigo`,
                `SELECT * FROM inv_movimiento WHERE articulo = 'HARINA-500' ORDER BY creado_en, rowid`,
                `SELECT * FROM inv_movimiento WHERE fecha >= '2026-01-01'`,
                `SELECT * FROM inv_movimiento WHERE tipo = 'salida' AND fecha >= '2026-01-01'`,
                `SELECT * FROM inv_ajuste WHERE estado = 'pendiente'`,
                `SELECT * FROM inv_ajuste WHERE articulo = 'HARINA-500'`,
                `SELECT * FROM inv_ajuste WHERE id = 'x'`,
                // 0006 · Nómina: identidad cifrada, catálogo firmado, tasas y períodos.
                `SELECT id, codigo, nombre_cifrado FROM nom_trabajador WHERE id = 'x'`,
                `SELECT id, codigo, nombre_cifrado FROM nom_trabajador WHERE codigo = 'TRAB-001'`,
                `SELECT * FROM nom_trabajador WHERE estado = 'activo'`,
                `SELECT codigo, nombre FROM nom_concepto WHERE codigo = 'RET-SS'`,
                `SELECT * FROM nom_tasa WHERE concepto = 'RET-SS' AND vigente_desde <= '2026-12-31'
                   ORDER BY vigente_desde DESC LIMIT 1`,
                `SELECT * FROM nom_nomina WHERE anio = 2026 AND mes = 12`,
                `SELECT * FROM nom_nomina WHERE id = 'x'`,
                `SELECT * FROM nom_linea WHERE nomina_id = 'x'`,
                `SELECT * FROM nom_acceso_datos WHERE usuario = 'marisol'`,
        }
        for _, q := range consultas {
                filas, err := db.QueryPlan(q)
                if err != nil {
                        t.Fatalf("EXPLAIN %q: %v", q, err)
                }
                for _, linea := range filas {
                        t.Logf("PLAN %s => %s", q, linea)
                        if contieneTablaScan(linea) {
                                t.Errorf("TABLE SCAN en %q: %s", q, linea)
                        }
                }
        }
}

// contieneTablaScan — true si el plan recorre la tabla completa: la forma
// moderna de SQLite es "SCAN tabla" y la legada "TABLE SCAN tabla". Los
// recorridos de índice ("SCAN … USING INDEX") no cuentan.
func contieneTablaScan(plan string) bool {
        return (strings.HasPrefix(plan, "SCAN ") || strings.HasPrefix(plan, "TABLE SCAN ")) &&
                !strings.Contains(plan, "USING INDEX")
}
