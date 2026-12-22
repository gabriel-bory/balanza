// Package dominio contiene el núcleo contable de Balanza, puro y sin dependencias.
// Arquitectura hexagonal (ADR-008): este paquete no conoce SQLite ni HTTP.
// Lenguaje ubicuo según D4; invariantes con identificador estable
// (mismo código en SRS, dominio, mensajes de error y pruebas BDD).
package dominio

import (
        "crypto/rand"
        "crypto/sha256"
        "encoding/hex"
        "errors"
        "fmt"
        "strconv"
        "strings"
        "time"
)

// ---------------------------------------------------------------------------
// Identificadores y utilidades
// ---------------------------------------------------------------------------

// NuevoUUID — UUID v7 (48 bits de milisegundos + aleatorio). Generación
// offline sin colisión entre unidades (D4-12). Sin dependencia externa.
func NuevoUUID() string {
        var b [16]byte
        ms := uint64(time.Now().UnixMilli())
        b[0] = byte(ms >> 40 & 0xff) // año >275760 no cabe: máscara explícita
        b[1] = byte(ms >> 32 & 0xff)
        b[2] = byte(ms >> 24 & 0xff)
        b[3] = byte(ms >> 16 & 0xff)
        b[4] = byte(ms >> 8 & 0xff)
        b[5] = byte(ms & 0xff)
        if _, err := rand.Read(b[6:]); err != nil {
                // crypto/rand solo falla si el sistema no aporta entropía: estado
                // irrecuperable para generar identificadores (no hay fuente de respaldo).
                panic("balanza: entropía del sistema insuficiente: " + err.Error())
        }
        b[6] = (b[6] & 0x0f) | 0x70 // versión 7
        b[8] = (b[8] & 0x3f) | 0x80 // variante RFC 4122 en el byte 8 (hallado por dominio_test)
        const h = "0123456789abcdef"
        var sb strings.Builder
        for i, v := range b {
                if i == 4 || i == 6 || i == 8 || i == 10 {
                        sb.WriteByte('-')
                }
                sb.WriteByte(h[v>>4])
                sb.WriteByte(h[v&0xf])
        }
        return sb.String()
}

// HashSHA256 devuelve el hash hex SHA-256 del texto.
func HashSHA256(texto string) string {
        h := sha256.Sum256([]byte(texto))
        return hex.EncodeToString(h[:])
}

// ---------------------------------------------------------------------------
// Dinero: centavos enteros (INV-CUADRE exige centavos enteros, D4-5).
// Tasa: centavos de CUP por 1 unidad de moneda extranjera.
// ---------------------------------------------------------------------------

// CentavosDesdeTexto parsea "922.00" o "922,00" a centavos. Rechaza negativos.
func CentavosDesdeTexto(s string) (int64, error) {
        s = strings.TrimSpace(strings.ReplaceAll(s, ",", "."))
        if s == "" {
                return 0, nil
        }
        f, err := strconv.ParseFloat(s, 64)
        if err != nil || f < 0 {
                return 0, fmt.Errorf("importe inválido: %q", s)
        }
        return int64(f*100 + 0.5), nil
}

// TextoDesdeCentavos — 92200 -> "922.00" (formato interno/API, la UI lo adapta).
func TextoDesdeCentavos(c int64) string {
        signo := ""
        if c < 0 {
                signo, c = "-", -c
        }
        return fmt.Sprintf("%s%d.%02d", signo, c/100, c%100)
}

// ConvertirACUP — importe original (centavos) x tasa (centavos CUP por
// UNIDAD de moneda) -> importe en centavos CUP.
// unidades = origenCentavos/100; CUP_centavos = unidades x tasaCentavos
// => CUP_centavos = (origenCentavos x tasaCentavos) / 100, redondeo half-up.
// Ejemplo: 100.00 USD (10 000 cent) x 922.00 (92 200 cent/unidad)
//
//      = 9 220 000 cent CUP = 92 200.00 CUP.
func ConvertirACUP(origenCentavos, tasaCentavos int64) int64 {
        return (origenCentavos*tasaCentavos + 50) / 100
}

// ---------------------------------------------------------------------------
// Tipos del dominio
// ---------------------------------------------------------------------------

// Moneda es el código de moneda soportado por el núcleo (multimoneda.feature).
type Moneda string

// Monedas soportadas por el núcleo (multimoneda.feature).
const (
        CUP Moneda = "CUP" // peso cubano: moneda de cuenta
        USD Moneda = "USD" // divisa en efectivo
        MLC Moneda = "MLC" // moneda libremente convertible electrónica
)

// MonedaValida dice si el código es CUP, USD o MLC.
func MonedaValida(m string) bool { return m == string(CUP) || m == string(USD) || m == string(MLC) }

// Naturaleza — naturalezaDeCuenta: deudora (activo/gasto) o acreedora (pasivo/patrimonio/ingreso).
type Naturaleza string

// Naturalezas de saldo de las cuentas del PUC.
const (
        Deudora   Naturaleza = "deudora"   // activo y gasto
        Acreedora Naturaleza = "acreedora" // pasivo, patrimonio e ingreso
)

// Cuenta del catálogo firmado (ADR-006). Las cuentas usadas quedan
// bloqueadas contra borrado; la vigencia se resuelve a la fecha del comprobante.
type Cuenta struct {
        Codigo       string     `json:"codigo"`
        Nombre       string     `json:"nombre"`
        Naturaleza   Naturaleza `json:"naturaleza"`
        Clase        int        `json:"clase"` // 1 Activo Circulante, 2 Activo Fijo, 3 Patrimonio, 4 Pasivo, 5 Ingresos, 6 Gastos
        Nivel        int        `json:"nivel"`
        Padre        string     `json:"padre"`
        Imputable    bool       `json:"imputable"` // solo las hojas admiten movimientos (INV-CUENTA)
        ExigeTercero bool       `json:"exige_tercero"`
        ExigeCentro  bool       `json:"exige_centro"`
        VigenteDesde string     `json:"vigente_desde"`
        VigenteHasta string     `json:"vigente_hasta"` // vacía = vigente
}

// VigenteA dice si la cuenta puede usarse en una fecha (RN-03).
func (c Cuenta) VigenteA(fecha string) bool {
        return c.VigenteDesde <= fecha && (c.VigenteHasta == "" || fecha <= c.VigenteHasta)
}

// Tercero es un cliente, proveedor, organismo o trabajador del submayor.
type Tercero struct {
        Codigo string `json:"codigo"`
        Nombre string `json:"nombre"`
        Tipo   string `json:"tipo"` // cliente, proveedor, organismo, trabajador
}

// CentroCosto agrupa gastos por área de responsabilidad.
type CentroCosto struct {
        Codigo string `json:"codigo"`
        Nombre string `json:"nombre"`
}

// Usuario es la identidad que actúa; el rol define sus permisos (seguridad.feature).
type Usuario struct {
        ID     string
        Nombre string
        Rol    string // Contador, Tesorero, Administrador, Auditor, Nómina, Gerencia, Sincronización
}

// SoloLectura — el Auditor y la Gerencia no pueden escribir (features
// seguridad.feature y nomina.feature: gerencia solo consulta totales).
func (u Usuario) SoloLectura() bool { return u.Rol == "Auditor" || u.Rol == "Gerencia" }

// PuedeRegistrar dice si el rol puede escribir comprobantes o facturas.
func (u Usuario) PuedeRegistrar() bool {
        return u.Rol == "Contador" || u.Rol == "Tesorero" || u.Rol == "Administrador"
}

// PuedeCerrar dice si el rol puede ejecutar el cierre.
func (u Usuario) PuedeCerrar() bool { return u.Rol == "Contador" || u.Rol == "Administrador" }

// EsAdmin dice si el rol es Administrador (reapertura, congelar).
func (u Usuario) EsAdmin() bool { return u.Rol == "Administrador" }

// PuedeNomina — solo el rol Nómina administra trabajadores y procesa la
// nómina; sus asientos nacen del servicio canónico, no del editor libre.
func (u Usuario) PuedeNomina() bool { return u.Rol == "Nómina" }

// VeNominaIndividual — datos personales y salarios individuales solo para
// el rol Nómina (nomina.feature, escenario 3: "no ve nombres, identidades
// ni salarios individuales").
func (u Usuario) VeNominaIndividual() bool { return u.Rol == "Nómina" }

// PuedeExportarDatos — la exportación de datos personales (Ley 149/2022)
// queda reservada al Auditor con finalidad registrada y al Administrador.
func (u Usuario) PuedeExportarDatos() bool { return u.Rol == "Auditor" || u.Rol == "Administrador" }

// TasaCambio con vigencia por fecha (D4-12): historia completa, nunca se edita.
type TasaCambio struct {
        ID         string
        Moneda     Moneda
        FechaDesde string // ISO
        Tasa       int64  // centavos CUP por 1 unidad
        Fuente     string // p.ej. "CADECA oficial", "BCC"
        Ambito     string
}

// EstadoPeriodo es la situación del mes contable frente al registro.
type EstadoPeriodo string

// Estados posibles de un período contable (INV-PERIODO).
const (
        Abierto   EstadoPeriodo = "abierto"   // admite registro
        Cerrado   EstadoPeriodo = "cerrado"   // bloqueado tras el cierre
        Congelado EstadoPeriodo = "congelado" // ejercicio sellado
)

// Periodo es el mes contable dentro de un ejercicio.
type Periodo struct {
        ID          string
        EjercicioID string
        Mes         int // 1..12
        Estado      EstadoPeriodo
}

// EstadoEjercicio es la situación del año fiscal.
type EstadoEjercicio string

// Estados posibles de un ejercicio fiscal.
const (
        EjAbierto   EstadoEjercicio = "abierto"   // año en curso
        EjCongelado EstadoEjercicio = "congelado" // año sellado definitivamente
)

// Ejercicio es el año fiscal con su estado y sello final.
type Ejercicio struct {
        ID     string
        Anio   int
        Estado EstadoEjercicio
        Sello  string // sello final al congelar (RN-12)
}

// ---------------------------------------------------------------------------
// Agregado Comprobante (D4 §3.1): raíz del agregado central.
// Libro de solo anexión (ADR-004): sin edición ni borrado tras Registrado.
// ---------------------------------------------------------------------------

// TipoComprobante clasifica el asiento según su origen.
type TipoComprobante string

// Tipos de comprobante del libro (D4 §3.1).
const (
        TOperaciones   TipoComprobante = "operaciones"   // día a día
        TCierre        TipoComprobante = "cierre"        // cancelación de resultados
        TContrapartida TipoComprobante = "contrapartida" // reversión de un registrado
        TApertura      TipoComprobante = "apertura"      // inicio del ejercicio
        TAjuste        TipoComprobante = "ajuste"        // corrección de gestión
)

// EstadoComprobante es el ciclo de vida del asiento (solo anexión, ADR-004).
type EstadoComprobante string

// Ciclo de vida del comprobante (solo anexión, ADR-004).
const (
        EBorrador      EstadoComprobante = "borrador"      // sin correlativo ni sello
        ERegistrado    EstadoComprobante = "registrado"    // sellado e inmutable
        EContrapartido EstadoComprobante = "contrapartido" // revertido por contrapartida
)

// MovimientoEntrada — lo que llega por la API antes de convertir tasas.
type MovimientoEntrada struct {
        Cuenta  string `json:"cuenta"`
        Tercero string `json:"tercero"`
        Centro  string `json:"centro"`
        Moneda  string `json:"moneda"`
        Debito  string `json:"debito"`
        Credito string `json:"credito"`
}

// Movimiento — línea congelada del libro. Importes en centavos.
type Movimiento struct {
        ID            string
        ComprobanteID string
        Linea         int
        Cuenta        string
        Tercero       string
        Centro        string
        Moneda        Moneda
        Debito        int64 // centavos en moneda original
        Credito       int64 // centavos en moneda original
        Tasa          int64 // centavos CUP por unidad; 100 (=1.00) si CUP
        DebitoCUP     int64 // centavos CUP
        CreditoCUP    int64 // centavos CUP
}

// ConvencionTasaCUP es la tasa del CUP consigo mismo: 1.00 = 100 centavos.
const ConvencionTasaCUP int64 = 100

// Comprobante es la raíz del agregado contable (D4 §3.1).
type Comprobante struct {
        ID               string
        EmpresaID        string
        Tipo             TipoComprobante
        NumeroSecuencial int
        Fecha            string // ISO yyyy-mm-dd
        PeriodoID        string
        EjercicioID      string
        Estado           EstadoComprobante
        ContraparteDe    string // solo contrapartidas (RN-02)
        Descripcion      string
        Moneda           Moneda // moneda de referencia del comprobante
        UsuarioID        string
        Sello            string
        CreadoEn         string
        Movimientos      []Movimiento
}

// Etiqueta legible: "CB-2026-0451", correlativo por tipo y ejercicio.
func (c *Comprobante) Etiqueta(anio int) string {
        prefijo := map[TipoComprobante]string{
                TOperaciones: "CB", TCierre: "CI", TContrapartida: "CT", TApertura: "AP", TAjuste: "AJ",
        }[c.Tipo]
        return fmt.Sprintf("%s-%d-%04d", prefijo, anio, c.NumeroSecuencial)
}

// ---------------------------------------------------------------------------
// Errores de invariante: identificador canónico + mensaje exacto (D4-5).
// El 422 de la API devuelve este código; la especificación BDD lo usa igual.
// ---------------------------------------------------------------------------

// ErrorInvariante lleva el código INV-* canónico y su mensaje exacto (D4-5).
type ErrorInvariante struct {
        Codigo   string // INV-CUADRE, INV-PERIODO, ...
        Mensaje  string
        Detalles map[string]any
}

func (e *ErrorInvariante) Error() string { return e.Mensaje }

// ErrCuadre construye el error INV-CUADRE con débitos y créditos.
func ErrCuadre(d, c int64) *ErrorInvariante {
        return &ErrorInvariante{Codigo: "INV-CUADRE",
                Mensaje: fmt.Sprintf("INV-CUADRE: la suma de débitos (%s) no iguala la suma de créditos (%s)",
                        TextoDesdeCentavos(d), TextoDesdeCentavos(c))}
}

// ErrPeriodo construye el error INV-PERIODO.
func ErrPeriodo() *ErrorInvariante {
        return &ErrorInvariante{Codigo: "INV-PERIODO", Mensaje: "INV-PERIODO: el período está cerrado"}
}

// ErrCuenta — errorPermiso — errCuenta construye el error INV-CUENTA.
func ErrCuenta(codigo string) *ErrorInvariante {
        return &ErrorInvariante{Codigo: "INV-CUENTA",
                Mensaje: fmt.Sprintf("INV-CUENTA: la cuenta %s no es imputable o no está vigente", codigo)}
}

// ErrTasa construye el error INV-TASA.
func ErrTasa(moneda, fecha string) *ErrorInvariante {
        return &ErrorInvariante{Codigo: "INV-TASA",
                Mensaje: fmt.Sprintf("INV-TASA: no existe tasa vigente para %s a la fecha %s", moneda, fecha)}
}

// ErrCentro construye el error INV-CENTRO.
func ErrCentro(codigo string) *ErrorInvariante {
        return &ErrorInvariante{Codigo: "INV-CENTRO",
                Mensaje: fmt.Sprintf("INV-CENTRO: la cuenta %s exige centro de costo", codigo)}
}

// ErrInmut construye el error INV-INMUT (libro de solo anexión).
func ErrInmut() *ErrorInvariante {
        return &ErrorInvariante{Codigo: "INV-INMUT",
                Mensaje: "El libro contable es de solo anexión; use una contrapartida"}
}

// ErrMinimo construye el error INV-MINIMO.
func ErrMinimo() *ErrorInvariante {
        return &ErrorInvariante{Codigo: "INV-MINIMO",
                Mensaje: "INV-MINIMO: el comprobante requiere al menos 2 movimientos"}
}

// ErrorPermiso — autorización (feature seguridad.feature).
type ErrorPermiso struct{ Mensaje string }

func (e *ErrorPermiso) Error() string { return e.Mensaje }

// ---------------------------------------------------------------------------
// Sello del comprobante: SHA-256 sobre representación canónica (D4-4).
// ---------------------------------------------------------------------------

// CalcularSello sella el comprobante sobre su representación canónica.
func (c *Comprobante) CalcularSello() string {
        var sb strings.Builder
        fmt.Fprintf(&sb, "%s|%d|%s|%s", c.Tipo, c.NumeroSecuencial, c.Fecha, c.UsuarioID)
        for _, m := range c.Movimientos {
                fmt.Fprintf(&sb, ";%s,%s,%s,%s,%d,%d,%d,%d,%d", m.Cuenta, m.Tercero, m.Centro,
                        m.Moneda, m.Debito, m.Credito, m.Tasa, m.DebitoCUP, m.CreditoCUP)
        }
        return HashSHA256(sb.String())
}

// ---------------------------------------------------------------------------
// Bitácora encadenada (RN-13): hash_actual = SHA256(entrada|hash_previo|contenido).
// ---------------------------------------------------------------------------

// EntradaBitacora es un eslabón de la cadena de auditoría (RN-13).
type EntradaBitacora struct {
        Entrada    int    `json:"entrada"`
        Momento    string `json:"momento"`
        UsuarioID  string `json:"usuario"`
        Accion     string `json:"accion"`
        Agregado   string `json:"agregado"`
        AgregadoID string `json:"agregado_id"`
        Detalle    string `json:"detalle"`
        HashPrevio string `json:"hash_previo"`
        HashActual string `json:"hash_actual"`
}

// ErrBitacoraVacia indica que la cadena aún no tiene entradas: la siguiente
// escritura será el eslabón 1 (los adaptadores lo devuelven, los servicios
// lo tratan como "sin previo").
var ErrBitacoraVacia = errors.New("bitácora vacía: esta será la primera entrada")

// HashGenesis es el hash previo de la primera entrada de la bitácora.
const HashGenesis = "0000000000000000000000000000000000000000000000000000000000000000"

// SellarEntrada encadena la entrada con la anterior (hash_previo).
// El número de entrada se deriva del anterior ANTES de sellar, para que el
// hash cubra también la secuencia (la verificación la recomputa igual).
func SellarEntrada(prev *EntradaBitacora, momento, usuario, accion, agregado, agregadoID, detalle string) EntradaBitacora {
        previo := HashGenesis
        e := EntradaBitacora{
                Momento: momento, UsuarioID: usuario, Accion: accion,
                Agregado: agregado, AgregadoID: agregadoID, Detalle: detalle, HashPrevio: previo,
        }
        if prev != nil {
                previo = prev.HashActual
                e.Entrada = prev.Entrada + 1
        } else {
                e.Entrada = 1
        }
        e.HashPrevio = previo
        e.HashActual = HashSHA256(fmt.Sprintf("%d|%s|%s|%s|%s|%s|%s", e.Entrada, previo, usuario, accion, agregado, agregadoID, detalle))
        return e
}

// VerificarCadena — recorre las entradas; devuelve (íntegra, primera rota).
func VerificarCadena(entradas []EntradaBitacora) (bool, int) {
        previo := HashGenesis
        for _, e := range entradas {
                if e.HashPrevio != previo || e.HashActual != HashSHA256(
                        fmt.Sprintf("%d|%s|%s|%s|%s|%s|%s", e.Entrada, e.HashPrevio, e.UsuarioID, e.Accion, e.Agregado, e.AgregadoID, e.Detalle)) {
                        return false, e.Entrada
                }
                previo = e.HashActual
        }
        return true, 0
}

// ---------------------------------------------------------------------------
// Cuenta — facturación y tesorería (facturacion.feature · RF-010, RF-012, RN-05, RN-13).
// La factura es el documento comercial; el comprobante sigue siendo la única
// verdad contable: toda factura/cobro genera su asiento automático según el
// mapa contable y nunca escribe en el libro por su cuenta.
// ---------------------------------------------------------------------------

// TipoFactura — type forma parte del contrato del paquete (ver D4).
type TipoFactura string

// Tipos de documento comercial.
const (
        FVenta  TipoFactura = "venta"  // factura a cliente
        FCompra TipoFactura = "compra" // factura de proveedor
)

// EstadoFactura es el ciclo de vida del documento comercial.
type EstadoFactura string

// Ciclo de vida de la factura (facturacion.feature).
const (
        FEEmitida EstadoFactura = "emitida" // pendiente de cobro/pago íntegro
        FEParcial EstadoFactura = "parcial" // cobro/pago parcial registrado
        FECobrada EstadoFactura = "cobrada" // venta saldada
        FEPagada  EstadoFactura = "pagada"  // compra saldada
        FEAnulada EstadoFactura = "anulada" // corregida por contrapartida
)

// MedioCobro — cuentas de tesorería donde entra/sale el efectivo.
type MedioCobro string

// Medios de tesorería y su cuenta del mapa contable (D4 §3.4).
const (
        MCajaCUP  MedioCobro = "caja_cup"  // efectivo CUP (11100000)
        MCajaUSD  MedioCobro = "caja_usd"  // efectivo USD (11200000)
        MBancoCUP MedioCobro = "banco_cup" // cuenta BPA en CUP (11500000)
        MBancoMLC MedioCobro = "banco_mlc" // cuenta BPA en MLC (11600000)
)

// Cuenta — mapa contable de medios de tesorería (D4 §3.4).
func (m MedioCobro) Cuenta() string {
        switch m {
        case MCajaCUP:
                return "11100000"
        case MCajaUSD:
                return "11200000"
        case MBancoCUP:
                return "11500000"
        case MBancoMLC:
                return "11600000"
        }
        return ""
}

// MedioValido dice si el código corresponde a un medio de tesorería.
func MedioValido(m string) bool {
        return MedioCobro(m).Cuenta() != ""
}

// MonedaDeMedio — moneda en la que trabaja cada medio de tesorería (D4 §3.4):
// la venta al contado exige que el medio coincida con la moneda de la factura.
func MonedaDeMedio(m MedioCobro) Moneda {
        switch m {
        case MCajaCUP, MBancoCUP:
                return CUP
        case MCajaUSD:
                return USD
        case MBancoMLC:
                return MLC
        }
        return ""
}

// Etiqueta ejecuta el caso de uso del servicio.
func (m MedioCobro) Etiqueta() string {
        switch m {
        case MCajaCUP:
                return "Caja CUP"
        case MCajaUSD:
                return "Caja USD"
        case MBancoCUP:
                return "Banco BPA CUP"
        case MBancoMLC:
                return "Banco BPA MLC"
        }
        return string(m)
}

// CuentaCxCPorMoneda — cuentaCxC: clientes nacionales (CUP) o por ventas en divisas.
func CuentaCxCPorMoneda(m Moneda) string {
        if m == CUP {
                return "11301000"
        }
        return "11302000"
}

// CuentaCxPPorMoneda — proveedores nacionales o en divisas.
func CuentaCxPPorMoneda(m Moneda) string {
        if m == CUP {
                return "41100000"
        }
        return "41200000"
}

// Factura — documento comercial con serie autorizada y numeración consecutiva.
type Factura struct {
        ID            string        `json:"id"`
        EmpresaID     string        `json:"empresa_id"`
        Tipo          TipoFactura   `json:"tipo"`
        Serie         string        `json:"serie"`  // "A01-2026" (venta) / "C01-2026" (compra)
        Numero        int           `json:"numero"` // consecutivo dentro de la serie, sin huecos (RN-05)
        Tercero       string        `json:"tercero"`
        Fecha         string        `json:"fecha"` // ISO
        Vence         string        `json:"vence"` // fecha de vencimiento del crédito
        Moneda        Moneda        `json:"moneda"`
        Condicion     string        `json:"condicion"` // "credito" | "contado"
        Estado        EstadoFactura `json:"estado"`
        Total         int64         `json:"total"`          // centavos en moneda original
        TotalCUP      int64         `json:"total_cup"`      // centavos CUP (tasa congelada al emitir)
        ComprobanteID string        `json:"comprobante_id"` // asiento automático vinculado
        Descripcion   string        `json:"descripcion"`
        UsuarioID     string        `json:"usuario_id"`
        CreadoEn      string        `json:"creado_en"`
}

// Etiqueta — "A01-2026-0001" — el formato de la feature facturacion.feature.
func (f *Factura) Etiqueta() string {
        return fmt.Sprintf("%s-%04d", f.Serie, f.Numero)
}

// FacturaLinea — detalle por producto/servicio.
type FacturaLinea struct {
        ID          string `json:"id"`
        FacturaID   string `json:"factura_id"`
        Linea       int    `json:"linea"`
        Producto    string `json:"producto"`
        Descripcion string `json:"descripcion"`
        Cantidad    int64  `json:"cantidad"` // unidades
        Precio      int64  `json:"precio"`   // centavos por unidad, moneda de la factura
        Importe     int64  `json:"importe"`  // Cantidad × Precio
}

// Cobro — movimiento de tesorería sobre una factura (cobro a cliente o pago a
// proveedor según el tipo de la factura). Genera asiento automático.
type Cobro struct {
        ID            string     `json:"id"`
        FacturaID     string     `json:"factura_id"`
        Fecha         string     `json:"fecha"`
        Importe       int64      `json:"importe"` // centavos en moneda de la factura
        Moneda        Moneda     `json:"moneda"`
        Medio         MedioCobro `json:"medio"`
        Tasa          int64      `json:"tasa"` // congelada al cobrar
        ImporteCUP    int64      `json:"importe_cup"`
        ComprobanteID string     `json:"comprobante_id"`
        UsuarioID     string     `json:"usuario_id"`
        CreadoEn      string     `json:"creado_en"`
}

// AdmiteMovimiento — estados cobrables: admiten cobro/pago parcial.
func (e EstadoFactura) AdmiteMovimiento() bool {
        return e == FEEmitida || e == FEParcial
}

// Errores canónicos del módulo (mismo estilo INV-* de D4-5).

// ErrSerie construye el error INV-SERIE.
func ErrSerie(serie string) *ErrorInvariante {
        return &ErrorInvariante{Codigo: "INV-SERIE",
                Mensaje: fmt.Sprintf("INV-SERIE: la serie %s no existe o no está activa para este tipo de factura", serie)}
}

// ErrFacturaLinea — bandaAntiguedad — errFacturaLinea construye el error INV-FACTURA con detalle.
func ErrFacturaLinea(detalle string) *ErrorInvariante {
        return &ErrorInvariante{Codigo: "INV-FACTURA",
                Mensaje: "INV-FACTURA: " + detalle}
}

// ErrFacturaEstado construye el error INV-FACTURA por estado.
func ErrFacturaEstado(estado EstadoFactura, accion string) *ErrorInvariante {
        return &ErrorInvariante{Codigo: "INV-FACTURA",
                Mensaje: fmt.Sprintf("INV-FACTURA: la factura está %s y no admite %s", estado, accion)}
}

// ErrCobroExcesivo construye el error INV-COBRO con saldo e importe.
func ErrCobroExcesivo(saldo, importe int64, moneda Moneda) *ErrorInvariante {
        return &ErrorInvariante{Codigo: "INV-COBRO",
                Mensaje: fmt.Sprintf("INV-COBRO: el cobro (%s) excede el saldo pendiente (%s %s)",
                        TextoDesdeCentavos(importe), TextoDesdeCentavos(saldo), moneda),
                Detalles: map[string]any{"saldo": TextoDesdeCentavos(saldo), "importe": TextoDesdeCentavos(importe)}}
}

// ErrTerceroFactura construye el error INV-FACTURA por tipo de tercero.
func ErrTerceroFactura(codigo, tipoEsperado string) *ErrorInvariante {
        return &ErrorInvariante{Codigo: "INV-FACTURA",
                Mensaje: fmt.Sprintf("INV-FACTURA: el tercero %s no es del tipo %s", codigo, tipoEsperado)}
}

// DiasEntre — diferencia en días entre dos fechas ISO (hasta - desde).
func DiasEntre(desde, hasta string) int {
        a, err1 := time.Parse("2006-01-02", desde)
        b, err2 := time.Parse("2006-01-02", hasta)
        if err1 != nil || err2 != nil {
                return 0
        }
        return int(b.Sub(a).Hours() / 24)
}

// SumarDias — fecha ISO + n días (para el vencimiento del crédito).
func SumarDias(fecha string, n int) string {
        t, err := time.Parse("2006-01-02", fecha)
        if err != nil {
                return fecha
        }
        return t.AddDate(0, 0, n).Format("2006-01-02")
}

// BandaAntiguedad — clasificación de saldos por días (facturacion.feature:
// una factura de 45 días cae en "31-60").
func BandaAntiguedad(dias int) string {
        switch {
        case dias <= 30:
                return "0-30"
        case dias <= 60:
                return "31-60"
        case dias <= 90:
                return "61-90"
        default:
                return "+90"
        }
}

// ---------------------------------------------------------------------------
// Eventos de dominio (D4 Tabla D4-11) para el outbox (ADR-005).
// ---------------------------------------------------------------------------

// EventoDominio alimenta el outbox de sincronización (D4 Tabla D4-11).
type EventoDominio struct {
        ID       string
        Agregado string
        Evento   string
        Payload  string // JSON
}
