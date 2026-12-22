// Package puertos define las interfaces que separan el núcleo (dominio + servicios)
// de los adaptadores (SQLite, HTTP). ADR-008: las dependencias apuntan
// hacia adentro; este paquete no importa adaptadores.
package puertos

import (
        "context"
        "database/sql"
        "strconv"

        "balanza/internal/nucleo/dominio"
)

// FiltroComprobantes para listados de la UI.
type FiltroComprobantes struct {
        Desde, Hasta string
        Tipo         string
        Estado       string
        Cuenta       string
        Limite       int
}

// ---------------------------------------------------------------------------
// Facturación y tesorería (facturacion.feature)
// ---------------------------------------------------------------------------

// SerieFactura — serie autorizada por territorio (RN-05: numeración
// consecutiva sin huecos dentro de la serie).
type SerieFactura struct {
        Codigo     string `json:"codigo"`     // "A01-2026"
        Tipo       string `json:"tipo"`       // venta | compra
        Territorio string `json:"territorio"` // "La Habana"
        Estado     string `json:"estado"`     // activa
}

// Producto del catálogo comercial: precio y mapa contable.
type Producto struct {
        Codigo        string `json:"codigo"`
        Nombre        string `json:"nombre"`
        Unidad        string `json:"unidad"`         // unidad, plato, servicio, paquete
        Precio        int64  `json:"precio"`         // centavos CUP
        Moneda        string `json:"moneda"`         // CUP
        CuentaIngreso string `json:"cuenta_ingreso"` // 51100000 / 51200000
        CuentaCompra  string `json:"cuenta_compra"`  // 12100000 / 12200000 / ...
}

// FiltroFacturas para el listado de la UI.
type FiltroFacturas struct {
        Tipo, Estado, Tercero string
        Desde, Hasta          string
        Limite                int
}

// FilaFactura — factura para listados (con saldo y antigüedad calculados).
type FilaFactura struct {
        ID            string `json:"id"`
        Etiqueta      string `json:"etiqueta"`
        Tipo          string `json:"tipo"`
        Tercero       string `json:"tercero"`
        NombreTercero string `json:"nombre_tercero"`
        Fecha         string `json:"fecha"`
        Vence         string `json:"vence"`
        Moneda        string `json:"moneda"`
        Condicion     string `json:"condicion"`
        Estado        string `json:"estado"`
        Total         int64  `json:"total"`
        TotalCUP      int64  `json:"total_cup"`
        Cobrado       int64  `json:"cobrado"`
        CobradoCUP    int64  `json:"cobrado_cup"` // Σ importe_cup de sus cobros (evita N+1 en Panel)
        Saldo         int64  `json:"saldo"`
        Dias          int    `json:"dias"`
        Banda         string `json:"banda"`
        Vencida       bool   `json:"vencida"`
        ComprobanteID string `json:"comprobante_id"`
        Descripcion   string `json:"descripcion"`
}

// FilaCobro — cobro/pago con su asiento vinculado.
type FilaCobro struct {
        ID            string `json:"id"`
        FacturaID     string `json:"factura_id"`
        Etiqueta      string `json:"etiqueta"`
        TipoFactura   string `json:"tipo_factura"`
        Tercero       string `json:"tercero"`
        NombreTercero string `json:"nombre_tercero"`
        Fecha         string `json:"fecha"`
        Importe       int64  `json:"importe"`
        Moneda        string `json:"moneda"`
        Medio         string `json:"medio"`
        ImporteCUP    int64  `json:"importe_cup"`
        ComprobanteID string `json:"comprobante_id"`
        Usuario       string `json:"usuario"`
}

// FilaAntiguedad — saldo pendiente de un tercero por moneda y bandas.
type FilaAntiguedad struct {
        Tercero string `json:"tercero"`
        Nombre  string `json:"nombre"`
        Moneda  string `json:"moneda"`
        B0      int64  `json:"b0"`  // 0-30 días
        B31     int64  `json:"b31"` // 31-60
        B61     int64  `json:"b61"` // 61-90
        B91     int64  `json:"b91"` // +90
        Total   int64  `json:"total"`
}

// CuadreMoneda — facturas pendientes vs submayor de la cuenta (INV del
// feature: "el total por cobrar cuadra con el saldo del submayor").
type CuadreMoneda struct {
        Moneda   string `json:"moneda"`
        Cuenta   string `json:"cuenta"`
        Facturas int64  `json:"facturas"` // Σ saldos de facturas pendientes
        Submayor int64  `json:"submayor"` // Σ (débitos − créditos) del submayor
        Cuadra   bool   `json:"cuadra"`
}

// ResumenAntiguedad — matriz completa con verificación contra el libro.
type ResumenAntiguedad struct {
        Hasta   string           `json:"hasta"`
        Filas   []FilaAntiguedad `json:"filas"`
        Cuadres []CuadreMoneda   `json:"cuadres"`
}

// PosicionTesoreria — saldo de una cuenta de efectivo por moneda.
type PosicionTesoreria struct {
        Cuenta   string `json:"cuenta"`
        Nombre   string `json:"nombre"`
        Medio    string `json:"medio"` // etiqueta del medio
        Moneda   string `json:"moneda"`
        Saldo    int64  `json:"saldo"`     // en la moneda de la cuenta
        SaldoCUP int64  `json:"saldo_cup"` // equivalente CUP (tasa congelada)
}

// FilaFlujoMes — flujo de efectivo del mes (entradas/salidas de tesorería).
type FilaFlujoMes struct {
        Mes       int   `json:"mes"`
        Entradas  int64 `json:"entradas"` // créditos a cuentas de tesorería (CUP)
        Salidas   int64 `json:"salidas"`  // débitos a cuentas de tesorería (CUP)
        Neto      int64 `json:"neto"`
        Acumulado int64 `json:"acumulado"`
}

// FilaSaldo — proyección CQRS-lite (ADR-009). Se recalcula desde
// comprobantes; nunca se edita (RN-14).
type FilaSaldo struct {
        Cuenta        string `json:"cuenta"`
        Nombre        string `json:"nombre"`
        Naturaleza    string `json:"naturaleza"`
        Clase         int    `json:"clase"`
        SaldoInicialD int64  `json:"saldo_inicial_d"`
        SaldoInicialA int64  `json:"saldo_inicial_a"`
        Debe          int64  `json:"debe"`
        Haber         int64  `json:"haber"`
        SaldoFinalD   int64  `json:"saldo_final_d"`
        SaldoFinalA   int64  `json:"saldo_final_a"`
}

// FilaSaldoCentro — saldos de resultado agrupados por cuenta y centro
// (para el comprobante de cancelación con análisis de costo intacto).
type FilaSaldoCentro struct {
        Cuenta string `json:"cuenta"`
        Centro string `json:"centro"`
        Clase  int    `json:"clase"`
        Debe   int64  `json:"debe"`
        Haber  int64  `json:"haber"`
}

// FilaMayor — línea del mayor/submayor con saldo acumulado.
type FilaMayor struct {
        Fecha    string `json:"fecha"`
        Etiqueta string `json:"etiqueta"` // CB-2026-0451
        Tipo     string `json:"tipo"`
        Cuenta   string `json:"cuenta"`
        Tercero  string `json:"tercero"`
        Concepto string `json:"concepto"`
        Debe     int64  `json:"debe"`
        Haber    int64  `json:"haber"`
        Saldo    int64  `json:"saldo"` // con signo según naturaleza: deudor + / acreedor -
}

// ResumenPanel — kPI del panel.
type ResumenPanel struct {
        Ejercicio           string                `json:"ejercicio"`
        EjercicioID         string                `json:"ejercicio_id"`
        PeriodoActual       string                `json:"periodo_actual"`
        ComprobantesPeriodo int                   `json:"comprobantes_periodo"`
        ComprobantesAnio    int                   `json:"comprobantes_anio"`
        TotalDebitosCUP     int64                 `json:"total_debitos_cup"`
        TotalCreditosCUP    int64                 `json:"total_creditos_cup"`
        Descuadre           int64                 `json:"descuadre"`
        IngresosAnio        int64                 `json:"ingresos_anio"`
        GastosAnio          int64                 `json:"gastos_anio"`
        UtilidadAnio        int64                 `json:"utilidad_anio"`
        CajaBanco           int64                 `json:"caja_banco"`
        CuentasPorCobrar    int64                 `json:"cuentas_por_cobrar"`
        CuentasPorPagar     int64                 `json:"cuentas_por_pagar"`
        OutboxPendientes    int                   `json:"outbox_pendientes"`
        BitacoraEntradas    int                   `json:"bitacora_entradas"`
        CatalogoVersion     string                `json:"catalogo_version"`
        SaldoPorMes         []SaldoMensual        `json:"saldo_por_mes"`
        Ultimos             []dominio.Comprobante `json:"ultimos"`
        // KPIs de facturación del panel (facturacion.feature).
        VentasMes          int64 `json:"ventas_mes"`          // ingresos del mes en curso (CUP)
        FacturasPendientes int   `json:"facturas_pendientes"` // ventas sin cobrar
        PorCobrarFacturas  int64 `json:"por_cobrar_facturas"` // saldo pendiente CUP equivalente
        Vencidas           int   `json:"facturas_vencidas"`   // pendientes con vence < hoy
        ImporteVencido     int64 `json:"importe_vencido"`     // CUP equivalente
}

// SaldoMensual resume ingresos y gastos de un mes (gráfico del panel).
type SaldoMensual struct {
        Mes      string `json:"mes"`
        Ingresos int64  `json:"ingresos"`
        Gastos   int64  `json:"gastos"`
}

// Pendiente del cierre: ubicación exacta para el contador (feature cierre).
type Pendiente struct {
        Tipo    string `json:"tipo"` // borrador | conciliacion
        Ref     string `json:"ref"`
        Detalle string `json:"detalle"`
        Mes     int    `json:"mes"`
}

// NotaDiferencia — tasa divergente al consolidar (feature sincronizacion).
type NotaDiferencia struct {
        ID             string `json:"id"`
        PaqueteUUID    string `json:"paquete_uuid"`
        ComprobanteRef string `json:"comprobante_ref"`
        Moneda         string `json:"moneda"`
        TasaPaquete    int64  `json:"tasa_paquete"`
        TasaServidor   int64  `json:"tasa_servidor"`
        DeltaCUP       int64  `json:"delta_cup"`
        CreadoEn       string `json:"creado_en"`
}

// Almacen — puerto de persistencia que el núcleo exige. Lo implementa el
// adaptador SQLite (edición MIPYME, ADR-003) y podría implementarlo PostgreSQL.
type Almacen interface {
        // Transacción: todo registro es atómico (INV-* o nada; nunca a medias).
        Tx(ctx context.Context, fn func(tx AlmacenTx) error) error

        // Lecturas fuera de transacción
        EmpresaActual(ctx context.Context) (string, string, error) // id, nombre
        Usuarios(ctx context.Context) ([]dominio.Usuario, error)
        UsuarioPorNombre(ctx context.Context, nombre string) (dominio.Usuario, error)
        Cuentas(ctx context.Context) ([]dominio.Cuenta, error)
        CuentaPorCodigo(ctx context.Context, codigo string) (dominio.Cuenta, error)
        Terceros(ctx context.Context) ([]dominio.Tercero, error)
        Centros(ctx context.Context) ([]dominio.CentroCosto, error)
        Tasas(ctx context.Context) ([]dominio.TasaCambio, error)
        TasaVigente(ctx context.Context, moneda string, fecha string) (dominio.TasaCambio, error)
        Ejercicios(ctx context.Context) ([]dominio.Ejercicio, error)
        EjercicioPorID(ctx context.Context, id string) (dominio.Ejercicio, error)
        EjercicioPorAnio(ctx context.Context, anio int) (dominio.Ejercicio, error)
        Periodos(ctx context.Context, ejercicioID string) ([]dominio.Periodo, error)
        PeriodoPorID(ctx context.Context, id string) (dominio.Periodo, dominio.Ejercicio, error)
        PeriodoPorFecha(ctx context.Context, fecha string) (dominio.Periodo, dominio.Ejercicio, error)
        ComprobantePorID(ctx context.Context, id string) (dominio.Comprobante, error)
        ComprobantePorEtiqueta(ctx context.Context, etiqueta string) (dominio.Comprobante, error)
        Comprobantes(ctx context.Context, f FiltroComprobantes) ([]dominio.Comprobante, error)
        Bitacora(ctx context.Context) ([]dominio.EntradaBitacora, error)
        OutboxPendientes(ctx context.Context) (int, error)
        ActivosFijos(ctx context.Context) ([]ActivoFijo, error)
        ActivosFijosVigentes(ctx context.Context) ([]ActivoFijo, error)
        ActivoFijoPorID(ctx context.Context, id string) (ActivoFijo, error)
        MovimientosAFT(ctx context.Context, activoID string) ([]MovimientoAFT, error)
        CatalogoMINFP(ctx context.Context) (VersionMINFP, error)
        // Proyecciones (CQRS-lite, ADR-009): recalculables desde el libro.
        SaldosPorCuenta(ctx context.Context, desde, hasta string, clases []int) ([]FilaSaldo, error)
        SaldosPorCuentaCentro(ctx context.Context, desde, hasta string, clases []int) ([]FilaSaldoCentro, error)
        MayorCuenta(ctx context.Context, cuenta, desde, hasta, tercero string) ([]FilaMayor, int64, int64, error)
        SaldosMensuales(ctx context.Context, ejercicioID string) ([]SaldoMensual, error)
        Panel(ctx context.Context, ejercicioID string) (ResumenPanel, error)
        PendientesCierre(ctx context.Context, ejercicioID string, mes int) ([]Pendiente, error)
        ConciliacionesPendientes(ctx context.Context, periodoID string) ([]ConciliacionPendiente, error)
        NotasDiferencia(ctx context.Context) ([]NotaDiferencia, error)
        PaquetesImportados(ctx context.Context) ([]string, error)
        SellosComprobantes(ctx context.Context, ejercicioID string) ([]string, error)
        // Facturación y tesorería (facturacion.feature).
        Series(ctx context.Context) ([]SerieFactura, error)
        Productos(ctx context.Context) ([]Producto, error)
        Facturas(ctx context.Context, f FiltroFacturas) ([]FilaFactura, error)
        FacturaPorID(ctx context.Context, id string) (FilaFactura, []dominio.FacturaLinea, []FilaCobro, error)
        Cobros(ctx context.Context, facturaID string) ([]FilaCobro, error)
        TodosCobros(ctx context.Context) ([]FilaCobro, error)
        AntiguedadSaldos(ctx context.Context, hasta string) (ResumenAntiguedad, error)
        Tesoreria(ctx context.Context) ([]PosicionTesoreria, error)
        FlujoPorMes(ctx context.Context, ejercicioID string) ([]FilaFlujoMes, int64, error)

        // Inventarios y kardex (inventario.feature · RF-013, RF-014, RN-10).
        AlmacenesInv(ctx context.Context) ([]AlmacenInv, error)
        Articulos(ctx context.Context) ([]Articulo, error)
        ArticuloPorCodigo(ctx context.Context, codigo string) (Articulo, error)
        KardexArticulo(ctx context.Context, codigo string) ([]MovimientoKardex, error)
        AjustesInventario(ctx context.Context, estado string) ([]AjusteInventario, error)
        AjustePorID(ctx context.Context, id string) (AjusteInventario, error)

        // Nómina cubana (nomina.feature · RF-015..017, RN-11, Ley 149/2022).
        Trabajadores(ctx context.Context) ([]Trabajador, error)
        TrabajadorPorID(ctx context.Context, id string) (Trabajador, error)
        ConceptosNomina(ctx context.Context) ([]ConceptoNomina, error)
        ConceptoPorCodigo(ctx context.Context, codigo string) (ConceptoNomina, error)
        TasasConcepto(ctx context.Context) ([]TasaConcepto, error)
        TasaConceptoVigente(ctx context.Context, concepto, fecha string) (TasaConcepto, error)
        NominaPorPeriodo(ctx context.Context, anio, mes int) (Nomina, error)
        NominaPorID(ctx context.Context, id string) (Nomina, error)
        LineasNomina(ctx context.Context, nominaID string) ([]LineaNomina, error)
        AccesosDatosPersonales(ctx context.Context) ([]AccesoDatos, error)

        // Semilla / mantenimiento (usado por semillas y pruebas)
        YaSembrado(ctx context.Context) (bool, error)
}

// AlmacenTx — operaciones de escritura dentro de una transacción.
type AlmacenTx interface {
        InsertarEmpresa(ctx context.Context, id, nombre, nif string) error
        InsertarUsuario(ctx context.Context, u dominio.Usuario) error
        InsertarCuenta(ctx context.Context, c dominio.Cuenta) error
        InsertarTercero(ctx context.Context, t dominio.Tercero) error
        InsertarCentro(ctx context.Context, c dominio.CentroCosto) error
        InsertarTasa(ctx context.Context, t dominio.TasaCambio) error
        InsertarCatalogoVersion(ctx context.Context, id, firma string) error
        InsertarEjercicio(ctx context.Context, e dominio.Ejercicio) error
        InsertarPeriodo(ctx context.Context, p dominio.Periodo) error
        CambiarEstadoPeriodo(ctx context.Context, periodoID string, estado dominio.EstadoPeriodo) error
        CambiarEstadoEjercicio(ctx context.Context, ejercicioID string, estado dominio.EstadoEjercicio, sello string) error
        UltimoNumero(ctx context.Context, empresaID string, tipo dominio.TipoComprobante, ejercicioID string) (int, error)
        InsertarComprobante(ctx context.Context, c *dominio.Comprobante) error
        ActualizarEstadoComprobante(ctx context.Context, id string, estado dominio.EstadoComprobante) error
        EliminarComprobanteBorrador(ctx context.Context, id string) error
        BitacoraUltima(ctx context.Context) (*dominio.EntradaBitacora, error)
        InsertarBitacora(ctx context.Context, e *dominio.EntradaBitacora) error
        InsertarOutbox(ctx context.Context, ev dominio.EventoDominio) error
        InsertarActivoFijo(ctx context.Context, a ActivoFijo) error
        InsertarMovimientoAFT(ctx context.Context, m MovimientoAFT) error
        ActualizarActivoFijo(ctx context.Context, id, estado, centro string, depAcumulada int64, fechaBaja string) error
        InsertarMINFPVersion(ctx context.Context, v VersionMINFP) error
        InsertarMINFPGrupo(ctx context.Context, versionID string, g GrupoMINFP) error
        EstablecerClaveInicial(ctx context.Context, usuarioID, hash string) error
        // EstablecerClaveDemo fija el hash SIN cambio obligatorio: solo la usa la
        // siembra para la cuenta «admin» de la demostración (v0.2.1).
        EstablecerClaveDemo(ctx context.Context, usuarioID, hash string) error
        InsertarConciliacion(ctx context.Context, cp ConciliacionPendiente) error
        ClasificarConciliacion(ctx context.Context, id string) error
        InsertarCierrePaso(ctx context.Context, ejercicioID string, mes int, paso, estado, evidencia string) error
        PasoCierre(ctx context.Context, ejercicioID string, paso string, mes int) (estado string, evidencia string, err error)
        InsertarNotaDiferencia(ctx context.Context, n NotaDiferencia) error
        RegistrarPaqueteImportado(ctx context.Context, uuid string) error
        PaqueteYaImportado(ctx context.Context, uuid string) (bool, error)
        ComprobanteExiste(ctx context.Context, id string) (bool, error)
        // Facturación y tesorería.
        InsertarSerie(ctx context.Context, s SerieFactura) error
        InsertarProducto(ctx context.Context, p Producto) error
        UltimoNumeroFactura(ctx context.Context, serie string) (int, error)
        InsertarFactura(ctx context.Context, f *dominio.Factura, lineas []dominio.FacturaLinea) error
        ActualizarEstadoFactura(ctx context.Context, id string, estado dominio.EstadoFactura) error
        InsertarCobro(ctx context.Context, c *dominio.Cobro) error
        // Inventarios y kardex (todo dentro de la misma transacción atómica).
        InsertarAlmacenInv(ctx context.Context, a AlmacenInv) error
        InsertarArticulo(ctx context.Context, a Articulo) error
        InsertarMovimientoKardex(ctx context.Context, m MovimientoKardex) error
        ActualizarArticulo(ctx context.Context, codigo string, existencia, costoPromedio int64) error
        InsertarAjusteInventario(ctx context.Context, a AjusteInventario) error
        ActualizarAjusteInventario(ctx context.Context, id, estado, aprobadoPor, comprobanteID, aprobadoEn string) error
        // Nómina (catálogo firmado + nóminas + Ley 149/2022).
        InsertarTrabajador(ctx context.Context, t Trabajador) error
        InsertarConceptoNomina(ctx context.Context, c ConceptoNomina) error
        InsertarTasaConcepto(ctx context.Context, t TasaConcepto) error
        InsertarNomina(ctx context.Context, n *Nomina, lineas []LineaNomina) error
        ReemplazarNomina(ctx context.Context, n *Nomina, lineas []LineaNomina) error
        ActualizarNominaContabilizada(ctx context.Context, id, estado, comprobanteID string) error
        InsertarAccesoDatos(ctx context.Context, a AccesoDatos) error
}

// ActivoFijo — agregado AFT del submayor (activos_fijos.feature · RF-018, RN-09).
// El estado (centro, dep acumulada, baja) muta solo dentro de la transacción
// del movimiento correspondiente; la historia vive en MovimientoAFT.
type ActivoFijo struct {
        ID                  string
        Codigo              string // "EQ-001" (etiqueta física legible)
        Nombre              string
        Tipo                string // Equipos, Edificaciones, Mobiliario, Vehículos...
        CuentaActivo        string
        CuentaDepAcumulada  string
        CuentaGasto         string
        Centro              string
        ValorInicial        int64 // centavos CUP
        VidaUtilMeses       int
        DepreciacionMensual int64 // cuota fija calculada al alta (centavos)
        AltaFecha           string
        Estado              string // "vigente" | "baja"
        FechaBaja           string
        DepAcumulada        int64 // centavos acumulados por el motor del cierre
}

// Vigente dice si el activo admite depreciación y traslados.
func (a ActivoFijo) Vigente() bool { return a.Estado == "vigente" }

// ValorEnLibros — valor original menos depreciación acumulada (≥ 0).
func (a ActivoFijo) ValorEnLibros() int64 {
        v := a.ValorInicial - a.DepAcumulada
        if v < 0 {
                return 0
        }
        return v
}

// MovimientoAFT — libro de solo anexión del submayor de activos fijos:
// altas, traslados, depreciaciones y bajas; nunca se edita ni se borra.
type MovimientoAFT struct {
        ID            string
        ActivoID      string
        Tipo          string // alta | traslado | depreciacion | baja
        Fecha         string
        CentroOrigen  string
        CentroDestino string
        Importe       int64  // valor del alta o cuota/ajuste de depreciación
        DepAcumulada  int64  // acumulada del activo DESPUÉS del movimiento
        ComprobanteID string // asiento contable vinculado ("" en traslados)
        Detalle       string
        UsuarioID     string
        CreadoEn      string
}

// ---------------------------------------------------------------------------
// Catálogo oficial MINFP (RES-494/16, NCIF Sección IV) · versión firmada.
// ---------------------------------------------------------------------------

// GrupoMINFP — grupo de primer nivel del clasificador (100…900).
type GrupoMINFP struct {
        Codigo     string // "100"…"900"
        Nombre     string
        Nivel      int  // 1 grupo, 2 subgrupo, 3 rubro…
        Verificado bool // el nombre proviene de la publicación oficial verificada
}

// VersionMINFP — versión del clasificador con firma Ed25519 y vigencia.
type VersionMINFP struct {
        ID           string
        Version      string // "RES-494-16"
        Firma        string // Ed25519 sobre la serialización canónica
        VigenteDesde string // "2017-01-01" (RES 494/16 SÉPTIMO)
        VigenteHasta string // "" = vigente
        Grupos       []GrupoMINFP
}

// ---------------------------------------------------------------------------
// Sesiones y credenciales (hardening v0.2.0 · Bloque A).
// El hash es formato PHC argon2id opaco para el núcleo; el adaptador seg
// lo produce y verifica (las dependencias apuntan hacia adentro).
// ---------------------------------------------------------------------------

// CredencialesUsuario — lo que el almacén devuelve para autenticar.
type CredencialesUsuario struct {
        ID               string
        Nombre           string
        Rol              string
        HashClave        string // PHC argon2id
        DebeCambiarClave bool
        IntentosFallidos int
        BloqueadoHasta   string // ISO; "" = sin bloqueo
}

// Sesion — sesión persistida; HashToken es SHA-256 del token de la cookie.
type Sesion struct {
        HashToken string
        UsuarioID string
        CSRF      string
        CreadoEn  string
        ExpiraEn  string
        Revocada  bool
}

// AlmacenSesiones — puerto de persistencia de sesiones/credenciales.
// Lo implementa el mismo adaptador SQLite; el gestor de sesiones (adaptador
// seg) lo consume sin conocer el motor.
type AlmacenSesiones interface {
        CredencialesPorNombre(ctx context.Context, nombre string) (CredencialesUsuario, error)
        CredencialesPorID(ctx context.Context, id string) (CredencialesUsuario, error)
        CambiarClaveUsuario(ctx context.Context, usuarioID, hash string) error
        RegistrarIntentoFallido(ctx context.Context, usuarioID, bloqueadoHasta string) error
        ReiniciarIntentos(ctx context.Context, usuarioID string) error
        CrearSesion(ctx context.Context, s Sesion) error
        SesionPorHash(ctx context.Context, hash string) (Sesion, error)
        RevocarSesion(ctx context.Context, hash string) error
}

// ConciliacionPendiente — diferencias bancarias sin clasificar (feature cierre).
type ConciliacionPendiente struct {
        ID          string
        PeriodoID   string
        Descripcion string
        Importe     int64
        Clasificada bool
}

// ---------------------------------------------------------------------------
// Inventarios y kardex a costo promedio ponderado (inventario.feature)
// ---------------------------------------------------------------------------

// AlmacenInv — almacén físico donde custodian los artículos.
type AlmacenInv struct {
        Codigo string `json:"codigo"`
        Nombre string `json:"nombre"`
}

// Articulo — ficha del inventario con su existencia y costo promedio móvil
// (RN-10). El costo promedio se recalcula SOLO en las entradas; las salidas
// consumen al promedio vigente (libro de solo anexión del kardex).
type Articulo struct {
        Codigo           string `json:"codigo"`
        Nombre           string `json:"nombre"`
        Unidad           string `json:"unidad"` // kg, unidad, lote, litro…
        Almacen          string `json:"almacen"`
        CuentaInventario string `json:"cuenta_inventario"` // 12100000 / 12200000 / 12300000
        CuentaGasto      string `json:"cuenta_gasto"`      // 61100000 (costo del consumo)
        Centro           string `json:"centro"`            // centro de costo del consumo
        Existencia       int64  `json:"existencia"`        // unidades
        CostoPromedio    int64  `json:"costo_promedio"`    // centavos por unidad
}

// ValorInventario — existencia valorizada al costo promedio (centavos).
func (a Articulo) ValorInventario() int64 { return a.Existencia * a.CostoPromedio }

// MovimientoKardex — línea del kardex (solo anexión): entradas, salidas y
// ajustes valorizados; congela el estado existencias/costo DESPUÉS del movimiento.
type MovimientoKardex struct {
        ID                string `json:"id"`
        Articulo          string `json:"articulo"`
        Tipo              string `json:"tipo"` // entrada | salida | ajuste
        Fecha             string `json:"fecha"`
        Cantidad          int64  `json:"cantidad"`           // unidades (+ entrada / − salida / ± ajuste)
        CostoUnitario     int64  `json:"costo_unitario"`     // centavos/unidad (compra o promedio)
        Importe           int64  `json:"importe"`            // valor del movimiento en centavos
        ExistenciaDespues int64  `json:"existencia_despues"` // existencia tras el movimiento
        CostoPromDespues  int64  `json:"costo_prom_despues"` // costo promedio tras el movimiento
        ComprobanteID     string `json:"comprobante_id"`
        Detalle           string `json:"detalle"`
        UsuarioID         string `json:"usuario_id"`
        AprobadoPor       string `json:"aprobado_por"` // solo ajustes (doble aprobación)
        CreadoEn          string `json:"creado_en"`
}

// AjusteInventario — conteo físico pendiente de doble aprobación (escenario 4).
type AjusteInventario struct {
        ID               string `json:"id"`
        Articulo         string `json:"articulo"`
        Fecha            string `json:"fecha"`
        ExistenciaLibro  int64  `json:"existencia_libro"`
        ExistenciaFisica int64  `json:"existencia_fisica"`
        Diferencia       int64  `json:"diferencia"` // física − libro
        Importe          int64  `json:"importe"`    // valor de la diferencia al promedio
        Estado           string `json:"estado"`     // pendiente | aprobado
        ComprobanteID    string `json:"comprobante_id"`
        SolicitadoPor    string `json:"solicitado_por"`
        AprobadoPor      string `json:"aprobado_por"`
        Motivo           string `json:"motivo"`
        CreadoEn         string `json:"creado_en"`
        AprobadoEn       string `json:"aprobado_en"`
}

// ---------------------------------------------------------------------------
// Nómina cubana (nomina.feature · Ley 149/2022)
// ---------------------------------------------------------------------------

// Trabajador — datos personales CIFRADOS en reposo (AES-256-GCM en el
// adaptador seg a través del puerto Cifrador): nombre completo y carnet de
// identidad viajan siempre como BLOB opaco para el almacén.
type Trabajador struct {
        ID            string `json:"id"`
        Codigo        string `json:"codigo"`
        NombreCifrado []byte `json:"-"`
        CICifrada     []byte `json:"-"`
        Cargo         string `json:"cargo"`
        Centro        string `json:"centro"`
        SalarioBasico int64  `json:"salario_basico"` // centavos CUP
        Estado        string `json:"estado"`         // activo | inactivo
        CreadoEn      string `json:"creado_en"`
}

// ConceptoNomina — concepto del catálogo salarial firmado (devengo o
// retención) con su mapa contable: gasto (devengo) o pasivo (retención).
type ConceptoNomina struct {
        Codigo       string `json:"codigo"`
        Nombre       string `json:"nombre"`
        Tipo         string `json:"tipo"`          // devengo | retencion
        Base         string `json:"base"`          // salario_basico
        CuentaGasto  string `json:"cuenta_gasto"`  // 61200000 (devengos)
        CuentaPasivo string `json:"cuenta_pasivo"` // 41300000/41400000 (retenciones)
        Firma        string `json:"firma"`         // firma del catálogo (ADR-006)
}

// TasaConcepto — tasa del concepto con vigencia (RN-11): la historia completa
// nunca se edita; un cambio rige desde su fecha (escenario 2 del feature).
type TasaConcepto struct {
        ID           string `json:"id"`
        Concepto     string `json:"concepto"`
        VigenteDesde string `json:"vigente_desde"`
        TasaBP       int64  `json:"tasa_bp"` // puntos básicos (500 pb = 5,00 %)
        Firma        string `json:"firma"`
        CreadoEn     string `json:"creado_en"`
}

// Nomina — nómina mensual de un período con sus totales y asiento vinculado.
type Nomina struct {
        ID               string `json:"id"`
        EjercicioID      string `json:"ejercicio_id"`
        PeriodoID        string `json:"periodo_id"`
        Anio             int    `json:"anio"`
        Mes              int    `json:"mes"`
        Estado           string `json:"estado"` // procesada | contabilizada
        TotalDevengado   int64  `json:"total_devengado"`
        TotalRetenciones int64  `json:"total_retenciones"`
        TotalNeto        int64  `json:"total_neto"`
        ComprobanteID    string `json:"comprobante_id"`
        ProcesadaPor     string `json:"procesada_por"`
        ProcesadaEn      string `json:"procesada_en"`
}

// Etiqueta legible del período: "Nómina Diciembre 2026".
func (n Nomina) Etiqueta() string {
        return "Nómina " + nombreMesES(n.Mes) + " " + strconv.Itoa(n.Anio)
}

// LineaNomina — devengo/retención por trabajador. El detalle JSON guarda los
// conceptos aplicados con sus importes; NUNCA datos personales (Ley 149/2022:
// mínimo necesario: el nombre y la identidad viven cifrados en el trabajador).
type LineaNomina struct {
        ID           string `json:"id"`
        NominaID     string `json:"nomina_id"`
        TrabajadorID string `json:"trabajador_id"`
        Centro       string `json:"centro"`
        Devengado    int64  `json:"devengado"`
        Retenciones  int64  `json:"retenciones"`
        Neto         int64  `json:"neto"`
        Detalle      string `json:"detalle"` // JSON de conceptos aplicados
}

// AccesoDatos — registro de accesos a datos personales (Ley 149/2022):
// cada exportación exige finalidad y queda trazada.
type AccesoDatos struct {
        ID        string `json:"id"`
        Usuario   string `json:"usuario"`
        Finalidad string `json:"finalidad"`
        Registros int    `json:"registros"`
        CreadoEn  string `json:"creado_en"`
}

// nombreMesES — nombre del mes en español (compartido con la UI).
func nombreMesES(m int) string {
        nombres := []string{"", "Enero", "Febrero", "Marzo", "Abril", "Mayo", "Junio",
                "Julio", "Agosto", "Septiembre", "Octubre", "Noviembre", "Diciembre"}
        if m >= 1 && m <= 12 {
                return nombres[m]
        }
        return "?"
}

// Cifrador — puerto de cifrado de datos personales en reposo (Ley 149/2022).
// Lo implementa el adaptador seg con AES-256-GCM; el núcleo solo ve bytes
// opacos (arquitectura hexagonal: la criptografía es un detalle de infra).
type Cifrador interface {
        // Cifrar sella el texto con una clave de 256 bits (nonce aleatorio incluido).
        Cifrar(texto string) ([]byte, error)
        // Descifrar devuelve el texto original del BLOB almacenado.
        Descifrar(datos []byte) (string, error)
}

var _ = sql.ErrNoRows // referencia de conveniencia para adaptadores
