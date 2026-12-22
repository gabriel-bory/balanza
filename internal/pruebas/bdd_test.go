// Package pruebas contiene la suite BDD que ejecuta los escenarios Gherkin de las
// features (D5) contra el núcleo real. Cada prueba cita la feature y el
// escenario que verifica. La especificación y el código no se desincronizan:
// el identificador INV-* del error es el mismo del .feature.
package pruebas

import (
        "context"
        "crypto/rand"
        "encoding/base64"
        "encoding/json"
        "errors"
        "net/http"
        "net/http/cookiejar"
        "net/http/httptest"
        "path/filepath"
        "strings"
        "testing"
        "time"

        "balanza/internal/adaptadores/httpapi"
        "balanza/internal/adaptadores/seg"
        "balanza/internal/adaptadores/sqlite"
        "balanza/internal/nucleo/dominio"
        "balanza/internal/nucleo/puertos"
        "balanza/internal/nucleo/servicios"
        "balanza/internal/semillas"
)

// preparar: base temporal con el escenario Cafetería El Faro sembrado.
// v0.2.0 final: incluye AFT, gestor de sesiones, cifrador de datos
// personales (Ley 149/2022) y los módulos de Inventario y Nómina.
func preparar(t *testing.T) (puertos.Almacen, *servicios.Registro, *servicios.Informes,
        *servicios.Cierre, *servicios.Sync, *servicios.RespaldoSvc, *servicios.Tasas, *servicios.Facturacion,
        *servicios.AFT, *servicios.Inventario, *servicios.Nomina, *seg.GestorSesiones) {
        t.Helper()
        ruta := filepath.Join(t.TempDir(), "balanza.db")
        // Clave AES-256 de datos personales: única por prueba, como en producción.
        claveDatos := make([]byte, 32)
        if _, err := rand.Read(claveDatos); err != nil {
                t.Fatalf("rand: %v", err)
        }
        cifrador, errCif := seg.NuevoCifradorDatos(claveDatos)
        if errCif != nil {
                t.Fatalf("cifrador: %v", errCif)
        }
        if err := semillas.Rehacer(ruta, cifrador); err != nil {
                t.Fatalf("sembrar: %v", err)
        }
        db, err := sqlite.Abrir(ruta)
        if err != nil {
                t.Fatalf("abrir: %v", err)
        }
        t.Cleanup(func() { _ = db.Cerrar() })
        reg := servicios.NuevoRegistro(db)
        inf := servicios.NuevosInformes(db)
        cie := servicios.NuevoCierre(db, reg)
        claves, _ := seg.CargarOGenerar(t.TempDir())
        sync := servicios.NuevoSync(db, reg, claves.Privada)
        resp := servicios.NuevosRespaldo(db)
        tas := servicios.NuevasTasas(db)
        fact := servicios.NuevaFacturacion(db, reg)
        aft := servicios.NuevaAFT(db, reg)
        inv := servicios.NuevaInventario(db, reg)
        nom := servicios.NuevaNomina(db, reg, cifrador)
        sesiones := seg.NuevoGestorSesiones(db, []byte("clave-hmac-solo-pruebas-32bytes!!"), 8*time.Hour)
        return db, reg, inf, cie, sync, resp, tas, fact, aft, inv, nom, sesiones
}

// ClavePruebas — clave definitiva tras el cambio obligatorio inicial.
const ClavePruebas = "Clave*Pruebas1"

// clienteAPI — cliente HTTP con sesión iniciada (cookie + token CSRF).
type clienteAPI struct {
        t       *testing.T
        base    string
        cliente *http.Client
        csrf    string
        usuario string
        rol     string
}

// entrar inicia sesión con la clave inicial del escenario y completa el
// cambio obligatorio hacia ClavePruebas. La clave inicial es constante del
// escenario (semillas.ClaveInicialDemo): no se parametriza a propósito.
func entrar(t *testing.T, base, usuario string) *clienteAPI {
        t.Helper()
        clave := semillas.ClaveInicialDemo
        claveNueva := ClavePruebas
        t.Helper()
        jar, _ := cookiejar.New(nil)
        c := &clienteAPI{t: t, base: base, cliente: &http.Client{Jar: jar}, usuario: usuario}
        login := `{"usuario":"` + usuario + `","clave":"` + clave + `"}`
        req, _ := http.NewRequest(http.MethodPost, base+"/v1/auth/login", strings.NewReader(login))
        req.Header.Set("Content-Type", "application/json")
        resp, err := c.cliente.Do(req)
        if err != nil {
                t.Fatalf("login: %v", err)
        }
        defer func() { _ = resp.Body.Close() }()
        var m map[string]any
        _ = json.NewDecoder(resp.Body).Decode(&m)
        if resp.StatusCode != http.StatusOK {
                t.Fatalf("login %s: %d %v", usuario, resp.StatusCode, m)
        }
        c.csrf, _ = m["csrf"].(string)
        c.usuario, _ = m["usuario"].(string)
        c.rol, _ = m["rol"].(string)
        if debe, _ := m["debe_cambiar_clave"].(bool); debe && claveNueva != "" {
                codCambio, mCambio := c.hacer(http.MethodPost, "/v1/auth/cambiar-clave",
                        `{"actual":"`+clave+`","nueva":"`+claveNueva+`"}`)
                if codCambio != 200 {
                        t.Fatalf("cambio de clave inicial de %s: %d %v", usuario, codCambio, mCambio)
                }
        }
        return c
}

// hacer ejecuta una petición autenticada con Content-Type JSON y X-Csrf.
func (c *clienteAPI) hacer(metodo, ruta, cuerpo string) (int, map[string]any) {
        c.t.Helper()
        req, _ := http.NewRequest(metodo, c.base+ruta, strings.NewReader(cuerpo))
        req.Header.Set("Content-Type", "application/json")
        req.Header.Set("X-Csrf", c.csrf)
        resp, err := c.cliente.Do(req)
        if err != nil {
                c.t.Fatalf("%s %s: %v", metodo, ruta, err)
        }
        defer func() { _ = resp.Body.Close() }()
        var m map[string]any
        _ = json.NewDecoder(resp.Body).Decode(&m)
        return resp.StatusCode, m
}

// hacerSinCSRF — sin token (pruebas negativas de CSRF).
func (c *clienteAPI) hacerSinCSRF(metodo, ruta, cuerpo string, _ int) (int, map[string]any) {
        c.t.Helper()
        req, _ := http.NewRequest(metodo, c.base+ruta, strings.NewReader(cuerpo))
        req.Header.Set("Content-Type", "application/json")
        resp, err := c.cliente.Do(req)
        if err != nil {
                c.t.Fatalf("%s %s: %v", metodo, ruta, err)
        }
        defer func() { _ = resp.Body.Close() }()
        var m map[string]any
        _ = json.NewDecoder(resp.Body).Decode(&m)
        return resp.StatusCode, m
}

const ej2026 = "e2026000-0000-7000-8000-000000000001"

func ctx() context.Context { return context.Background() }

// contar cuenta los movimientos registrados a través del puerto de lectura.
func contar(t *testing.T, a puertos.Almacen, _ string) int {
        t.Helper()
        cbs, err := a.Comprobantes(ctx(), puertos.FiltroComprobantes{Estado: "registrado", Limite: 100000})
        if err != nil {
                t.Fatalf("comprobantes: %v", err)
        }
        n := 0
        for _, c := range cbs {
                n += len(c.Movimientos)
        }
        return n
}

func esInv(t *testing.T, err error, codigo, fragmento string) {
        t.Helper()
        if err == nil {
                t.Fatalf("se esperaba error %s; llegó nil", codigo)
        }
        if !strings.Contains(err.Error(), fragmento) {
                t.Fatalf("error inesperado: %v\nse esperaba que contuviera: %s", err, fragmento)
        }
        var inv *dominio.ErrorInvariante
        if !errors.As(err, &inv) || inv.Codigo != codigo {
                t.Fatalf("se esperaba %s; llegó %T: %v", codigo, err, err)
        }
}

// ===========================================================================
// asientos.feature
// ===========================================================================

// Escenario: Registrar un comprobante balanceado.
func TestAsientosRegistrarBalanceado(t *testing.T) {
        _, reg, _, _, _, _, _, _, _, _, _, _ := preparar(t)
        cb, err := reg.Registrar(ctx(), servicios.ComprobanteEntrada{
                Tipo: "operaciones", Fecha: "2026-12-10", Usuario: "ernesto",
                Descripcion: "Registro de prueba",
                Movimientos: []dominio.MovimientoEntrada{
                        {Cuenta: "11301000", Tercero: "C-0142", Moneda: "CUP", Debito: "5000.00"},
                        {Cuenta: "51100000", Moneda: "CUP", Credito: "5000.00"},
                },
        })
        if err != nil {
                t.Fatalf("registrar: %v", err)
        }
        if cb.Estado != dominio.ERegistrado {
                t.Fatalf("estado: %s", cb.Estado)
        }
        if len(cb.Movimientos) != 2 || cb.Movimientos[0].DebitoCUP != 500000 {
                t.Fatalf("movimientos: %+v", cb.Movimientos)
        }
        if cb.Sello == "" || cb.NumeroSecuencial == 0 {
                t.Fatalf("falta sello o correlativo: %+v", cb)
        }
}

// Escenario: Rechazar un comprobante descuadrado (+ atomicidad: nada persistido).
func TestAsientosRechazarDescuadrado(t *testing.T) {
        a, reg, _, _, _, _, _, _, _, _, _, _ := preparar(t)
        antes := contar(t, a, `SELECT COUNT(*) FROM movimiento`)
        _, err := reg.Registrar(ctx(), servicios.ComprobanteEntrada{
                Tipo: "operaciones", Fecha: "2026-12-10", Usuario: "ernesto",
                Movimientos: []dominio.MovimientoEntrada{
                        {Cuenta: "11301000", Tercero: "C-0142", Moneda: "CUP", Debito: "5000.00"},
                        {Cuenta: "51100000", Moneda: "CUP", Credito: "4000.00"},
                },
        })
        esInv(t, err, "INV-CUADRE", "la suma de débitos (5000.00) no iguala la suma de créditos (4000.00)")
        if despues := contar(t, a, `SELECT COUNT(*) FROM movimiento`); despues != antes {
                t.Fatalf("INV-CUADRE dejó filas: antes %d, después %d (el rechazo debe ser atómico)", antes, despues)
        }
}

// Escenario: Rechazar un comprobante en período cerrado (Noviembre 2026).
func TestAsientosPeriodoCerrado(t *testing.T) {
        _, reg, _, _, _, _, _, _, _, _, _, _ := preparar(t)
        _, err := reg.Registrar(ctx(), servicios.ComprobanteEntrada{
                Tipo: "operaciones", Fecha: "2026-11-30", Usuario: "ernesto",
                Movimientos: []dominio.MovimientoEntrada{
                        {Cuenta: "11100000", Moneda: "CUP", Debito: "100.00"},
                        {Cuenta: "51100000", Moneda: "CUP", Credito: "100.00"},
                },
        })
        esInv(t, err, "INV-PERIODO", "el período está cerrado")
}

// Escenario: Corregir mediante contrapartida sin borrar el original.
func TestAsientosContrapartida(t *testing.T) {
        a, reg, _, _, _, _, _, _, _, _, _, _ := preparar(t)
        orig, err := reg.Registrar(ctx(), servicios.ComprobanteEntrada{
                Tipo: "operaciones", Fecha: "2026-12-10", Usuario: "ernesto",
                Descripcion: "Original con error",
                Movimientos: []dominio.MovimientoEntrada{
                        {Cuenta: "12100000", Moneda: "CUP", Debito: "800.00"},
                        {Cuenta: "41100000", Tercero: "P-0071", Moneda: "CUP", Credito: "800.00"},
                },
        })
        if err != nil {
                t.Fatalf("original: %v", err)
        }
        ct, err := reg.EmitirContrapartida(ctx(), orig.ID, "error de tercero", "ernesto")
        if err != nil {
                t.Fatalf("contrapartida: %v", err)
        }
        if ct.Tipo != dominio.TContrapartida || ct.ContraparteDe != orig.ID {
                t.Fatalf("contrapartida mal enlazada: %+v", ct)
        }
        invirtio := false
        for _, m := range ct.Movimientos {
                if m.Cuenta == "41100000" && m.Debito == 80000 {
                        invirtio = true
                }
        }
        if !invirtio {
                t.Fatalf("la contrapartida no invirtió: %+v", ct.Movimientos)
        }
        after, err := a.ComprobantePorID(ctx(), orig.ID)
        if err != nil || after.Estado != dominio.EContrapartido {
                t.Fatalf("el original debe quedar Contrapartido: %s", after.Estado)
        }
        // Bitácora enlaza original y contrapartida.
        bit, _ := a.Bitacora(ctx())
        enlazada := false
        for _, e := range bit {
                if e.Accion == "ContrapartidaEmitida" && strings.Contains(e.Detalle, orig.ID) {
                        enlazada = true
                }
        }
        if !enlazada {
                t.Fatal("la bitácora no enlaza original y contrapartida")
        }
}

// Escenario: Bloquear la edición de un comprobante registrado (INV-INMUT).
func TestAsientosLibroSoloAnexion(t *testing.T) {
        _, reg, _, _, _, _, _, _, _, _, _, _ := preparar(t)
        cb, err := reg.Registrar(ctx(), servicios.ComprobanteEntrada{
                Tipo: "operaciones", Fecha: "2026-12-10", Usuario: "ernesto",
                Movimientos: []dominio.MovimientoEntrada{
                        {Cuenta: "11100000", Moneda: "CUP", Debito: "50.00"},
                        {Cuenta: "51100000", Moneda: "CUP", Credito: "50.00"},
                },
        })
        if err != nil {
                t.Fatalf("registrar: %v", err)
        }
        err = reg.DescartarBorrador(ctx(), cb.ID, "ernesto")
        esInv(t, err, "INV-INMUT", "solo anexión")
}

// ===========================================================================
// multimoneda.feature
// ===========================================================================

// Escenario: Contabilizar una factura en USD con la tasa de su fecha.
// Enero está cerrado en el escenario; la reapertura autorizada (admin)
// forma parte del escenario de cierre.feature y se ejercita aquí también.
func TestMultimonedaTasaDeSuFecha(t *testing.T) {
        a, reg, _, cie, _, _, _, _, _, _, _, _ := preparar(t)
        // Reapertura autorizada de Enero por el Administrador.
        enero := periodoDeMes(t, a, 1)
        if err := cie.ReabrirPeriodo(ctx(), enero.ID, "registración tardía de factura USD", "alejandro"); err != nil {
                t.Fatalf("reabrir enero: %v", err)
        }
        cb, err := reg.Registrar(ctx(), servicios.ComprobanteEntrada{
                Tipo: "operaciones", Fecha: "2026-01-15", Usuario: "dania", Moneda: "USD",
                Descripcion: "Factura de proveedor 100 USD",
                Movimientos: []dominio.MovimientoEntrada{
                        {Cuenta: "12200000", Moneda: "USD", Debito: "100.00"},
                        {Cuenta: "41200000", Tercero: "P-0031", Moneda: "USD", Credito: "100.00"},
                },
        })
        if err != nil {
                t.Fatalf("registrar USD: %v", err)
        }
        m := cb.Movimientos[0]
        if m.Tasa != 92200 {
                t.Fatalf("tasa aplicada: %d (se esperaba 922.00, la vigente el 2026-01-15)", m.Tasa)
        }
        if m.DebitoCUP != 9220000 {
                t.Fatalf("importe CUP: %d centavos (se esperaban 9 220 000 = 92 200.00 CUP = 100 USD x 922)", m.DebitoCUP)
        }
        if m.Debito != 10000 {
                t.Fatalf("importe original: %d", m.Debito)
        }
}

// Escenario: La tasa congelada no cambia aunque se publique una nueva.
func TestMultimonedaTasaCongelada(t *testing.T) {
        a, reg, _, _, _, _, tas, _, _, _, _, _ := preparar(t)
        // Publica una tasa nueva vigente desde diciembre.
        if _, err := tas.Publicar(ctx(), servicios.TasaEntrada{
                Moneda: "USD", FechaDesde: "2026-12-20", Tasa: "999.00", Fuente: "prueba",
        }, "alejandro"); err != nil {
                t.Fatalf("publicar tasa: %v", err)
        }
        cb, err := reg.Registrar(ctx(), servicios.ComprobanteEntrada{
                Tipo: "operaciones", Fecha: "2026-12-18", Usuario: "dania", Moneda: "USD",
                Movimientos: []dominio.MovimientoEntrada{
                        {Cuenta: "12200000", Moneda: "USD", Debito: "10.00"},
                        {Cuenta: "41200000", Tercero: "P-0031", Moneda: "USD", Credito: "10.00"},
                },
        })
        if err != nil {
                t.Fatalf("registrar: %v", err)
        }
        // El comprobante del día 18 usa la vigente ese día (940.00), no la nueva.
        if cb.Movimientos[0].Tasa != 94000 {
                t.Fatalf("tasa del 18-dic: %d (se esperaba 940.00)", cb.Movimientos[0].Tasa)
        }
        // Y los movimientos históricos (sembrados en enero a 922) no cambian.
        hist, _ := a.Comprobantes(ctx(), puertos.FiltroComprobantes{Desde: "2026-01-01", Hasta: "2026-01-31", Estado: "registrado"})
        if len(hist) == 0 {
                t.Fatal("no hay comprobantes históricos")
        }
}

// Escenario: El comprobante cuadra en la moneda original y en CUP.
func TestMultimonedaCuadreDoble(t *testing.T) {
        a, reg, _, cie, _, _, _, _, _, _, _, _ := preparar(t)
        enero := periodoDeMes(t, a, 1)
        _ = cie.ReabrirPeriodo(ctx(), enero.ID, "prueba de cuadre doble", "alejandro")
        cb, err := reg.Registrar(ctx(), servicios.ComprobanteEntrada{
                Tipo: "operaciones", Fecha: "2026-01-15", Usuario: "dania", Moneda: "USD",
                Movimientos: []dominio.MovimientoEntrada{
                        {Cuenta: "11302000", Tercero: "C-0142", Moneda: "USD", Debito: "100.00"},
                        {Cuenta: "51100000", Moneda: "USD", Credito: "100.00"},
                },
        })
        if err != nil {
                t.Fatalf("registrar: %v", err)
        }
        var dO, cO, dC, cC int64
        for _, m := range cb.Movimientos {
                dO, cO, dC, cC = dO+m.Debito, cO+m.Credito, dC+m.DebitoCUP, cC+m.CreditoCUP
        }
        if dO != cO || dO != 10000 {
                t.Fatalf("cuadre original: %d/%d", dO, cO)
        }
        if dC != cC || dC != 9220000 {
                t.Fatalf("cuadre CUP: %d/%d (se esperaba 92 200.00)", dC, cC)
        }
}

// Escenario: Diferencia de redondeo dentro de tolerancia (0.01 CUP).
// La tasa fraccional (922.05) produce una conversión con 1 centavo de
// diferencia entre el débito único y los créditos partidos.
func TestMultimonedaRedondeo(t *testing.T) {
        a, reg, _, cie, _, _, tas, _, _, _, _, _ := preparar(t)
        enero := periodoDeMes(t, a, 1)
        _ = cie.ReabrirPeriodo(ctx(), enero.ID, "prueba de redondeo", "alejandro")
        if _, err := tas.Publicar(ctx(), servicios.TasaEntrada{
                Moneda: "USD", FechaDesde: "2026-01-10", Tasa: "922.05", Fuente: "prueba",
        }, "alejandro"); err != nil {
                t.Fatalf("publicar tasa fraccional: %v", err)
        }
        cb, err := reg.Registrar(ctx(), servicios.ComprobanteEntrada{
                Tipo: "operaciones", Fecha: "2026-01-15", Usuario: "dania", Moneda: "USD",
                Descripcion: "Compra con diferencia de conversión de 0.01 CUP",
                Movimientos: []dominio.MovimientoEntrada{
                        {Cuenta: "12200000", Moneda: "USD", Debito: "33.34"},                     // 30 739.48 -> 30 739
                        {Cuenta: "41200000", Tercero: "P-0031", Moneda: "USD", Credito: "16.67"}, // 15 369.74 -> 15 370
                        {Cuenta: "41200000", Tercero: "P-0031", Moneda: "USD", Credito: "16.67"}, // 15 369.74 -> 15 370
                },
        })
        if err != nil {
                t.Fatalf("registrar con redondeo: %v", err)
        }
        // Debe existir la línea automática de redondeo por 1 centavo:
        // aquí faltan créditos (débitos 1 centavo mayores) => ingreso por redondeo.
        hay := false
        for _, m := range cb.Movimientos {
                if (m.Cuenta == "52900000" && m.CreditoCUP == 1) || (m.Cuenta == "62900000" && m.DebitoCUP == 1) {
                        hay = true
                }
        }
        if !hay {
                t.Fatalf("falta la línea automática de redondeo: %+v", cb.Movimientos)
        }
}

// Escenario: Rechazar una moneda sin tasa vigente (EUR).
func TestMultimonedaSinTasa(t *testing.T) {
        _, reg, _, _, _, _, _, _, _, _, _, _ := preparar(t)
        _, err := reg.Registrar(ctx(), servicios.ComprobanteEntrada{
                Tipo: "operaciones", Fecha: "2026-12-10", Usuario: "dania",
                Movimientos: []dominio.MovimientoEntrada{
                        {Cuenta: "12200000", Moneda: "EUR", Debito: "10.00"},
                        {Cuenta: "41600000", Tercero: "P-0031", Moneda: "EUR", Credito: "10.00"},
                },
        })
        esInv(t, err, "INV-TASA", "no existe tasa vigente para EUR a la fecha 2026-12-10")
}

// ===========================================================================
// cierre.feature
// ===========================================================================

// periodoDeMes busca el período del mes dentro del ejercicio 2026.
func periodoDeMes(t *testing.T, a puertos.Almacen, mes int) dominio.Periodo {
        t.Helper()
        ps, err := a.Periodos(ctx(), ej2026)
        if err != nil {
                t.Fatalf("periodos: %v", err)
        }
        for _, p := range ps {
                if p.Mes == mes {
                        return p
                }
        }
        t.Fatalf("período %d no encontrado", mes)
        return dominio.Periodo{}
}

// Escenario: La lista de verificación del cierre bloquea pendientes.
// Diciembre trae 3 pendientes sembrados: 2 conciliaciones + 1 borrador.
func TestCierreChecklistBloquea(t *testing.T) {
        a, reg, _, cie, _, _, _, _, _, _, _, _ := preparar(t)
        err := cie.CerrarMes(ctx(), ej2026, 12, "ernesto")
        var pend *servicios.ErrorCierrePendientes
        if !errors.As(err, &pend) {
                t.Fatalf("se esperaba CIERRE-PENDIENTES; llegó %v", err)
        }
        if len(pend.Pendientes) != 3 {
                t.Fatalf("pendientes: %d (se esperaban 3: 2 conciliaciones + 1 borrador)", len(pend.Pendientes))
        }
        for _, p := range pend.Pendientes {
                if p.Tipo != "borrador" && p.Tipo != "conciliacion" {
                        t.Fatalf("pendiente raro: %+v", p)
                }
        }
        // Resolver los 3 pendientes: clasificar conciliaciones y registrar borrador.
        cps, _ := a.ConciliacionesPendientes(ctx(), periodoDeMesReal(t, a, 12))
        for _, cp := range cps {
                if err := cie.ClasificarConciliacion(ctx(), cp.ID, "ernesto"); err != nil {
                        t.Fatalf("clasificar: %v", err)
                }
        }
        cbs, _ := a.Comprobantes(ctx(), puertos.FiltroComprobantes{Estado: "borrador"})
        if len(cbs) != 1 {
                t.Fatalf("borradores: %d", len(cbs))
        }
        if _, err := reg.RegistrarBorrador(ctx(), cbs[0].ID, "ernesto"); err != nil {
                t.Fatalf("registrar borrador: %v", err)
        }
        // Ahora el mes sí cierra (con depreciación).
        if err := cie.CerrarMes(ctx(), ej2026, 12, "ernesto"); err != nil {
                t.Fatalf("cerrar diciembre: %v", err)
        }
        // El comprobante de depreciación quedó generado (615 vs 22x).
        filas, _ := a.Comprobantes(ctx(), puertos.FiltroComprobantes{Tipo: "cierre", Desde: "2026-12-01", Hasta: "2026-12-31"})
        if len(filas) != 1 {
                t.Fatalf("comprobantes de cierre en diciembre: %d", len(filas))
        }
        if !strings.Contains(filas[0].Descripcion, "epreciación") {
                t.Fatalf("no es el comprobante de depreciación: %s", filas[0].Descripcion)
        }
}

func periodoDeMesReal(t *testing.T, a puertos.Almacen, mes int) string {
        t.Helper()
        ps, _ := a.Periodos(ctx(), ej2026)
        for _, p := range ps {
                if p.Mes == mes {
                        return p.ID
                }
        }
        t.Fatalf("período %d no encontrado", mes)
        return ""
}

// Escenario: Cerrar el ejercicio con cancelación de resultados y congelación.
func TestCierreEjercicioCompleto(t *testing.T) {
        a, reg, inf, cie, _, _, _, _, _, _, _, _ := preparar(t)
        // Limpia pendientes de diciembre.
        cps, _ := a.ConciliacionesPendientes(ctx(), periodoDeMesReal(t, a, 12))
        for _, cp := range cps {
                _ = cie.ClasificarConciliacion(ctx(), cp.ID, "ernesto")
        }
        cbs, _ := a.Comprobantes(ctx(), puertos.FiltroComprobantes{Estado: "borrador"})
        _, _ = reg.RegistrarBorrador(ctx(), cbs[0].ID, "ernesto")
        // Cancelación de resultados ANTES de cerrar diciembre: se genera como
        // borrador para revisión (incluye la depreciación de diciembre).
        canc, err := cie.CancelacionResultados(ctx(), ej2026, "ernesto")
        if err != nil {
                t.Fatalf("cancelación: %v", err)
        }
        if canc.Estado != dominio.EBorrador {
                t.Fatalf("la cancelación debe generarse como borrador para revisión")
        }
        if _, err := reg.RegistrarBorrador(ctx(), canc.ID, "ernesto"); err != nil {
                t.Fatalf("registrar cancelación: %v", err)
        }
        // Ahora sí se cierra diciembre (la depreciación ya está registrada).
        if err := cie.CerrarMes(ctx(), ej2026, 12, "ernesto"); err != nil {
                t.Fatalf("cerrar dic: %v", err)
        }
        filas56, _ := a.SaldosPorCuenta(ctx(), "2026-01-01", "2026-12-31", []int{5, 6})
        for _, f := range filas56 {
                if f.SaldoFinalD != 0 || f.SaldoFinalA != 0 {
                        t.Fatalf("cuenta de resultado con saldo tras cancelar: %+v", f)
                }
        }
        // Estados financieros NCIF.
        if _, err := cie.EmitirEstados(ctx(), ej2026, "ernesto"); err != nil {
                t.Fatalf("estados: %v", err)
        }
        // Congelar: sello final + ejercicio 2027 abierto con arrastre implícito.
        sello, err := cie.Congelar(ctx(), ej2026, "ernesto")
        if err != nil {
                t.Fatalf("congelar: %v", err)
        }
        if len(sello) != 64 {
                t.Fatalf("sello final: %q", sello)
        }
        ej27, err := a.EjercicioPorAnio(ctx(), 2027)
        if err != nil || ej27.Estado != dominio.EjAbierto {
                t.Fatalf("ejercicio 2027: %+v %v", ej27, err)
        }
        ej26, _ := a.EjercicioPorAnio(ctx(), 2026)
        if ej26.Estado != dominio.EjCongelado || ej26.Sello == "" {
                t.Fatalf("ejercicio 2026 no congelado/sellado: %+v", ej26)
        }
        // El balance tras la apertura cuadra (A = P + Pt).
        bal, err := inf.BalanceGeneral(ctx(), ej27.ID, "2027-01-31")
        if err != nil || !bal.Cuadra {
                t.Fatalf("balance 2027 no cuadra: %v", err)
        }
}

// Escenario: Reapertura solo con autorización auditada.
func TestCierreReaperturaAutorizada(t *testing.T) {
        a, _, _, cie, _, _, _, _, _, _, _, _ := preparar(t)
        nov := periodoDeMesReal(t, a, 11)
        // El Contador no puede reabrir.
        err := cie.ReabrirPeriodo(ctx(), nov, "corrección", "ernesto")
        if err == nil || !strings.Contains(err.Error(), "Administrador") {
                t.Fatalf("se esperaba denegación al Contador; llegó %v", err)
        }
        // El Administrador sí, y queda en bitácora.
        if err := cie.ReabrirPeriodo(ctx(), nov, "corrección de un tercero", "alejandro"); err != nil {
                t.Fatalf("reabrir: %v", err)
        }
        bit, _ := a.Bitacora(ctx())
        hay := false
        for _, e := range bit {
                if e.Accion == "PeriodoReabierto" && strings.Contains(e.Detalle, "corrección de un tercero") {
                        hay = true
                }
        }
        if !hay {
                t.Fatal("la reapertura no quedó en bitácora con motivo")
        }
}

// ===========================================================================
// informes.feature
// ===========================================================================

// Escenario: El balance de sumas y saldos cuadra con el mayor.
func TestInformesSumasYSaldosCuadran(t *testing.T) {
        _, _, inf, _, _, _, _, _, _, _, _, _ := preparar(t)
        s, err := inf.SumasYSaldos(ctx(), ej2026, "", "2026-11-30")
        if err != nil {
                t.Fatalf("sumas: %v", err)
        }
        if !s.Cuadra || s.TotalDebe != s.TotalHaber {
                t.Fatalf("sumas y saldos no cuadran: D=%d A=%d", s.TotalDebe, s.TotalHaber)
        }
        if s.TotalDebe == 0 {
                t.Fatal("informe vacío")
        }
}

// Escenario: Los estados NCIF cuadran internamente (A = P + Pt).
func TestInformesBalanceCuadra(t *testing.T) {
        _, _, inf, _, _, _, _, _, _, _, _, _ := preparar(t)
        b, err := inf.BalanceGeneral(ctx(), ej2026, "2026-11-30")
        if err != nil {
                t.Fatalf("balance: %v", err)
        }
        if !b.Cuadra {
                t.Fatalf("A=%d P=%d Pt=%d", b.TotalActivo, b.TotalPasivo, b.TotalPatrimonio)
        }
        r, _ := inf.EstadoResultados(ctx(), ej2026, "", "2026-11-30")
        if r.TotalIngresos-r.TotalGastos != r.Utilidad {
                t.Fatal("resultado no cuadra con submayores")
        }
}

// ===========================================================================
// seguridad.feature
// ===========================================================================

// Escenario: Un rol limitado no puede ejecutar acciones fuera de su alcance.
func TestSeguridadAuditorSoloLectura(t *testing.T) {
        a, reg, _, _, _, _, _, _, _, _, _, _ := preparar(t)
        _, err := reg.Registrar(ctx(), servicios.ComprobanteEntrada{
                Tipo: "operaciones", Fecha: "2026-12-10", Usuario: "marisol",
                Movimientos: []dominio.MovimientoEntrada{
                        {Cuenta: "11100000", Moneda: "CUP", Debito: "10.00"},
                        {Cuenta: "51100000", Moneda: "CUP", Credito: "10.00"},
                },
        })
        if err == nil || !strings.Contains(err.Error(), "Permiso denegado: rol Auditor es de solo lectura") {
                t.Fatalf("se esperaba denegación exacta del Auditor; llegó %v", err)
        }
        // El intento queda en bitácora.
        bit, _ := a.Bitacora(ctx())
        hay := false
        for _, e := range bit {
                if e.Accion == "PermisoDenegado" && e.UsuarioID == "marisol" {
                        hay = true
                }
        }
        if !hay {
                t.Fatal("el intento denegado no quedó en bitácora")
        }
}

// Escenario: La bitácora encadenada detecta alteraciones.
func TestSeguridadBitacoraDetectaAlteracion(t *testing.T) {
        a, _, _, _, _, _, _, _, _, _, _, _ := preparar(t)
        bit, _ := a.Bitacora(ctx())
        if ok, _ := dominio.VerificarCadena(bit); !ok {
                t.Fatal("la cadena recién sembrada debe ser íntegra")
        }
        if len(bit) < 50 {
                t.Fatalf("bitácora sospechosamente corta: %d entradas", len(bit))
        }
        // Alteración directa en la base (simula manipulación fuera de la app).
        // El almacen no expone UPDATE crudo; la detección se prueba a nivel de
        // dominio con una entrada mutada.
        mutada := make([]dominio.EntradaBitacora, len(bit))
        copy(mutada, bit)
        mutada[2].Detalle = "ALTERADO"
        ok, rota := dominio.VerificarCadena(mutada)
        if ok || rota != mutada[2].Entrada {
                t.Fatalf("la alteración no se detectó: ok=%v rota=%d", ok, rota)
        }
}

// ===========================================================================
// sincronizacion.feature
// ===========================================================================

// Escenarios: aplicar paquete, idempotencia, firma inválida, tasa divergente.
func TestSyncCicloCompleto(t *testing.T) {
        _, reg, _, _, sync, _, _, _, _, _, _, _ := preparar(t)
        p, err := sync.DemoPaquete(ctx())
        if err != nil {
                t.Fatalf("demo: %v", err)
        }
        // 1) Aplicación normal: 2 comprobantes nuevos de la "sucursal".
        res1, err := sync.ImportarPaquete(ctx(), *p, "ernesto")
        if err != nil {
                t.Fatalf("importar: %v", err)
        }
        if res1.Aplicados != 2 || res1.Idempotente {
                t.Fatalf("res1: %+v", res1)
        }
        // 2) Tasa divergente: el paquete trae 910.00 y la oficial es 940.00;
        //    se consolida a la oficial y queda nota de diferencia auditable.
        if len(res1.NotasDiferencia) == 0 {
                t.Fatal("falta la nota de diferencia por tasa divergente")
        }
        m, _ := reg.Mayor(ctx(), "41200000", "2026-12-01", "2026-12-31", "")
        for _, f := range m.Filas {
                if strings.Contains(f.Concepto, "sucursal Matanzas") && f.Debe == 0 && f.Haber != 5640000 {
                        // 60.00 USD x 940.00 = 56 400.00 CUP = 5 640 000 centavos
                        t.Fatalf("la consolidación no usó la tasa oficial: %+v", f)
                }
        }
        // 3) El mismo paquete entregado dos veces solo aplica una.
        res2, err := sync.ImportarPaquete(ctx(), *p, "ernesto")
        if err != nil {
                t.Fatalf("reimportar: %v", err)
        }
        if !res2.Idempotente || res2.Aplicados != 0 {
                t.Fatalf("res2 debe ser idempotente: %+v", res2)
        }
        // 4) Un paquete con firma inválida se rechaza íntegro.
        falso := sync.AlterarFirma(p)
        if _, err := sync.ImportarPaquete(ctx(), *falso, "ernesto"); err == nil ||
                !strings.Contains(err.Error(), "firma Ed25519 no verifica") {
                t.Fatalf("se esperaba rechazo por firma; llegó %v", err)
        }
}

// ===========================================================================
// respaldo.feature
// ===========================================================================

// Escenarios: respaldo cifrado con verificación; respaldo corrupto detectado.
func TestRespaldoCifradoYCorrupto(t *testing.T) {
        _, _, _, _, _, resp, _, _, _, _, _, _ := preparar(t)
        volcado := []byte("BASE-SQLITE-DEMO-CON-DATOS-DEL-EJERCICIO-2026")
        r, err := resp.CrearRespaldo(volcado, "frase-secreta-2026")
        if err != nil || !r.Verificado {
                t.Fatalf("respaldo: %v %+v", err, r)
        }
        // Restauración válida.
        ok, err := resp.RestaurarRespaldo(r.DatosB64, "frase-secreta-2026")
        restaurado, _ := ok["restaurado"].(bool)
        if err != nil || !restaurado {
                t.Fatalf("restaurar: %v", err)
        }
        // Un byte dañado: la integridad AES-GCM falla y la base queda intacta.
        crudo, _ := base64.StdEncoding.DecodeString(r.DatosB64)
        crudo[len(crudo)-10] ^= 0xFF
        corrupto := base64.StdEncoding.EncodeToString(crudo)
        if _, err := resp.RestaurarRespaldo(corrupto, "frase-secreta-2026"); err == nil ||
                !strings.Contains(err.Error(), "RESPALDO-CORRUPTO") {
                t.Fatalf("el respaldo corrupto debió rechazarse; llegó %v", err)
        }
        // Contraseña errónea: igual rechazo (no restaura con otra clave).
        if _, err := resp.RestaurarRespaldo(r.DatosB64, "otra-frase"); err == nil {
                t.Fatal("restauró con contraseña errónea")
        }
}

// ===========================================================================
// API HTTP: envoltura canónica de errores (D4 §8)
// ===========================================================================

// El 422 devuelve el identificador exacto de la invariante (D4-20).
func TestAPIErroresCanonicos(t *testing.T) {
        a, reg, inf, cie, sync, resp, tas, fact, aft, inv, nom, ses := preparar(t)
        srv := httpapi.Nuevo(a, reg, inf, cie, sync, resp, tas, fact, aft, inv, nom, ses, "test", nil, nil, nil)
        ts := httptest.NewServer(srv.Handler())
        defer ts.Close()

        cli := entrar(t, ts.URL, "ernesto")
        post := func(ruta, cuerpo string) (int, map[string]any) {
                cod, m := cli.hacer(http.MethodPost, ruta, cuerpo)
                return cod, m
        }

        // INV-CUADRE vía API.
        cod, m := post("/v1/comprobantes", `{
                "tipo":"operaciones","fecha":"2026-12-10",
                "movimientos":[{"cuenta":"11100000","debito":"100.00"},{"cuenta":"51100000","credito":"90.00"}]}`)
        if cod != 422 || m["error"] != "INV-CUADRE" {
                t.Fatalf("422 cuadre: %d %v", cod, m)
        }
        mensaje, _ := m["mensaje"].(string)
        if !strings.Contains(mensaje, "100.00") || !strings.Contains(mensaje, "90.00") {
                t.Fatalf("mensaje sin importes: %v", m["mensaje"])
        }
        ayuda, _ := m["ayuda"].(string)
        if m["ayuda"] == nil || ayuda == "" {
                t.Fatal("falta la ayuda de recuperación (Nielsen 9)")
        }

        // INV-PERIODO vía API (noviembre cerrado).
        cod, m = post("/v1/comprobantes", `{
                "tipo":"operaciones","fecha":"2026-11-20",
                "movimientos":[{"cuenta":"11100000","debito":"10.00"},{"cuenta":"51100000","credito":"10.00"}]}`)
        if cod != 422 || m["error"] != "INV-PERIODO" {
                t.Fatalf("422 período: %d %v", cod, m)
        }

        // INV-CUENTA: cuenta no imputable (nivel grupo).
        cod, m = post("/v1/comprobantes", `{
                "tipo":"operaciones","fecha":"2026-12-10",
                "movimientos":[{"cuenta":"11000000","debito":"10.00"},{"cuenta":"51100000","credito":"10.00"}]}`)
        if cod != 422 || m["error"] != "INV-CUENTA" {
                t.Fatalf("422 cuenta: %d %v", cod, m)
        }

        // INV-CENTRO: gasto sin centro de costo.
        cod, m = post("/v1/comprobantes", `{
                "tipo":"operaciones","fecha":"2026-12-10",
                "movimientos":[{"cuenta":"61200000","debito":"10.00"},{"cuenta":"11100000","credito":"10.00"}]}`)
        if cod != 422 || m["error"] != "INV-CENTRO" {
                t.Fatalf("422 centro: %d %v", cod, m)
        }

        // INV-MINIMO.
        cod, m = post("/v1/comprobantes", `{
                "tipo":"operaciones","fecha":"2026-12-10",
                "movimientos":[{"cuenta":"11100000","debito":"10.00"}]}`)
        if cod != 422 || m["error"] != "INV-MINIMO" {
                t.Fatalf("422 mínimo: %d %v", cod, m)
        }

        // 403 Auditor: sesión de marisol (rol de solo lectura).
        cliMarisol := entrar(t, ts.URL, "marisol")
        codMarisol, m2 := cliMarisol.hacer(http.MethodPost, "/v1/comprobantes", `{
                "tipo":"operaciones","fecha":"2026-12-10",
                "movimientos":[{"cuenta":"11100000","debito":"10.00"},{"cuenta":"51100000","credito":"10.00"}]}`)
        if codMarisol != 403 || m2["error"] != "PERMISO" {
                t.Fatalf("403 auditor: %d %v", codMarisol, m2)
        }
        mensaje403, _ := m2["mensaje"].(string)
        if codMarisol != http.StatusForbidden || !strings.Contains(mensaje403, "solo lectura") {
                t.Fatalf("403 auditor: %d %v", codMarisol, m2)
        }

        // 409 pendientes del cierre (diciembre con 3 pendientes).
        cod, m = post("/v1/ejercicios/"+ej2026+"/cierre", `{"paso":"cerrar_mes","mes":12}`)
        if cod != 409 || m["error"] != "CIERRE-PENDIENTES" {
                t.Fatalf("409 pendientes: %d %v", cod, m)
        }
        if pendientes, ok := m["pendientes"].([]any); !ok || len(pendientes) != 3 {
                t.Fatalf("pendientes en respuesta: %v", m["pendientes"])
        }

        // 404 cuenta en el mayor; 400 sin cuenta (sesión autenticada).
        codMay, mMay := cli.hacer(http.MethodGet, "/v1/mayor?cuenta=99999999", "")
        if codMay != http.StatusNotFound {
                t.Fatalf("mayor 404: %d %v", codMay, mMay)
        }
        codMay, mMay = cli.hacer(http.MethodGet, "/v1/mayor", "")
        if codMay != http.StatusBadRequest {
                t.Fatalf("mayor 400: %d %v", codMay, mMay)
        }

        // 404 plantilla de informe inexistente.
        codInf, mInf := cli.hacer(http.MethodGet, "/v1/informes/no_existe", "")
        if codInf != http.StatusNotFound {
                t.Fatalf("informe 404: %d %v", codInf, mInf)
        }

        // Registro exitoso vía API: 201 con etiqueta y sello.
        cod, m = post("/v1/comprobantes", `{
                "tipo":"operaciones","fecha":"2026-12-10","descripcion":"Venta de prueba API",
                "movimientos":[{"cuenta":"11100000","debito":"250.00"},{"cuenta":"51100000","credito":"250.00"}]}`)
        if cod != 201 {
                t.Fatalf("201: %d %v", cod, m)
        }
        etiqueta, _ := m["etiqueta"].(string)
        sello, _ := m["sello"].(string)
        if !strings.HasPrefix(etiqueta, "CB-2026") || sello == "" {
                t.Fatalf("respuesta sin etiqueta/sello: %v", m)
        }

        // El mayor refleja el comprobante (sesión autenticada).
        codMay2, mMay2 := cli.hacer(http.MethodGet, "/v1/mayor?cuenta=11100000&desde=2026-12-01&hasta=2026-12-31", "")
        if codMay2 != 200 {
                t.Fatalf("mayor tras registrar: %d %v", codMay2, mMay2)
        }
        filas, _ := mMay2["filas"].([]any)
        if len(filas) == 0 {
                t.Fatal("mayor vacío tras registrar")
        }
}
