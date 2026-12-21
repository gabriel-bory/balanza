// Facturación y tesorería (facturacion.feature · RF-010, RF-012, RN-05, RN-13).
//
// Toda factura nace con su asiento automático vinculado (CxC/CxP o medio al
// contado), numeración consecutiva por serie autorizada y cobros que generan
// el comprobante de tesorería. La cartera se verifica contra el submayor.
package servicios

import (
	"context"
	"fmt"
	"strings"

	"balanza/internal/nucleo/dominio"
	"balanza/internal/nucleo/puertos"
)

// FacturaEntrada — emisión de factura de venta o compra.
type FacturaEntrada struct {
	Tipo        string                `json:"tipo"` // venta | compra
	Tercero     string                `json:"tercero"`
	Fecha       string                `json:"fecha"`
	Moneda      string                `json:"moneda"`
	Condicion   string                `json:"condicion"` // credito (defecto) | contado
	Medio       string                `json:"medio"`     // medio de cobro/pago (contado)
	Descripcion string                `json:"descripcion"`
	Usuario     string                `json:"usuario"`
	Lineas      []LineaFacturaEntrada `json:"lineas"`
}

// LineaFacturaEntrada — producto, cantidad y precio opcional (negociado).
type LineaFacturaEntrada struct {
	Producto string `json:"producto"`
	Cantidad int64  `json:"cantidad"`
	Precio   string `json:"precio"` // vacío = precio de catálogo
}

// CobroEntrada — cobro a cliente o pago a proveedor.
type CobroEntrada struct {
	Fecha   string `json:"fecha"`
	Importe string `json:"importe"`
	Medio   string `json:"medio"`
	Usuario string `json:"usuario"`
}

// LineaPrevista — línea del asiento automático previsto (Nielsen 5).
type LineaPrevista struct {
	Cuenta  string `json:"cuenta"`
	Nombre  string `json:"nombre"`
	Debito  string `json:"debito"`
	Credito string `json:"credito"`
}

// AnalisisFactura — validación en vivo: líneas, asiento previsto y total.
type AnalisisFactura struct {
	Cuadrado bool            `json:"cuadrado"`
	Lineas   []LineaPrevista `json:"lineas"`
	Asiento  []LineaPrevista `json:"asiento"`
	Total    string          `json:"total"`
	TotalCUP string          `json:"total_cup"`
	Error    string          `json:"error"`
}

// FlujoCajaVista — flujo de efectivo mensual con saldo de apertura.
type FlujoCajaVista struct {
	SaldoInicial int64                  `json:"saldo_inicial"`
	Filas        []puertos.FilaFlujoMes `json:"filas"`
}

// Facturacion — servicio del ciclo comercial.
type Facturacion struct {
	almacen  puertos.Almacen
	registro *Registro
}

// NuevaFacturacion — construye el servicio sobre el almacén y el registro.
func NuevaFacturacion(a puertos.Almacen, reg *Registro) *Facturacion {
	return &Facturacion{almacen: a, registro: reg}
}

// serieDe — serie autorizada por tipo y año de la fecha.
func serieDe(tipo string, anio int) string {
	if tipo == "compra" {
		return fmt.Sprintf("C01-%d", anio)
	}
	return fmt.Sprintf("A01-%d", anio)
}

// productoPorCodigo — busca en el catálogo comercial.
func (s *Facturacion) productoPorCodigo(ctx context.Context, codigo string) (puertos.Producto, error) {
	ps, err := s.almacen.Productos(ctx)
	if err != nil {
		return puertos.Producto{}, err
	}
	for _, p := range ps {
		if p.Codigo == codigo {
			return p, nil
		}
	}
	return puertos.Producto{}, fmt.Errorf("producto %s fuera de catálogo", codigo)
}

// preparar — validación completa compartida por Emitir y Validar: tercero del
// tipo correcto, líneas, totales y asiento previsto. Sin persistir nada.
func (s *Facturacion) preparar(ctx context.Context, e FacturaEntrada) (*dominio.Factura, []dominio.FacturaLinea, *AnalisisFactura, error) {
	ana := &AnalisisFactura{Lineas: []LineaPrevista{}, Asiento: []LineaPrevista{}}
	if e.Tipo != "venta" && e.Tipo != "compra" {
		return nil, nil, ana, &ErrorPeticion{Mensaje: "tipo inválido: venta | compra"}
	}
	if !fechaValida(e.Fecha) {
		return nil, nil, ana, &ErrorPeticion{Mensaje: "fecha inválida " + e.Fecha + " (use AAAA-MM-DD)"}
	}
	if !dominio.MonedaValida(e.Moneda) {
		return nil, nil, ana, &ErrorPeticion{Mensaje: "moneda inválida: " + e.Moneda}
	}
	condicion := e.Condicion
	if condicion == "" {
		condicion = "credito"
	}
	if condicion != "credito" && condicion != "contado" {
		return nil, nil, ana, &ErrorPeticion{Mensaje: "condición inválida: credito | contado"}
	}
	empresaID, _, _ := s.almacen.EmpresaActual(ctx)
	if empresaID == "" {
		return nil, nil, ana, &ErrorEstado{Mensaje: "no hay empresa activa: no se puede facturar"}
	}
	medio := dominio.MedioCobro(e.Medio)
	if condicion == "contado" && !dominio.MedioValido(string(medio)) {
		return nil, nil, ana, &ErrorPeticion{Mensaje: "la venta al contado exige un medio de tesorería válido"}
	}
	if condicion == "contado" && dominio.MonedaDeMedio(medio) != dominio.Moneda(e.Moneda) {
		return nil, nil, ana, dominio.ErrFacturaLinea(
			fmt.Sprintf("el medio %s trabaja en %s y la factura está en %s", e.Medio, dominio.MonedaDeMedio(medio), e.Moneda))
	}

	// Tercero del tipo que exige la factura (INV-FACTURA).
	tipoEsperado := "cliente"
	if e.Tipo == "compra" {
		tipoEsperado = "proveedor"
	}
	tercero, err := s.almacen.Terceros(ctx)
	var ter dominio.Tercero
	encontrado := false
	if err == nil {
		for _, t := range tercero {
			if t.Codigo == e.Tercero {
				ter, encontrado = t, true
				break
			}
		}
	}
	if !encontrado {
		return nil, nil, ana, &ErrorPeticion{Mensaje: "tercero desconocido: " + e.Tercero}
	}
	if ter.Tipo != tipoEsperado {
		return nil, nil, ana, dominio.ErrTerceroFactura(e.Tercero, tipoEsperado)
	}

	// Líneas: producto de catálogo, cantidad positiva, precio (catálogo o
	// negociado). El importe vive en la moneda de la factura.
	if len(e.Lineas) == 0 {
		return nil, nil, ana, dominio.ErrFacturaLinea("la factura necesita al menos una línea")
	}
	var lineas []dominio.FacturaLinea
	var total int64
	for i, le := range e.Lineas {
		p, err := s.productoPorCodigo(ctx, le.Producto)
		if err != nil {
			return nil, nil, ana, dominio.ErrFacturaLinea(fmt.Sprintf("línea %d: %v", i+1, err))
		}
		if le.Cantidad <= 0 {
			return nil, nil, ana, dominio.ErrFacturaLinea(
				fmt.Sprintf("línea %d (%s): la cantidad debe ser mayor que cero", i+1, le.Producto))
		}
		precio := p.Precio
		if strings.TrimSpace(le.Precio) != "" {
			precio, err = dominio.CentavosDesdeTexto(le.Precio)
			if err != nil || precio <= 0 {
				return nil, nil, ana, dominio.ErrFacturaLinea(
					fmt.Sprintf("línea %d (%s): precio inválido %q", i+1, le.Producto, le.Precio))
			}
		}
		importe := le.Cantidad * precio
		total += importe
		lineas = append(lineas, dominio.FacturaLinea{
			ID: dominio.NuevoUUID(), Linea: i + 1, Producto: p.Codigo, Descripcion: p.Nombre,
			Cantidad: le.Cantidad, Precio: precio, Importe: importe,
		})
		ana.Lineas = append(ana.Lineas, LineaPrevista{Cuenta: p.Codigo, Nombre: p.Nombre,
			Debito: dominio.TextoDesdeCentavos(importe)})
	}
	if total <= 0 {
		return nil, nil, ana, dominio.ErrFacturaLinea("el total debe ser mayor que cero")
	}

	// Equivalente CUP a la tasa vigente de la fecha (congelada al emitir).
	tasa := dominio.ConvencionTasaCUP
	if e.Moneda != string(dominio.CUP) {
		t, err := s.almacen.TasaVigente(ctx, e.Moneda, e.Fecha)
		if err != nil {
			return nil, nil, ana, dominio.ErrTasa(e.Moneda, e.Fecha)
		}
		tasa = t.Tasa
	}
	totalCUP := dominio.ConvertirACUP(total, tasa)

	anio := anioDeFecha(e.Fecha)
	f := &dominio.Factura{
		ID: dominio.NuevoUUID(), EmpresaID: empresaID, Tipo: dominio.TipoFactura(e.Tipo), Serie: serieDe(e.Tipo, anio),
		Tercero: e.Tercero, Fecha: e.Fecha, Moneda: dominio.Moneda(e.Moneda),
		Condicion: condicion, Estado: dominio.FEEmitida, Total: total, TotalCUP: totalCUP,
		Descripcion: e.Descripcion, UsuarioID: e.Usuario, CreadoEn: ahora(),
		Vence: e.Fecha,
	}
	if condicion == "credito" {
		f.Vence = dominio.SumarDias(e.Fecha, 30)
	}
	for i := range lineas {
		lineas[i].FacturaID = f.ID
	}

	// Asiento previsto: CxC/CxP o medio al contado contra ingreso/inventario.
	movs := s.asientoDeFactura(f, lineas, medio)
	for _, m := range movs {
		nombre := m.Cuenta
		if c, err := s.almacen.CuentaPorCodigo(ctx, m.Cuenta); err == nil {
			nombre = c.Nombre
		}
		ana.Asiento = append(ana.Asiento, LineaPrevista{Cuenta: m.Cuenta, Nombre: nombre,
			Debito: m.Debito, Credito: m.Credito})
	}
	ana.Total = dominio.TextoDesdeCentavos(total)
	ana.TotalCUP = dominio.TextoDesdeCentavos(totalCUP)
	ana.Cuadrado = true
	return f, lineas, ana, nil
}

// asientoDeFactura — mapa contable del módulo: la contrapartida es la CxC/CxP
// del tercero (crédito) o el medio de tesorería (contado); el detalle agrupa
// los ingresos por producto (venta) o el inventario comprado (compra).
func (s *Facturacion) asientoDeFactura(f *dominio.Factura, lineas []dominio.FacturaLinea, medio dominio.MedioCobro) []dominio.MovimientoEntrada {
	totalTexto := dominio.TextoDesdeCentavos(f.Total)
	// Agrupación por cuenta del catálogo de productos.
	porCuenta := map[string]int64{}
	orden := []string{}
	productos := map[string]puertos.Producto{}
	if ps, err := s.almacen.Productos(context.Background()); err == nil {
		for _, p := range ps {
			productos[p.Codigo] = p
		}
	}
	for _, l := range lineas {
		cuenta := productos[l.Producto].CuentaIngreso
		if f.Tipo == "compra" {
			cuenta = productos[l.Producto].CuentaCompra
		}
		if _, ok := porCuenta[cuenta]; !ok {
			orden = append(orden, cuenta)
		}
		porCuenta[cuenta] += l.Importe
	}

	var movs []dominio.MovimientoEntrada
	if f.Tipo == "venta" {
		contrapartida := dominio.CuentaCxCPorMoneda(f.Moneda)
		if f.Condicion == "contado" {
			contrapartida = medio.Cuenta()
		}
		movs = append(movs, dominio.MovimientoEntrada{
			Cuenta: contrapartida, Tercero: f.Tercero, Moneda: string(f.Moneda), Debito: totalTexto})
		for _, cuenta := range orden {
			movs = append(movs, dominio.MovimientoEntrada{
				Cuenta: cuenta, Moneda: string(f.Moneda), Credito: dominio.TextoDesdeCentavos(porCuenta[cuenta])})
		}
		return movs
	}
	// Compra: inventario contra CxP del proveedor (o medio al contado).
	for _, cuenta := range orden {
		movs = append(movs, dominio.MovimientoEntrada{
			Cuenta: cuenta, Moneda: string(f.Moneda), Debito: dominio.TextoDesdeCentavos(porCuenta[cuenta])})
	}
	contrapartida := dominio.CuentaCxPPorMoneda(f.Moneda)
	if f.Condicion == "contado" {
		contrapartida = medio.Cuenta()
	}
	movs = append(movs, dominio.MovimientoEntrada{
		Cuenta: contrapartida, Tercero: f.Tercero, Moneda: string(f.Moneda), Credito: totalTexto})
	return movs
}

// Validar — análisis en vivo del asiento sin persistir (prevención, Nielsen 5).
func (s *Facturacion) Validar(ctx context.Context, e FacturaEntrada) (*AnalisisFactura, error) {
	_, _, ana, err := s.preparar(ctx, e)
	if err != nil {
		ana.Error = err.Error()
		ana.Cuadrado = false
		return ana, err
	}
	return ana, nil
}

// Emitir — valida, asigna numeración consecutiva de la serie, registra el
// asiento automático y persiste la factura con sus líneas. Todo atómico.
func (s *Facturacion) Emitir(ctx context.Context, e FacturaEntrada) (*dominio.Factura, *AnalisisFactura, error) {
	u, err := s.almacen.UsuarioPorNombre(ctx, e.Usuario)
	if err != nil {
		return nil, nil, &ErrorPeticion{Mensaje: "usuario desconocido: " + e.Usuario}
	}
	if u.SoloLectura() || !u.PuedeRegistrar() {
		s.registro.registrarDenegacion(ctx, e.Usuario, "emitir factura")
		return nil, nil, ErrorPermisoAPI(u.Rol)
	}
	f, lineas, ana, err := s.preparar(ctx, e)
	if err != nil {
		return nil, ana, err
	}
	// La serie debe estar autorizada y activa (INV-SERIE).
	serieActiva := false
	if series, errS := s.almacen.Series(ctx); errS == nil {
		for _, sr := range series {
			if sr.Codigo == f.Serie && sr.Tipo == e.Tipo && sr.Estado == "activa" {
				serieActiva = true
			}
		}
	}
	if !serieActiva {
		return nil, ana, dominio.ErrSerie(f.Serie)
	}

	cb, err := s.registro.PrepararParaServicio(ctx, ComprobanteEntrada{
		Tipo: string(dominio.TOperaciones), Fecha: f.Fecha, Moneda: string(f.Moneda), Usuario: e.Usuario,
		Descripcion: descripcionFactura(f, lineas),
		Movimientos: s.asientoDeFactura(f, lineas, dominio.MedioCobro(e.Medio)),
	})
	if err != nil {
		return nil, ana, err
	}

	err = s.almacen.Tx(ctx, func(tx puertos.AlmacenTx) error {
		n, err := tx.UltimoNumeroFactura(ctx, f.Serie)
		if err != nil {
			return err
		}
		f.Numero = n + 1
		f.ComprobanteID = cb.ID
		if err := s.registro.RegistrarEnTx(ctx, tx, cb); err != nil {
			return err
		}
		if err := tx.InsertarFactura(ctx, f, lineas); err != nil {
			return err
		}
		if f.Condicion == "contado" {
			// Al contado la factura nace saldada: su propio asiento ya
			// entró al medio de tesorería. El cobro queda enlazado a
			// ese mismo comprobante (la cartera no lo cuenta pendiente).
			if f.Tipo == "venta" {
				f.Estado = dominio.FECobrada
			} else {
				f.Estado = dominio.FEPagada
			}
			tasa := dominio.ConvencionTasaCUP
			if len(cb.Movimientos) > 0 {
				tasa = cb.Movimientos[0].Tasa
			}
			if err := tx.InsertarCobro(ctx, &dominio.Cobro{
				ID: dominio.NuevoUUID(), FacturaID: f.ID, Fecha: f.Fecha, Importe: f.Total,
				Moneda: f.Moneda, Medio: dominio.MedioCobro(e.Medio), Tasa: tasa,
				ImporteCUP: f.TotalCUP, ComprobanteID: cb.ID, UsuarioID: e.Usuario, CreadoEn: ahora(),
			}); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return nil, ana, err
	}
	return f, ana, nil
}

// descripcionFactura — texto del asiento: etiqueta, tercero y líneas.
func descripcionFactura(f *dominio.Factura, lineas []dominio.FacturaLinea) string {
	base := fmt.Sprintf("Factura %s · %s", f.Etiqueta(), f.Tercero)
	if f.Descripcion != "" {
		base += " · " + f.Descripcion
	}
	return base
}

// Cobrar — aplica cobro/pago a la factura con su comprobante de tesorería:
// D medio / C CxC (venta) o D CxP / C medio (compra). INV-COBRO protege el
// saldo; el medio debe trabajar en la moneda de la factura.
func (s *Facturacion) Cobrar(ctx context.Context, facturaID string, e CobroEntrada) (*dominio.Cobro, error) {
	u, err := s.almacen.UsuarioPorNombre(ctx, e.Usuario)
	if err != nil {
		return nil, &ErrorPeticion{Mensaje: "usuario desconocido: " + e.Usuario}
	}
	if u.SoloLectura() || !u.PuedeRegistrar() {
		s.registro.registrarDenegacion(ctx, e.Usuario, "registrar cobro")
		return nil, ErrorPermisoAPI(u.Rol)
	}
	f, _, cobrosPrevios, err := s.almacen.FacturaPorID(ctx, facturaID)
	if err != nil {
		return nil, &ErrorNoEncontrado{Mensaje: "factura no encontrada"}
	}
	if !dominio.EstadoFactura(f.Estado).AdmiteMovimiento() {
		return nil, dominio.ErrFacturaEstado(dominio.EstadoFactura(f.Estado), "cobros ni pagos")
	}
	if !fechaValida(e.Fecha) {
		return nil, &ErrorPeticion{Mensaje: "fecha inválida " + e.Fecha + " (use AAAA-MM-DD)"}
	}
	importe, err := dominio.CentavosDesdeTexto(e.Importe)
	if err != nil || importe <= 0 {
		return nil, &ErrorPeticion{Mensaje: "importe inválido: " + e.Importe}
	}
	if importe > f.Saldo {
		return nil, dominio.ErrCobroExcesivo(f.Saldo, importe, dominio.Moneda(f.Moneda))
	}
	medio := dominio.MedioCobro(e.Medio)
	if !dominio.MedioValido(string(medio)) {
		return nil, &ErrorPeticion{Mensaje: "medio de tesorería inválido: " + e.Medio}
	}
	if dominio.MonedaDeMedio(medio) != dominio.Moneda(f.Moneda) {
		return nil, dominio.ErrFacturaLinea(
			fmt.Sprintf("el medio %s trabaja en %s y la factura está en %s", e.Medio, dominio.MonedaDeMedio(medio), f.Moneda))
	}

	tasa := dominio.ConvencionTasaCUP
	if f.Moneda != string(dominio.CUP) {
		t, err := s.almacen.TasaVigente(ctx, f.Moneda, e.Fecha)
		if err != nil {
			return nil, dominio.ErrTasa(f.Moneda, e.Fecha)
		}
		tasa = t.Tasa
	}
	importeTexto := dominio.TextoDesdeCentavos(importe)
	cobro := &dominio.Cobro{
		ID: dominio.NuevoUUID(), FacturaID: f.ID, Fecha: e.Fecha, Importe: importe,
		Moneda: dominio.Moneda(f.Moneda), Medio: medio, Tasa: tasa,
		ImporteCUP: dominio.ConvertirACUP(importe, tasa), UsuarioID: e.Usuario, CreadoEn: ahora(),
	}

	// Asiento de tesorería según el sentido de la factura.
	var movs []dominio.MovimientoEntrada
	if f.Tipo == "venta" {
		movs = []dominio.MovimientoEntrada{
			{Cuenta: medio.Cuenta(), Moneda: f.Moneda, Debito: importeTexto},
			{Cuenta: dominio.CuentaCxCPorMoneda(dominio.Moneda(f.Moneda)), Tercero: f.Tercero, Moneda: f.Moneda, Credito: importeTexto},
		}
	} else {
		movs = []dominio.MovimientoEntrada{
			{Cuenta: dominio.CuentaCxPPorMoneda(dominio.Moneda(f.Moneda)), Tercero: f.Tercero, Moneda: f.Moneda, Debito: importeTexto},
			{Cuenta: medio.Cuenta(), Moneda: f.Moneda, Credito: importeTexto},
		}
	}
	descripcion := fmt.Sprintf("Cobro de %s · %s", f.Etiqueta, f.Tercero)
	if f.Tipo == "compra" {
		descripcion = fmt.Sprintf("Pago de %s · %s", f.Etiqueta, f.Tercero)
	}
	cb, err := s.registro.PrepararParaServicio(ctx, ComprobanteEntrada{
		Tipo: string(dominio.TOperaciones), Fecha: e.Fecha, Moneda: f.Moneda, Usuario: e.Usuario,
		Descripcion: descripcion, Movimientos: movs,
	})
	if err != nil {
		return nil, err
	}

	err = s.almacen.Tx(ctx, func(tx puertos.AlmacenTx) error {
		cobro.ComprobanteID = cb.ID
		if err := s.registro.RegistrarEnTx(ctx, tx, cb); err != nil {
			return err
		}
		if err := tx.InsertarCobro(ctx, cobro); err != nil {
			return err
		}
		// Estado resultante: pagada al saldar, parcial en caso contrario.
		cobrado := f.Cobrado + importe
		estado := dominio.FEParcial
		if cobrado >= f.Total {
			estado = dominio.FEPagada
		}
		return tx.ActualizarEstadoFactura(ctx, f.ID, estado)
	})
	if err != nil {
		return nil, err
	}
	_ = cobrosPrevios
	return cobro, nil
}

// Anular — contrapartida automática del asiento de la factura; el número
// consumido no se reutiliza (numeración con hueco auditable a propósito).
func (s *Facturacion) Anular(ctx context.Context, facturaID, motivo, usuario string) (*dominio.Comprobante, error) {
	u, err := s.almacen.UsuarioPorNombre(ctx, usuario)
	if err != nil {
		return nil, &ErrorPeticion{Mensaje: "usuario desconocido: " + usuario}
	}
	if u.SoloLectura() || !u.PuedeRegistrar() {
		s.registro.registrarDenegacion(ctx, usuario, "anular factura")
		return nil, ErrorPermisoAPI(u.Rol)
	}
	f, _, cobros, err := s.almacen.FacturaPorID(ctx, facturaID)
	if err != nil {
		return nil, &ErrorNoEncontrado{Mensaje: "factura no encontrada"}
	}
	if f.Estado == "anulada" {
		return nil, dominio.ErrFacturaEstado(dominio.FEAnulada, "anulación")
	}
	if len(cobros) > 0 {
		return nil, dominio.ErrFacturaLinea("la factura tiene cobros/pagos aplicados; anule primero los cobros")
	}
	orig, err := s.almacen.ComprobantePorID(ctx, f.ComprobanteID)
	if err != nil {
		return nil, &ErrorNoEncontrado{Mensaje: "asiento de la factura no encontrado"}
	}
	if orig.Estado != dominio.ERegistrado {
		return nil, &dominio.ErrorInvariante{Codigo: "INV-FACTURA",
			Mensaje: "INV-FACTURA: el asiento de la factura no admite contrapartida (estado " + string(orig.Estado) + ")"}
	}
	fecha := orig.Fecha
	if p, _, err := s.almacen.PeriodoPorFecha(ctx, fecha); err != nil || p.Estado != dominio.Abierto {
		fecha = ahora()[:10] // período cerrado: contrapartida en la fecha vigente abierta
	}
	e := ComprobanteEntrada{
		Tipo: string(dominio.TContrapartida), Fecha: fecha, Moneda: string(orig.Moneda),
		Usuario: usuario, ContraparteDe: orig.ID,
		Descripcion: fmt.Sprintf("Anulación de %s: %s", f.Etiqueta, motivo),
	}
	for _, m := range orig.Movimientos {
		e.Movimientos = append(e.Movimientos, dominio.MovimientoEntrada{
			Cuenta: m.Cuenta, Tercero: m.Tercero, Centro: m.Centro, Moneda: string(m.Moneda),
			Debito: dominio.TextoDesdeCentavos(m.Credito), Credito: dominio.TextoDesdeCentavos(m.Debito),
		})
	}
	cb, err := s.registro.PrepararParaServicio(ctx, e)
	if err != nil {
		return nil, err
	}
	err = s.almacen.Tx(ctx, func(tx puertos.AlmacenTx) error {
		if err := s.registro.RegistrarEnTx(ctx, tx, cb); err != nil {
			return err
		}
		if err := tx.ActualizarEstadoComprobante(ctx, orig.ID, dominio.EContrapartido); err != nil {
			return err
		}
		return tx.ActualizarEstadoFactura(ctx, f.ID, dominio.FEAnulada)
	})
	if err != nil {
		return nil, err
	}
	return cb, nil
}

// Antiguedad — cartera por tercero, moneda y bandas con cuadre contra el
// submayor (INV del feature: facturas ↔ submayor).
func (s *Facturacion) Antiguedad(ctx context.Context, hasta string) (*puertos.ResumenAntiguedad, error) {
	if hasta == "" {
		hasta = ahora()[:10]
	}
	res, err := s.almacen.AntiguedadSaldos(ctx, hasta)
	if err != nil {
		return nil, err
	}
	return &res, nil
}

// Tesoreria — posición de cada cuenta de efectivo por moneda.
func (s *Facturacion) Tesoreria(ctx context.Context) ([]puertos.PosicionTesoreria, error) {
	pos, err := s.almacen.Tesoreria(ctx)
	if err != nil {
		return nil, err
	}
	if pos == nil {
		pos = []puertos.PosicionTesoreria{}
	}
	return pos, nil
}

// FlujoCaja — entradas y salidas de tesorería mes a mes con el saldo de
// apertura del ejercicio; los meses sin movimiento van en cero (12 filas).
func (s *Facturacion) FlujoCaja(ctx context.Context, ejercicioID string) (*FlujoCajaVista, error) {
	filas, saldoInicial, err := s.almacen.FlujoPorMes(ctx, ejercicioID)
	if err != nil {
		return nil, err
	}
	porMes := map[int]puertos.FilaFlujoMes{}
	for _, f := range filas {
		porMes[f.Mes] = f
	}
	completas := make([]puertos.FilaFlujoMes, 12)
	acumulado := int64(0)
	for mes := 1; mes <= 12; mes++ {
		f := porMes[mes]
		f.Mes = mes
		acumulado += f.Neto
		f.Acumulado = acumulado
		completas[mes-1] = f
	}
	return &FlujoCajaVista{SaldoInicial: saldoInicial, Filas: completas}, nil
}
