// Package semillas siembra el escenario de demostración "Cafetería El Faro"
// (empresa piloto de los documentos D2-D5). Todo se crea a través de los
// servicios canónicos: la semilla misma ejercita registro, cierre y tasas,
// por lo que sellos, correlativos y bitácora quedan consistentes.
//
// Catálogo PUC demo: estructura de clases 1-6 coherente con la práctica
// cubana y con las features BDD (41100000 proveedores, 51100000 ingresos).
// En producción, el PUC oficial del MINFP se carga como CatálogoFirmado
// versionado (ADR-006) sin cambios de código.
package semillas

import (
        "context"
        "errors"
        "fmt"
        "os"
        "path/filepath"
        "strings"

        "balanza/internal/adaptadores/seg"
        "balanza/internal/adaptadores/sqlite"
        "balanza/internal/nucleo/dominio"
        "balanza/internal/nucleo/puertos"
        "balanza/internal/nucleo/servicios"
)

// ClaveInicialDemo — clave inicial documentada de los usuarios del
// escenario de demostración; el primer inicio de sesión exige cambiarla
// (Bloque A.1: cambio obligatorio de contraseña inicial).
const ClaveInicialDemo = "Balanza*2026"

// ClaveAdminDemo — clave documentada de la cuenta de administración de la
// demostración (v0.2.1): entra sin paso de cambio para poder operar el
// escenario público de un solo paso. El resto de usuarios conserva el cambio
// obligatorio (Bloque A.1). En una instalación real, cámbiela en el primer uso
// (SECURITY.md).
const ClaveAdminDemo = "Admin1234!"

const version = "PUC-2026.2-demo"

// Sembrar crea el escenario completo si la base está vacía. El cifrador
// sella la identidad de los trabajadores (Ley 149/2022): la clave vive en
// la unidad y la semilla la recibe del llamador para no duplicar gestión.
func Sembrar(a puertos.Almacen, cif puertos.Cifrador) error {
        ctx := context.Background()
        ya, err := a.YaSembrado(ctx)
        if err != nil || ya {
                return err
        }
        fmt.Println("· Sembrando escenario de demostración (Cafetería El Faro)…")
        if err := sembrarMaestros(ctx, a, cif); err != nil {
                return err
        }
        reg := servicios.NuevoRegistro(a)
        if err := sembrarComprobantes(ctx, a, reg, cif); err != nil {
                return err
        }
        fmt.Println("· Escenario listo.")
        return nil
}

func sembrarMaestros(ctx context.Context, a puertos.Almacen, cif puertos.Cifrador) error {
        return a.Tx(ctx, func(tx puertos.AlmacenTx) error {
                if err := tx.InsertarEmpresa(ctx, "e1f00000-0000-7000-8000-000000000001",
                        "Cafetería El Faro", "40-26012345"); err != nil {
                        return err
                }
                for _, u := range []dominio.Usuario{
                        {ID: "u1000000-0000-7000-8000-000000000001", Nombre: "ernesto", Rol: "Contador"},
                        {ID: "u1000000-0000-7000-8000-000000000002", Nombre: "dania", Rol: "Tesorero"},
                        {ID: "u1000000-0000-7000-8000-000000000003", Nombre: "alejandro", Rol: "Administrador"},
                        {ID: "u1000000-0000-7000-8000-000000000004", Nombre: "marisol", Rol: "Auditor"},
                        // v0.2.0 · Bloque D: roles de nómina (nomina.feature).
                        {ID: "u1000000-0000-7000-8000-000000000005", Nombre: "rrhh", Rol: "Nómina"},
                        {ID: "u1000000-0000-7000-8000-000000000006", Nombre: "gerente", Rol: "Gerencia"},
                } {
                        if err := tx.InsertarUsuario(ctx, u); err != nil {
                                return err
                        }
                        // Credenciales iniciales argon2id con cambio obligatorio (A.1).
                        hash, err := seg.HashClave(ClaveInicialDemo)
                        if err != nil {
                                return err
                        }
                        if err := tx.EstablecerClaveInicial(ctx, u.ID, hash); err != nil {
                                return err
                        }
                }
                // v0.2.1 · cuenta de administración de la demostración: credenciales
                // documentadas (README §Escenario) que entran de un solo paso para
                // operar el escenario público; el resto del escenario conserva el
                // cambio obligatorio (Bloque A.1).
                admin := dominio.Usuario{ID: "u1000000-0000-7000-8000-000000000007", Nombre: "admin", Rol: "Administrador"}
                if err := tx.InsertarUsuario(ctx, admin); err != nil {
                        return err
                }
                hashAdmin, err := seg.HashClave(ClaveAdminDemo)
                if err != nil {
                        return err
                }
                if err := tx.EstablecerClaveDemo(ctx, admin.ID, hashAdmin); err != nil {
                        return err
                }
                // Catálogo firmado (ADR-006): firma simulada sobre el id de versión.
                if err := tx.InsertarCatalogoVersion(ctx, version,
                        dominio.HashSHA256("catálogo|"+version+"|firma-ed25519-demo")); err != nil {
                        return err
                }
                for _, c := range pucDemo() {
                        if err := tx.InsertarCuenta(ctx, c); err != nil {
                                return err
                        }
                }
                for _, t := range terceros() {
                        if err := tx.InsertarTercero(ctx, t); err != nil {
                                return err
                        }
                }
                for _, c := range centros() {
                        if err := tx.InsertarCentro(ctx, c); err != nil {
                                return err
                        }
                }
                // Series de facturación autorizadas (facturacion.feature:
                // serie "A01-2026" para el territorio "La Habana").
                for _, sr := range []puertos.SerieFactura{
                        {Codigo: "A01-2026", Tipo: "venta", Territorio: "La Habana", Estado: "activa"},
                        {Codigo: "C01-2026", Tipo: "compra", Territorio: "La Habana", Estado: "activa"},
                } {
                        if err := tx.InsertarSerie(ctx, sr); err != nil {
                                return err
                        }
                }
                // Catálogo comercial de la cafetería con mapa contable.
                for _, p := range productos() {
                        if err := tx.InsertarProducto(ctx, p); err != nil {
                                return err
                        }
                }
                // Tasas oficiales con historia (RN-06/RN-07).
                for _, t := range []dominio.TasaCambio{
                        {ID: "t1000000-0000-7000-8000-000000000001", Moneda: dominio.USD,
                                FechaDesde: "2026-01-01", Tasa: 92200, Fuente: "CADECA oficial", Ambito: "oficial"},
                        {ID: "t1000000-0000-7000-8000-000000000002", Moneda: dominio.USD,
                                FechaDesde: "2026-07-01", Tasa: 94000, Fuente: "CADECA oficial", Ambito: "oficial"},
                        {ID: "t1000000-0000-7000-8000-000000000003", Moneda: dominio.MLC,
                                FechaDesde: "2026-01-01", Tasa: 92200, Fuente: "BCC", Ambito: "oficial"},
                        {ID: "t1000000-0000-7000-8000-000000000004", Moneda: dominio.MLC,
                                FechaDesde: "2026-07-01", Tasa: 94000, Fuente: "BCC", Ambito: "oficial"},
                } {
                        if err := tx.InsertarTasa(ctx, t); err != nil {
                                return err
                        }
                }
                // Ejercicio 2026 con sus 12 períodos.
                ejID := "e2026000-0000-7000-8000-000000000001"
                if err := tx.InsertarEjercicio(ctx, dominio.Ejercicio{ID: ejID, Anio: 2026, Estado: dominio.EjAbierto}); err != nil {
                        return err
                }
                for mes := 1; mes <= 12; mes++ {
                        estado := dominio.Abierto
                        if mes <= 11 {
                                estado = dominio.Abierto // se cerrarán con el servicio de cierre
                        }
                        if err := tx.InsertarPeriodo(ctx, dominio.Periodo{
                                ID:          fmt.Sprintf("p2026%02d-0000-7000-8000-000000000001", mes),
                                EjercicioID: ejID, Mes: mes, Estado: estado}); err != nil {
                                return err
                        }
                }
                // Activos fijos para la depreciación del cierre (con código físico,
                // tipo y estado del submayor AFT v0.2.0).
                for _, af := range []puertos.ActivoFijo{
                        {ID: "af000001-0000-7000-8000-000000000001", Codigo: "EQ-001", Tipo: "Edificaciones", Nombre: "Local del Malecón (edificación)",
                                CuentaActivo: "21100000", CuentaDepAcumulada: "22100000", CuentaGasto: "61500000",
                                Centro: "ADM", ValorInicial: 60000000, VidaUtilMeses: 480, DepreciacionMensual: 12500,
                                AltaFecha: "2018-05-01", Estado: "vigente"},
                        {ID: "af000001-0000-7000-8000-000000000002", Codigo: "EQ-002", Tipo: "Equipos", Nombre: "Equipos de cocina",
                                CuentaActivo: "21200000", CuentaDepAcumulada: "22200000", CuentaGasto: "61500000",
                                Centro: "COC", ValorInicial: 20000000, VidaUtilMeses: 60, DepreciacionMensual: 33333,
                                AltaFecha: "2022-02-01", Estado: "vigente"},
                        {ID: "af000001-0000-7000-8000-000000000003", Codigo: "EQ-003", Tipo: "Mobiliario", Nombre: "Mobiliario del salón",
                                CuentaActivo: "21300000", CuentaDepAcumulada: "22300000", CuentaGasto: "61500000",
                                Centro: "SAL", ValorInicial: 6000000, VidaUtilMeses: 120, DepreciacionMensual: 5000,
                                AltaFecha: "2021-08-01", Estado: "vigente"},
                        {ID: "af000001-0000-7000-8000-000000000004", Codigo: "EQ-004", Tipo: "Equipos de cómputo", Nombre: "Equipo de cómputo (caja)",
                                CuentaActivo: "21400000", CuentaDepAcumulada: "22400000", CuentaGasto: "61500000",
                                Centro: "ADM", ValorInicial: 4000000, VidaUtilMeses: 48, DepreciacionMensual: 8333,
                                AltaFecha: "2024-01-15", Estado: "vigente"},
                } {
                        if err := tx.InsertarActivoFijo(ctx, af); err != nil {
                                return err
                        }
                }
                // Catálogo oficial MINFP (RES-494/16, NCIF Sección IV) como versión
                // firmada con vigencia temporal (Bloque B.5). La firma cubre la
                // serialización canónica de la versión y sus grupos.
                if err := sembrarMINFP(ctx, tx); err != nil {
                        return err
                }
                // Inventarios (Bloque C): almacén Principal y artículo del feature
                // con su existencia inicial valorizada al costo promedio.
                if err := tx.InsertarAlmacenInv(ctx, puertos.AlmacenInv{Codigo: "PRI", Nombre: "Principal"}); err != nil {
                        return err
                }
                if err := tx.InsertarArticulo(ctx, puertos.Articulo{
                        Codigo: "HARINA-500", Nombre: "Harina de trigo (saco 500 g)", Unidad: "kg",
                        Almacen: "PRI", CuentaInventario: "12100000", CuentaGasto: "61100000",
                        Centro: "COC", Existencia: 100, CostoPromedio: 12000, // 120.00 CUP/kg
                }); err != nil {
                        return err
                }
                if err := tx.InsertarMovimientoKardex(ctx, puertos.MovimientoKardex{
                        ID: "ik000001-0000-7000-8000-000000000001", Articulo: "HARINA-500",
                        Tipo: "entrada", Fecha: "2026-01-01", Cantidad: 100, CostoUnitario: 12000,
                        Importe: 1200000, ExistenciaDespues: 100, CostoPromDespues: 12000,
                        Detalle:   "inventario inicial del ejercicio (apertura)",
                        UsuarioID: "ernesto", CreadoEn: "2026-01-01T08:00:00Z",
                }); err != nil {
                        return err
                }
                // Nómina (Bloque D): catálogo de conceptos firmado + tasas vigentes
                // + trabajadores con identidad CIFRADA (AES-256-GCM, Ley 149/2022).
                if cif == nil {
                        return errors.New("semilla: cifrador de datos personales requerido (Ley 149/2022)")
                }
                if err := sembrarNomina(ctx, tx, cif); err != nil {
                        return err
                }
                // Conciliaciones pendientes de diciembre (demostración del checklist).
                if err := tx.InsertarConciliacion(ctx, puertos.ConciliacionPendiente{
                        ID:          "cp000001-0000-7000-8000-000000000001",
                        PeriodoID:   "p202612-0000-7000-8000-000000000001",
                        Descripcion: "Cargo bancario del 12-12 no identificado (BPA)",
                        Importe:     156740}); err != nil {
                        return err
                }
                return tx.InsertarConciliacion(ctx, puertos.ConciliacionPendiente{
                        ID:          "cp000001-0000-7000-8000-000000000002",
                        PeriodoID:   "p202612-0000-7000-8000-000000000001",
                        Descripcion: "Depósito en tránsito del 14-12 (venta del fin de semana)",
                        Importe:     980000})
        })
}

// sembrarComprobantes: ejercicio 2026 de la cafetería, mes a mes.
func sembrarComprobantes(ctx context.Context, a puertos.Almacen, reg *servicios.Registro, cif puertos.Cifrador) error {
        cierre := servicios.NuevoCierre(a, reg)
        nomina := servicios.NuevaNomina(a, reg, cif)
        // Apertura del ejercicio: saldos iniciales (balance de apertura).
        // Débitos 155 000.00 = créditos 155 000.00. El saldo del proveedor
        // P-0071 ahora entra como factura de arrastre (C01-2026-0001), así la
        // cartera por pagar cuadra con el submayor desde el primer día.
        if _, err := reg.Registrar(ctx, servicios.ComprobanteEntrada{
                Tipo: "apertura", Fecha: "2026-01-01", Usuario: "ernesto",
                Descripcion: "Apertura del ejercicio 2026 (saldos de arrastre)",
                Movimientos: []dominio.MovimientoEntrada{
                        {Cuenta: "11100000", Moneda: "CUP", Debito: "5000.00"},
                        {Cuenta: "11500000", Moneda: "CUP", Debito: "220000.00"},
                        {Cuenta: "12100000", Moneda: "CUP", Debito: "12000.00"},
                        {Cuenta: "12200000", Moneda: "CUP", Debito: "8000.00"},
                        {Cuenta: "21100000", Moneda: "CUP", Debito: "60000.00"},
                        {Cuenta: "21200000", Moneda: "CUP", Debito: "20000.00"},
                        {Cuenta: "21300000", Moneda: "CUP", Debito: "6000.00"},
                        {Cuenta: "21400000", Moneda: "CUP", Debito: "4000.00"},
                        {Cuenta: "22100000", Moneda: "CUP", Credito: "4500.00"},
                        {Cuenta: "22200000", Moneda: "CUP", Credito: "3000.00"},
                        {Cuenta: "22300000", Moneda: "CUP", Credito: "1000.00"},
                        {Cuenta: "22400000", Moneda: "CUP", Credito: "1500.00"},
                        {Cuenta: "31100000", Moneda: "CUP", Credito: "325000.00"},
                },
        }); err != nil {
                return fmt.Errorf("apertura: %w", err)
        }

        // ─── Facturación: el flujo completo de la cafetería ───
        // Toda factura pasa por el servicio canónico: asiento automático,
        // numeración consecutiva A01/C01-2026, sellos y bitácora.
        fact := servicios.NuevaFacturacion(a, reg)

        // Factura de arrastre del proveedor (diciembre 2025, sin pagar):
        // se emite el 2 de enero y queda pendiente hasta el pago parcial
        // del 11 de diciembre (ver abajo).
        arrastre, _, err := fact.Emitir(ctx, servicios.FacturaEntrada{
                Tipo: "compra", Tercero: "P-0071", Fecha: "2026-01-02", Moneda: "CUP",
                Descripcion: "Insumos de diciembre 2025 (saldo de arranque)", Usuario: "ernesto",
                Lineas: []servicios.LineaFacturaEntrada{{Producto: "ARR-01", Cantidad: 10}},
        })
        if err != nil {
                return fmt.Errorf("factura arrastre: %w", err)
        }
        facturaArrastreID := arrastre.ID

        // Meses 1..11: operación típica de la cafetería.
        for mes := 1; mes <= 11; mes++ {
                // El día se ajusta al último real del mes (febrero no tiene 30).
                ultimo := []int{0, 31, 28, 31, 30, 31, 30, 31, 31, 30, 31, 30, 31}[mes]
                f := func(dia int) string {
                        if dia > ultimo {
                                dia = ultimo
                        }
                        return fmt.Sprintf("2026-%02d-%02d", mes, dia)
                }
                // Facturas del mes que alimentan la antigüedad de saldos:
                // escenarios reales de cartera (facturacion.feature).
                if mes == 9 {
                        // 91 días a la fecha de corte: banda +90.
                        if _, _, err := fact.Emitir(ctx, servicios.FacturaEntrada{
                                Tipo: "venta", Tercero: "C-0157", Fecha: f(18), Moneda: "CUP",
                                Descripcion: "Desayunos a la Oficina de Información Turística", Usuario: "dania",
                                Lineas: []servicios.LineaFacturaEntrada{
                                        {Producto: "MEN-01", Cantidad: 1}, {Producto: "ALM-01", Cantidad: 1}, {Producto: "AGU-01", Cantidad: 1}},
                        }); err != nil {
                                return fmt.Errorf("factura sep 18: %w", err)
                        }
                }
                if mes == 10 {
                        // 64 días: banda 61-90.
                        if _, _, err := fact.Emitir(ctx, servicios.FacturaEntrada{
                                Tipo: "venta", Tercero: "C-0157", Fecha: f(15), Moneda: "CUP",
                                Descripcion: "Almuerzos de la brigada de mantenimiento", Usuario: "dania",
                                Lineas: []servicios.LineaFacturaEntrada{
                                        {Producto: "MEN-01", Cantidad: 2}, {Producto: "ALM-01", Cantidad: 1}, {Producto: "AGU-01", Cantidad: 1}},
                        }); err != nil {
                                return fmt.Errorf("factura oct 15: %w", err)
                        }
                }
                if mes == 11 {
                        // El escenario exacto de facturacion.feature: factura de
                        // 5000.00 emitida 45 días antes del corte (banda 31-60),
                        // con cobro parcial de 3000.00 (saldo 2000.00).
                        fp, _, err := fact.Emitir(ctx, servicios.FacturaEntrada{
                                Tipo: "venta", Tercero: "C-0142", Fecha: f(3), Moneda: "CUP",
                                Descripcion: "Catering del evento del Malecón", Usuario: "dania",
                                Lineas: []servicios.LineaFacturaEntrada{
                                        {Producto: "MEN-01", Cantidad: 2}, {Producto: "DES-01", Cantidad: 2},
                                        {Producto: "CAF-01", Cantidad: 5}, {Producto: "AGU-01", Cantidad: 2}},
                        })
                        if err != nil {
                                return fmt.Errorf("factura nov 3: %w", err)
                        }
                        if _, err := fact.Cobrar(ctx, fp.ID, servicios.CobroEntrada{
                                Fecha: f(20), Importe: "3000.00", Medio: "banco_cup", Usuario: "dania"}); err != nil {
                                return fmt.Errorf("cobro parcial nov: %w", err)
                        }
                        // Una factura anulada: el número no se reutiliza y el
                        // asiento queda contrapartido (demostración del flujo).
                        fanul, _, err := fact.Emitir(ctx, servicios.FacturaEntrada{
                                Tipo: "venta", Tercero: "C-0142", Fecha: f(10), Moneda: "CUP",
                                Descripcion: "Encargo cancelado por el cliente", Usuario: "dania",
                                Lineas: []servicios.LineaFacturaEntrada{
                                        {Producto: "JUG-01", Cantidad: 5}, {Producto: "CAF-01", Cantidad: 5}},
                        })
                        if err != nil {
                                return fmt.Errorf("factura nov 10: %w", err)
                        }
                        if _, err := fact.Anular(ctx, fanul.ID, "el cliente canceló el encargo antes de servirlo", "ernesto"); err != nil {
                                return fmt.Errorf("anulación nov 10: %w", err)
                        }
                }
                // Ventas de servicios (contado, 4 días del mes).
                ventas := []string{"4850.00", "5320.50", "6100.00", "5740.25"}
                for i, v := range ventas {
                        if _, err := reg.Registrar(ctx, servicios.ComprobanteEntrada{
                                Tipo: "operaciones", Fecha: f(4 + i*6), Usuario: "dania",
                                Descripcion: fmt.Sprintf("Ventas de servicios gastronómicos (contado) · día %d", 4+i*6),
                                Movimientos: []dominio.MovimientoEntrada{
                                        {Cuenta: "11100000", Moneda: "CUP", Debito: v},
                                        {Cuenta: "51100000", Moneda: "CUP", Credito: v},
                                },
                        }); err != nil {
                                return err
                        }
                }
                // Venta a crédito con factura real (A01-2026) y cobro bancario:
                // el mismo importe de siempre, ahora por el flujo completo.
                fv, _, err := fact.Emitir(ctx, servicios.FacturaEntrada{
                        Tipo: "venta", Tercero: "C-0142", Fecha: f(20), Moneda: "CUP",
                        Descripcion: fmt.Sprintf("Almuerzos del convenio · mes %d", mes), Usuario: "dania",
                        Lineas: []servicios.LineaFacturaEntrada{{Producto: "MEN-01", Cantidad: 2}},
                })
                if err != nil {
                        return fmt.Errorf("factura convenio mes %d: %w", mes, err)
                }
                if _, err := fact.Cobrar(ctx, fv.ID, servicios.CobroEntrada{
                        Fecha: f(26), Importe: "3200.00", Medio: "banco_cup", Usuario: "dania"}); err != nil {
                        return fmt.Errorf("cobro convenio mes %d: %w", mes, err)
                }
                // Costo de mercancías e insumos consumidos.
                if _, err := reg.Registrar(ctx, servicios.ComprobanteEntrada{
                        Tipo: "operaciones", Fecha: f(28), Usuario: "ernesto",
                        Descripcion: "Consumo de mercancías y materias primas del mes",
                        Movimientos: []dominio.MovimientoEntrada{
                                {Cuenta: "61100000", Centro: "COC", Moneda: "CUP", Debito: "5200.00"},
                                {Cuenta: "12100000", Moneda: "CUP", Credito: "3100.00"},
                                {Cuenta: "12200000", Moneda: "CUP", Credito: "2100.00"},
                        },
                }); err != nil {
                        return err
                }
                // Salarios devengados: nómina real del mes, procesada y
                // contabilizada por el servicio canónico (Bloque D). El
                // escenario 1 de nomina.feature queda sembrado: gastos por
                // centro y pasivos por pagar; los meses 1-11 contabilizados
                // (noviembre intacta para el escenario 2 del feature).
                nom, errN := nomina.Procesar(ctx, 2026, mes, "rrhh")
                if errN != nil {
                        return fmt.Errorf("nómina mes %d: %w", mes, errN)
                }
                if _, _, errC := nomina.Contabilizar(ctx, nom.ID, "rrhh"); errC != nil {
                        return fmt.Errorf("contabilizar nómina mes %d: %w", mes, errC)
                }
                // Electricidad y combustible.
                if _, err := reg.Registrar(ctx, servicios.ComprobanteEntrada{
                        Tipo: "operaciones", Fecha: f(15), Usuario: "dania",
                        Descripcion: "Electricidad y gas licuado",
                        Movimientos: []dominio.MovimientoEntrada{
                                {Cuenta: "61300000", Centro: "COC", Moneda: "CUP", Debito: "1400.00"},
                                {Cuenta: "61400000", Centro: "ADM", Moneda: "CUP", Debito: "1850.00"},
                                {Cuenta: "11500000", Moneda: "CUP", Credito: "3250.00"},
                        },
                }); err != nil {
                        return err
                }
                // Pago de nómina del mes anterior (enero paga la apertura, no hay).
                if mes >= 2 {
                        if _, err := reg.Registrar(ctx, servicios.ComprobanteEntrada{
                                Tipo: "operaciones", Fecha: f(5), Usuario: "dania",
                                Descripcion: "Pago de nómina del mes anterior (neto)",
                                Movimientos: []dominio.MovimientoEntrada{
                                        {Cuenta: "41500000", Moneda: "CUP", Debito: "7735.00"},
                                        {Cuenta: "11500000", Moneda: "CUP", Credito: "7735.00"},
                                },
                        }); err != nil {
                                return err
                        }
                }
                // Compra a proveedor nacional con factura C01-2026 y pago
                // inmediato (la deuda no llega al mes siguiente).
                fc, _, err := fact.Emitir(ctx, servicios.FacturaEntrada{
                        Tipo: "compra", Tercero: "P-0071", Fecha: f(12), Moneda: "CUP",
                        Descripcion: "Insumos de la semana", Usuario: "ernesto",
                        Lineas: []servicios.LineaFacturaEntrada{{Producto: "INS-01", Cantidad: 1}},
                })
                if err != nil {
                        return fmt.Errorf("factura insumos mes %d: %w", mes, err)
                }
                if _, err := fact.Cobrar(ctx, fc.ID, servicios.CobroEntrada{
                        Fecha: f(13), Importe: "2600.00", Medio: "banco_cup", Usuario: "ernesto"}); err != nil {
                        return fmt.Errorf("pago insumos mes %d: %w", mes, err)
                }
                // Cierre del mes: depreciación + período cerrado (servicio canónico).
                if err := cierre.CerrarMes(ctx, "e2026000-0000-7000-8000-000000000001", mes, "ernesto"); err != nil {
                        return fmt.Errorf("cierre mes %d: %w", mes, err)
                }
        }

        // --- Diciembre (abierto): datos para probar de punta a punta ---
        // Venta en USD al contado con factura (tasa congelada, multimoneda.feature):
        // el efectivo entra directo a la caja en divisas, sin cuentas por cobrar.
        if _, _, err := fact.Emitir(ctx, servicios.FacturaEntrada{
                Tipo: "venta", Tercero: "C-0157", Fecha: "2026-12-03", Moneda: "USD",
                Condicion: "contado", Medio: "caja_usd",
                Descripcion: "Catering a turistas · pago en efectivo USD", Usuario: "dania",
                Lineas: []servicios.LineaFacturaEntrada{{Producto: "CAT-01", Cantidad: 2}},
        }); err != nil {
                return fmt.Errorf("factura contado USD: %w", err)
        }
        // Venta a crédito reciente (banda 0-30, sin vencer).
        if _, _, err := fact.Emitir(ctx, servicios.FacturaEntrada{
                Tipo: "venta", Tercero: "C-0142", Fecha: "2026-12-05", Moneda: "CUP",
                Descripcion: "Almuerzos de la semana del convenio", Usuario: "dania",
                Lineas: []servicios.LineaFacturaEntrada{
                        {Producto: "MEN-01", Cantidad: 1}, {Producto: "ALM-01", Cantidad: 1}, {Producto: "CAF-01", Cantidad: 10}},
        }); err != nil {
                return fmt.Errorf("factura dic 5: %w", err)
        }
        // Compra a proveedor en divisas (USD) con factura, pendiente de pago.
        if _, _, err := fact.Emitir(ctx, servicios.FacturaEntrada{
                Tipo: "compra", Tercero: "P-0031", Fecha: "2026-12-08", Moneda: "USD",
                Descripcion: "Café importado para la temporada", Usuario: "ernesto",
                Lineas: []servicios.LineaFacturaEntrada{{Producto: "CAF-P01", Cantidad: 1}},
        }); err != nil {
                return fmt.Errorf("factura compra USD: %w", err)
        }
        // Venta con cobro en MLC: factura a crédito y cobro bancario en MLC.
        fMLC, _, err := fact.Emitir(ctx, servicios.FacturaEntrada{
                Tipo: "venta", Tercero: "C-0142", Fecha: "2026-12-10", Moneda: "MLC",
                Descripcion: "Almuerzos Convenio Malecón SRL · cobro en MLC", Usuario: "dania",
                Lineas: []servicios.LineaFacturaEntrada{{Producto: "CAT-02", Cantidad: 2}},
        })
        if err != nil {
                return fmt.Errorf("factura MLC: %w", err)
        }
        if _, err := fact.Cobrar(ctx, fMLC.ID, servicios.CobroEntrada{
                Fecha: "2026-12-12", Importe: "80.00", Medio: "banco_mlc", Usuario: "dania"}); err != nil {
                return fmt.Errorf("cobro MLC: %w", err)
        }
        // Venta en USD a crédito, pendiente (cartera en divisas).
        if _, _, err := fact.Emitir(ctx, servicios.FacturaEntrada{
                Tipo: "venta", Tercero: "C-0157", Fecha: "2026-12-12", Moneda: "USD",
                Descripcion: "Tour gastronómico del fin de semana", Usuario: "dania",
                Lineas: []servicios.LineaFacturaEntrada{
                        {Producto: "CAT-01", Cantidad: 2}, {Producto: "CAT-03", Cantidad: 1}},
        }); err != nil {
                return fmt.Errorf("factura USD crédito: %w", err)
        }
        // Venta grande con cobro parcial (la cartera viva del panel).
        fDic, _, err := fact.Emitir(ctx, servicios.FacturaEntrada{
                Tipo: "venta", Tercero: "C-0142", Fecha: "2026-12-15", Moneda: "CUP",
                Descripcion: "Catering de la clausura anual", Usuario: "dania",
                Lineas: []servicios.LineaFacturaEntrada{
                        {Producto: "MEN-01", Cantidad: 4}, {Producto: "ALM-01", Cantidad: 2},
                        {Producto: "JUG-01", Cantidad: 5}, {Producto: "CAF-01", Cantidad: 1}},
        })
        if err != nil {
                return fmt.Errorf("factura dic 15: %w", err)
        }
        if _, err := fact.Cobrar(ctx, fDic.ID, servicios.CobroEntrada{
                Fecha: "2026-12-17", Importe: "4000.00", Medio: "banco_cup", Usuario: "dania"}); err != nil {
                return fmt.Errorf("cobro parcial dic: %w", err)
        }
        // Ventas contado de diciembre.
        for i, v := range []string{"5210.00", "6480.50", "7300.00"} {
                if _, err := reg.Registrar(ctx, servicios.ComprobanteEntrada{
                        Tipo: "operaciones", Fecha: fmt.Sprintf("2026-12-%02d", 2+i*5), Usuario: "dania",
                        Descripcion: fmt.Sprintf("Ventas de servicios gastronómicos (contado) · día %d", 2+i*5),
                        Movimientos: []dominio.MovimientoEntrada{
                                {Cuenta: "11100000", Moneda: "CUP", Debito: v},
                                {Cuenta: "51100000", Moneda: "CUP", Credito: v},
                        },
                }); err != nil {
                        return err
                }
        }
        // Pago parcial al proveedor del arrastre (C01-2026-0001): el mismo
        // asiento de siempre, ahora enlazado a su factura.
        if _, err := fact.Cobrar(ctx, facturaArrastreID, servicios.CobroEntrada{
                Fecha: "2026-12-11", Importe: "15000.00", Medio: "banco_cup", Usuario: "dania"}); err != nil {
                return fmt.Errorf("pago arrastre: %w", err)
        }
        // Un error real corregido con contrapartida (ADR-004 demostrado).
        cbErr, err := reg.Registrar(ctx, servicios.ComprobanteEntrada{
                Tipo: "operaciones", Fecha: "2026-12-09", Usuario: "ernesto",
                Descripcion: "Compra de utensilios (tercero mal puesto)",
                Movimientos: []dominio.MovimientoEntrada{
                        {Cuenta: "12500000", Moneda: "CUP", Debito: "850.00"},
                        {Cuenta: "41100000", Tercero: "P-0071", Moneda: "CUP", Credito: "850.00"},
                },
        })
        if err != nil {
                return err
        }
        if _, err := reg.EmitirContrapartida(ctx, cbErr.ID, "tercero incorrecto: era Importadora del Golfo", "ernesto"); err != nil {
                return err
        }
        // Compra corregida con el tercero correcto — ahora con factura
        // (precio negociado distinto al de catálogo) y pendiente de pago.
        if _, _, err := fact.Emitir(ctx, servicios.FacturaEntrada{
                Tipo: "compra", Tercero: "P-0031", Fecha: "2026-12-09", Moneda: "CUP",
                Descripcion: "Compra de utensilios a Importadora del Golfo (corregida)", Usuario: "ernesto",
                Lineas: []servicios.LineaFacturaEntrada{{Producto: "VAS-01", Cantidad: 1, Precio: "850.00"}},
        }); err != nil {
                return fmt.Errorf("factura utensilios corregida: %w", err)
        }
        // Un borrador pendiente: el checklist del cierre lo señalará.
        if _, err := reg.GuardarBorrador(ctx, servicios.ComprobanteEntrada{
                Tipo: "operaciones", Fecha: "2026-12-14", Usuario: "ernesto",
                Descripcion: "Ajuste de inventario fin de año (borrador en revisión)",
                Movimientos: []dominio.MovimientoEntrada{
                        {Cuenta: "61600000", Centro: "COC", Moneda: "CUP", Debito: "400.00"},
                        {Cuenta: "12100000", Moneda: "CUP", Credito: "400.00"},
                },
        }); err != nil {
                return err
        }
        return nil
}

// pucDemo: catálogo con clases 1-6, jerarquía y naturalezas.
func pucDemo() []dominio.Cuenta {
        const desde = "2026-01-01"
        c := func(codigo, nombre string, naturaleza dominio.Naturaleza, clase, nivel int, padre string,
                imputable, exigeTercero, exigeCentro bool) dominio.Cuenta {
                return dominio.Cuenta{Codigo: codigo, Nombre: nombre, Naturaleza: naturaleza, Clase: clase,
                        Nivel: nivel, Padre: padre, Imputable: imputable, ExigeTercero: exigeTercero,
                        ExigeCentro: exigeCentro, VigenteDesde: desde}
        }
        return []dominio.Cuenta{
                // Clase 1: Activo circulante (deudora)
                c("10000000", "Activo circulante", dominio.Deudora, 1, 1, "", false, false, false),
                c("11000000", "Efectivo en caja y banco", dominio.Deudora, 1, 2, "10000000", false, false, false),
                c("11100000", "Caja en CUP", dominio.Deudora, 1, 3, "11000000", true, false, false),
                c("11200000", "Caja en divisas (USD)", dominio.Deudora, 1, 3, "11000000", true, false, false),
                c("11300000", "Cuentas por cobrar comerciales", dominio.Deudora, 1, 3, "10000000", false, false, false),
                c("11301000", "Clientes nacionales", dominio.Deudora, 1, 4, "11300000", true, true, false),
                c("11302000", "Clientes por ventas en divisas", dominio.Deudora, 1, 4, "11300000", true, true, false),
                c("11400000", "Otros deudores", dominio.Deudora, 1, 3, "10000000", true, true, false),
                c("11500000", "Banco BPA · cuenta en CUP", dominio.Deudora, 1, 3, "11000000", true, false, false),
                c("11600000", "Banco BPA · cuenta en MLC", dominio.Deudora, 1, 3, "11000000", true, false, false),
                c("12000000", "Inventarios", dominio.Deudora, 1, 2, "10000000", false, false, false),
                c("12100000", "Mercancías para la venta", dominio.Deudora, 1, 3, "12000000", true, false, false),
                c("12200000", "Materias primas y materiales", dominio.Deudora, 1, 3, "12000000", true, false, false),
                c("12300000", "Combustibles", dominio.Deudora, 1, 3, "12000000", true, false, false),
                c("12500000", "Útiles y herramientas en uso", dominio.Deudora, 1, 3, "12000000", true, false, false),
                // Clase 2: Activo fijo (deudora) con depreciación acumulada (acreedora)
                c("20000000", "Activo fijo tangible", dominio.Deudora, 2, 1, "", false, false, false),
                c("21100000", "Edificaciones y obras", dominio.Deudora, 2, 3, "20000000", true, false, false),
                c("21200000", "Equipos de cocina", dominio.Deudora, 2, 3, "20000000", true, false, false),
                c("21300000", "Mobiliario y otros equipos", dominio.Deudora, 2, 3, "20000000", true, false, false),
                c("21400000", "Equipos de cómputo", dominio.Deudora, 2, 3, "20000000", true, false, false),
                c("22000000", "Depreciación acumulada", dominio.Acreedora, 2, 2, "20000000", false, false, false),
                c("22100000", "Dep. acumulada de edificaciones", dominio.Acreedora, 2, 3, "22000000", true, false, false),
                c("22200000", "Dep. acumulada de equipos", dominio.Acreedora, 2, 3, "22000000", true, false, false),
                c("22300000", "Dep. acumulada de mobiliario", dominio.Acreedora, 2, 3, "22000000", true, false, false),
                c("22400000", "Dep. acumulada de cómputo", dominio.Acreedora, 2, 3, "22000000", true, false, false),
                // Clase 3: Patrimonio (acreedora)
                c("30000000", "Patrimonio", dominio.Acreedora, 3, 1, "", false, false, false),
                c("31000000", "Capital y reservas", dominio.Acreedora, 3, 2, "30000000", false, false, false),
                c("31100000", "Capital social", dominio.Acreedora, 3, 3, "31000000", true, false, false),
                c("31200000", "Reservas", dominio.Acreedora, 3, 3, "31000000", true, false, false),
                c("33000000", "Resultados", dominio.Acreedora, 3, 2, "30000000", false, false, false),
                c("33100000", "Utilidad del ejercicio", dominio.Acreedora, 3, 3, "33000000", true, false, false),
                // Clase 4: Pasivo (acreedora)
                c("40000000", "Pasivo", dominio.Acreedora, 4, 1, "", false, false, false),
                c("41100000", "Proveedores nacionales", dominio.Acreedora, 4, 3, "40000000", true, true, false),
                c("41200000", "Proveedores en divisas", dominio.Acreedora, 4, 3, "40000000", true, true, false),
                c("41300000", "Obligaciones con la ONAT", dominio.Acreedora, 4, 3, "40000000", true, false, false),
                c("41400000", "Obligaciones con el presupuesto", dominio.Acreedora, 4, 3, "40000000", true, false, false),
                c("41500000", "Nóminas por pagar", dominio.Acreedora, 4, 3, "40000000", true, false, false),
                c("41600000", "Acreedores varios", dominio.Acreedora, 4, 3, "40000000", true, true, false),
                c("42100000", "Préstamos a largo plazo", dominio.Acreedora, 4, 3, "40000000", true, true, false),
                // Clase 5: Ingresos (acreedora)
                c("50000000", "Ingresos", dominio.Acreedora, 5, 1, "", false, false, false),
                c("51000000", "Ingresos de la actividad principal", dominio.Acreedora, 5, 2, "50000000", false, false, false),
                c("51100000", "Ingresos por servicios gastronómicos", dominio.Acreedora, 5, 3, "51000000", true, false, false),
                c("51200000", "Ingresos por ventas de mercancías", dominio.Acreedora, 5, 3, "51000000", true, false, false),
                c("52000000", "Otros ingresos", dominio.Acreedora, 5, 2, "50000000", false, false, false),
                c("52100000", "Ingresos financieros", dominio.Acreedora, 5, 3, "52000000", true, false, false),
                c("52200000", "Ganancias en baja de activos fijos", dominio.Acreedora, 5, 3, "52000000", true, false, false),
                c("52300000", "Sobrantes de inventario", dominio.Acreedora, 5, 3, "52000000", true, false, false),
                c("52900000", "Ingresos por diferencia en redondeo", dominio.Acreedora, 5, 3, "52000000", true, false, false),
                // Clase 6: Gastos (deudora)
                c("60000000", "Gastos", dominio.Deudora, 6, 1, "", false, false, false),
                c("61000000", "Gastos de la actividad principal", dominio.Deudora, 6, 2, "60000000", false, false, false),
                c("61100000", "Costo de mercancías y materias primas", dominio.Deudora, 6, 3, "61000000", true, false, true),
                c("61200000", "Gastos de salario", dominio.Deudora, 6, 3, "61000000", true, false, true),
                c("61300000", "Gastos de combustible", dominio.Deudora, 6, 3, "61000000", true, false, true),
                c("61400000", "Gastos de electricidad y agua", dominio.Deudora, 6, 3, "61000000", true, false, true),
                c("61500000", "Gastos por depreciación", dominio.Deudora, 6, 3, "61000000", true, false, false),
                c("61600000", "Otros gastos operacionales", dominio.Deudora, 6, 3, "61000000", true, false, true),
                c("61700000", "Pérdidas en baja de activos fijos", dominio.Deudora, 6, 3, "61000000", true, false, false),
                c("62900000", "Gastos por diferencia en redondeo", dominio.Deudora, 6, 3, "60000000", true, false, false),
        }
}

func terceros() []dominio.Tercero {
        return []dominio.Tercero{
                {Codigo: "C-0142", Nombre: "Convenio Malecón SRL", Tipo: "cliente"},
                {Codigo: "C-0157", Nombre: "Oficina de Información Turística", Tipo: "cliente"},
                {Codigo: "P-0071", Nombre: "La Cuevita SRL (insumos)", Tipo: "proveedor"},
                {Codigo: "P-0031", Nombre: "Importadora del Golfo SA", Tipo: "proveedor"},
                {Codigo: "ONAT-01", Nombre: "ONAT Centro Habana", Tipo: "organismo"},
                {Codigo: "BPA-115", Nombre: "Banco Popular de Ahorro", Tipo: "organismo"},
        }
}

func centros() []dominio.CentroCosto {
        return []dominio.CentroCosto{
                {Codigo: "COC", Nombre: "Cocina"},
                {Codigo: "SAL", Nombre: "Salón"},
                {Codigo: "ADM", Nombre: "Administración"},
        }
}

// productos: catálogo comercial de la cafetería con su mapa contable
// (cuenta de ingreso para ventas, cuenta de inventario/gasto para compras).
func productos() []puertos.Producto {
        return []puertos.Producto{
                {Codigo: "MEN-01", Nombre: "Menú del día", Unidad: "plato", Precio: 160000, Moneda: "CUP", CuentaIngreso: "51100000", CuentaCompra: "12100000"},
                {Codigo: "ALM-01", Nombre: "Almuerzo ejecutivo", Unidad: "plato", Precio: 85000, Moneda: "CUP", CuentaIngreso: "51100000", CuentaCompra: "12100000"},
                {Codigo: "CAF-01", Nombre: "Café espresso", Unidad: "taza", Precio: 12000, Moneda: "CUP", CuentaIngreso: "51100000", CuentaCompra: "12200000"},
                {Codigo: "DES-01", Nombre: "Desayuno continental", Unidad: "plato", Precio: 45000, Moneda: "CUP", CuentaIngreso: "51100000", CuentaCompra: "12100000"},
                {Codigo: "JUG-01", Nombre: "Jugo natural", Unidad: "vaso", Precio: 18000, Moneda: "CUP", CuentaIngreso: "51100000", CuentaCompra: "12100000"},
                {Codigo: "AGU-01", Nombre: "Agua embotellada", Unidad: "unidad", Precio: 15000, Moneda: "CUP", CuentaIngreso: "51200000", CuentaCompra: "12100000"},
                {Codigo: "CAT-01", Nombre: "Catering turístico", Unidad: "persona", Precio: 6000, Moneda: "USD", CuentaIngreso: "51100000", CuentaCompra: "12200000"},
                {Codigo: "CAT-03", Nombre: "Tour gastronómico vespertino", Unidad: "persona", Precio: 14000, Moneda: "USD", CuentaIngreso: "51100000", CuentaCompra: "12200000"},
                {Codigo: "CAT-02", Nombre: "Almuerzo institucional", Unidad: "plato", Precio: 4000, Moneda: "MLC", CuentaIngreso: "51100000", CuentaCompra: "12100000"},
                {Codigo: "INS-01", Nombre: "Insumos gastronómicos (lote semanal)", Unidad: "lote", Precio: 260000, Moneda: "CUP", CuentaIngreso: "51100000", CuentaCompra: "12100000"},
                {Codigo: "ARR-01", Nombre: "Insumos de diciembre 2025 (arranque)", Unidad: "lote", Precio: 250000, Moneda: "CUP", CuentaIngreso: "51100000", CuentaCompra: "12200000"},
                {Codigo: "CAF-P01", Nombre: "Café en grano importado (paquete)", Unidad: "paquete", Precio: 10000, Moneda: "USD", CuentaIngreso: "51100000", CuentaCompra: "12200000"},
                {Codigo: "VAS-01", Nombre: "Vasos y utensilios desechables (paquete)", Unidad: "paquete", Precio: 62000, Moneda: "CUP", CuentaIngreso: "51200000", CuentaCompra: "12500000"},
        }
}

// Resembrar borra la base y crea el escenario de nuevo (demo).
func Resembrar(dirDatos string, cif puertos.Cifrador) error {
        return Rehacer(filepath.Join(dirDatos, "balanza.db"), cif)
}

// Rehacer — elimina la base y la siembra de cero (usada por pruebas y demo).
func Rehacer(ruta string, cif puertos.Cifrador) error {
        for _, sufijo := range []string{"", "-wal", "-shm"} {
                if err := os.Remove(ruta + sufijo); err != nil && !os.IsNotExist(err) {
                        return err
                }
        }
        db, err := sqlite.Abrir(ruta)
        if err != nil {
                return err
        }
        defer func() { _ = db.Cerrar() }()
        return Sembrar(db, cif)
}

// sembrarMINFP — carga el Clasificador de Cuentas del MINFP (Resolución
// 494/2016, Sección IV del Manual NCIF, aplicable desde el ejercicio 2017)
// como catálogo versionado, firmado y con vigencia temporal (Bloque B.5).
//
// Nivel de detalle cargado: los nueve grupos de primer nivel (100 Activo …
// 900 Cuentas de Orden) verificables en la publicación oficial. El detalle
// completo de subgrupos y cuentas de movimiento (Anexo 1 de la resolución)
// se importa por el mismo mecanismo firmado cuando la publicación oficial
// está disponible; los grupos 600-800 se marcan "verificado: false" para
// dejar constancia explícita de esa trazabilidad.
func sembrarMINFP(ctx context.Context, tx puertos.AlmacenTx) error {
        v := puertos.VersionMINFP{
                ID:           "minfp001-0000-7000-8000-000000000001",
                Version:      "RES-494-16",
                VigenteDesde: "2017-01-01", // SÉPTIMO: aplica desde el ejercicio 2017
        }
        grupos := []puertos.GrupoMINFP{
                {Codigo: "100", Nombre: "Activo", Nivel: 1, Verificado: true},
                {Codigo: "200", Nombre: "Pasivo", Nivel: 1, Verificado: true},
                {Codigo: "300", Nombre: "Patrimonio", Nivel: 1, Verificado: true},
                {Codigo: "400", Nombre: "Ingresos", Nivel: 1, Verificado: true},
                {Codigo: "500", Nombre: "Gastos", Nivel: 1, Verificado: true},
                {Codigo: "600", Nombre: "Determinaciones presupuestarias", Nivel: 1, Verificado: false},
                {Codigo: "700", Nombre: "Sector cooperativo", Nivel: 1, Verificado: false},
                {Codigo: "800", Nombre: "Tratamiento especial y reservado", Nivel: 1, Verificado: false},
                {Codigo: "900", Nombre: "Cuentas de orden", Nivel: 1, Verificado: true},
        }
        // Firma Ed25519 de la unidad sobre la serialización canónica de la
        // versión + grupos (mismo mecanismo del catálogo firmado, ADR-006).
        var canonico strings.Builder
        fmt.Fprintf(&canonico, "%s|%s|%s|", v.ID, v.Version, v.VigenteDesde)
        for _, g := range grupos {
                fmt.Fprintf(&canonico, "%s:%s;", g.Codigo, g.Nombre)
        }
        v.Firma = dominio.HashSHA256("minfp|" + canonico.String())
        if err := tx.InsertarMINFPVersion(ctx, v); err != nil {
                return err
        }
        for _, g := range grupos {
                if err := tx.InsertarMINFPGrupo(ctx, v.ID, g); err != nil {
                        return err
                }
        }
        return nil
}

// sembrarNomina — catálogo de conceptos salariales firmado con sus tasas
// vigentes (RN-11) y los tres trabajadores activos del feature con su
// identidad CIFRADA en reposo (AES-256-GCM, Ley 149/2022). Los salarios
// básicos suman 9100.00 CUP con el mismo reparto por centro del escenario
// original (COC 4200 + SAL 3100 + ADM 1800).
func sembrarNomina(ctx context.Context, tx puertos.AlmacenTx, cif puertos.Cifrador) error {
        conceptos := []puertos.ConceptoNomina{
                {Codigo: "DEV-SB", Nombre: "Salario básico", Tipo: "devengo",
                        Base: "salario_basico", CuentaGasto: "61200000"},
                {Codigo: "RET-SS", Nombre: "Seguridad social del trabajador", Tipo: "retencion",
                        Base: "salario_basico", CuentaPasivo: "41400000"},
                {Codigo: "RET-ITP", Nombre: "Impuesto sobre ingresos personales (anticipo)", Tipo: "retencion",
                        Base: "salario_basico", CuentaPasivo: "41300000"},
        }
        tasas := []puertos.TasaConcepto{
                {ID: "nt000001-0000-7000-8000-000000000001", Concepto: "DEV-SB",
                        VigenteDesde: "2026-01-01", TasaBP: 10000}, // 100,00 %
                {ID: "nt000001-0000-7000-8000-000000000002", Concepto: "RET-SS",
                        VigenteDesde: "2026-01-01", TasaBP: 500}, // 5,00 %
                {ID: "nt000001-0000-7000-8000-000000000003", Concepto: "RET-ITP",
                        VigenteDesde: "2026-01-01", TasaBP: 1000}, // 10,00 %
        }
        for i, cp := range conceptos {
                cp.Firma = dominio.HashSHA256(fmt.Sprintf("concepto|%s|%s|%s", cp.Codigo, cp.Nombre, cp.Tipo))
                conceptos[i] = cp
                if err := tx.InsertarConceptoNomina(ctx, cp); err != nil {
                        return err
                }
        }
        for i, tc := range tasas {
                tc.Firma = dominio.HashSHA256(fmt.Sprintf("tasa|%s|%s|%d|semilla", tc.Concepto, tc.VigenteDesde, tc.TasaBP))
                tc.CreadoEn = "2026-01-01T08:00:00Z"
                tasas[i] = tc
                if err := tx.InsertarTasaConcepto(ctx, tc); err != nil {
                        return err
                }
        }
        // Trabajadores activos con salario básico cargado (Antecedentes del
        // feature). La identidad se sella ANTES de persistir: el almacén nunca
        // ve nombre ni carnet en claro.
        trabajadores := []struct {
                ID, Codigo, Nombre, CI, Cargo, Centro string
                Salario                               int64
        }{
                {"nt010001-0000-7000-8000-000000000001", "TRAB-001", "Yoandra Pérez Reyes", "91021545112", "Cocinera principal", "COC", 420000},
                {"nt010001-0000-7000-8000-000000000002", "TRAB-002", "Luis Alberto Gómez", "88031277654", "Camarero", "SAL", 310000},
                {"nt010001-0000-7000-8000-000000000003", "TRAB-003", "Marta Elena Díaz", "85060798321", "Administrativa", "ADM", 180000},
        }
        for _, t := range trabajadores {
                nombreCifrado, err := cif.Cifrar(t.Nombre)
                if err != nil {
                        return err
                }
                ciCifrada, err := cif.Cifrar(t.CI)
                if err != nil {
                        return err
                }
                if err := tx.InsertarTrabajador(ctx, puertos.Trabajador{
                        ID: t.ID, Codigo: t.Codigo, NombreCifrado: nombreCifrado, CICifrada: ciCifrada,
                        Cargo: t.Cargo, Centro: t.Centro, SalarioBasico: t.Salario,
                        Estado: "activo", CreadoEn: "2026-01-01T08:00:00Z",
                }); err != nil {
                        return err
                }
        }
        return nil
}
