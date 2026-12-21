// Pruebas BDD · facturacion.feature (RF-010, RF-012, RN-05, RN-13).
//
// Escenarios de la feature:
//  1. La numeración de facturas es consecutiva sin huecos.
//  2. Registrar un cobro parcial y su efecto en antigüedad.
//  3. Las cuentas por cobrar cuadran con el submayor (11301000).
//
// Más el ciclo compra/pago, la anulación y las invariantes del módulo.
package pruebas

import (
	"testing"

	"balanza/internal/nucleo/dominio"
	"balanza/internal/nucleo/puertos"
	"balanza/internal/nucleo/servicios"
)

// fechaCorte: la fecha de referencia de la demo (los 45 días del escenario
// de la feature se miden contra ella).
const fechaCorte = "2026-12-18"

// buscarFactura localiza una factura por fecha+tercero en el listado.
func buscarFactura(t *testing.T, a puertos.Almacen, fecha, tercero string) puertos.FilaFactura {
	t.Helper()
	fs, err := a.Facturas(ctx(), puertos.FiltroFacturas{Tercero: tercero})
	if err != nil {
		t.Fatalf("facturas: %v", err)
	}
	for _, f := range fs {
		if f.Fecha == fecha {
			return f
		}
	}
	t.Fatalf("factura del %s de %s no encontrada", fecha, tercero)
	return puertos.FilaFactura{}
}

// ─── Escenario: la numeración de facturas es consecutiva sin huecos ───
// (La feature emite A01-2026-0001..0003 sobre una base vacía; aquí la base
// trae el año sembrado, así que se emiten las tres siguientes al último
// correlativo usado y se exige que sean consecutivas exactas.)
func TestFacturacionNumeracionConsecutiva(t *testing.T) {
	a, _, _, _, _, _, _, fact, _, _, _, _ := preparar(t)
	fs, err := a.Facturas(ctx(), puertos.FiltroFacturas{Tipo: "venta"})
	if err != nil || len(fs) == 0 {
		t.Fatalf("facturas sembradas: %v (%d)", err, len(fs))
	}
	ultimo := 0
	for _, f := range fs {
		// La etiqueta termina en 4 dígitos: "A01-2026-0019".
		n := 0
		for _, c := range f.Etiqueta[len(f.Etiqueta)-4:] {
			n = n*10 + int(c-'0')
		}
		if n > ultimo {
			ultimo = n
		}
	}
	var etiquetas []string
	for i := 1; i <= 3; i++ {
		f, _, err := fact.Emitir(ctx(), servicios.FacturaEntrada{
			Tipo: "venta", Tercero: "C-0142", Fecha: "2026-12-16", Moneda: "CUP",
			Usuario: "dania",
			Lineas:  []servicios.LineaFacturaEntrada{{Producto: "MEN-01", Cantidad: 1}},
		})
		if err != nil {
			t.Fatalf("emitir #%d: %v", i, err)
		}
		etiquetas = append(etiquetas, f.Etiqueta())
	}
	want := []string{
		etiqueta(ultimo + 1), etiqueta(ultimo + 2), etiqueta(ultimo + 3),
	}
	for i, e := range etiquetas {
		if e != want[i] {
			t.Fatalf("numeración con huecos: got %v, want %v", etiquetas, want)
		}
	}
}

func etiqueta(n int) string {
	d := ""
	switch {
	case n < 10:
		d = "000"
	case n < 100:
		d = "00"
	case n < 1000:
		d = "0"
	}
	return "A01-2026-" + d + itoa(n)
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	var s []byte
	for n > 0 {
		s = append([]byte{byte('0' + n%10)}, s...)
		n /= 10
	}
	return string(s)
}

// ─── Escenario: cobro parcial y su efecto en antigüedad ───
// Dada una factura por 5000.00 CUP emitida hace 45 días con cobro parcial
// de 3000.00: saldo 2000.00 en la banda "31-60" (sembrada en nov 3) y el
// cobro genera comprobante automático.
func TestFacturacionCobroParcialYAntiguedad(t *testing.T) {
	a, _, _, _, _, _, _, fact, _, _, _, _ := preparar(t)
	f := buscarFactura(t, a, "2026-11-03", "C-0142")
	if f.Total != 500000 {
		t.Fatalf("total de la factura de nov 3: %d (se esperaban 5000.00)", f.Total)
	}
	if f.Saldo != 200000 {
		t.Fatalf("saldo: %d (se esperaban 2000.00 tras el cobro parcial de 3000.00)", f.Saldo)
	}
	if f.Estado != "parcial" {
		t.Fatalf("estado: %s (se esperaba parcial)", f.Estado)
	}
	if f.Banda != "31-60" {
		t.Fatalf("banda de antigüedad: %s (45 días ⇒ 31-60)", f.Banda)
	}
	// La banda también sale del reporte con fecha de corte explícita.
	res, err := fact.Antiguedad(ctx(), fechaCorte)
	if err != nil {
		t.Fatalf("antigüedad: %v", err)
	}
	encontrado := false
	for _, fila := range res.Filas {
		if fila.Tercero == "C-0142" && fila.Moneda == "CUP" && fila.B31 == 200000 {
			encontrado = true
		}
	}
	if !encontrado {
		t.Fatalf("el reporte no clasifica 2000.00 CUP de C-0142 en la banda 31-60: %+v", res.Filas)
	}
	// Un cobro adicional en diciembre baja el saldo y genera comprobante.
	antes := f.Saldo
	cobro, err := fact.Cobrar(ctx(), f.ID, servicios.CobroEntrada{
		Fecha: "2026-12-16", Importe: "1000.00", Medio: "banco_cup", Usuario: "dania"})
	if err != nil {
		t.Fatalf("cobro adicional: %v", err)
	}
	if _, err := a.ComprobantePorID(ctx(), cobro.ComprobanteID); err != nil {
		t.Fatalf("el cobro no generó comprobante contable: %v", err)
	}
	despues := buscarFactura(t, a, "2026-11-03", "C-0142")
	if despues.Saldo != antes-100000 {
		t.Fatalf("saldo tras el cobro: %d (se esperaba %d)", despues.Saldo, antes-100000)
	}
}

// ─── Escenario: las cuentas por cobrar cuadran con el submayor ───
func TestFacturacionCxCuadraConSubmayor(t *testing.T) {
	_, _, _, _, _, _, _, fact, _, _, _, _ := preparar(t)
	res, err := fact.Antiguedad(ctx(), fechaCorte)
	if err != nil {
		t.Fatalf("antigüedad: %v", err)
	}
	if len(res.Cuadres) == 0 {
		t.Fatal("sin cuadres contra el submayor")
	}
	for _, c := range res.Cuadres {
		if !c.Cuadra {
			t.Fatalf("cuenta %s (%s): facturas %d ≠ submayor %d",
				c.Cuenta, c.Moneda, c.Facturas, c.Submayor)
		}
	}
}

// ─── Ciclo compra → pago y cuentas por pagar ───
func TestFacturacionCompraPagoYCxP(t *testing.T) {
	a, _, _, _, _, _, _, fact, _, _, _, _ := preparar(t)
	// La factura de arrastre C01-2026-0001 quedó parcial tras el pago de
	// diciembre: 25000.00 − 15000.00 = 10000.00.
	fs, err := a.Facturas(ctx(), puertos.FiltroFacturas{Tipo: "compra", Tercero: "P-0071"})
	if err != nil {
		t.Fatalf("compras: %v", err)
	}
	var arrastre *puertos.FilaFactura
	for i := range fs {
		if fs[i].Fecha == "2026-01-02" {
			arrastre = &fs[i]
		}
	}
	if arrastre == nil {
		t.Fatal("factura de arrastre no encontrada")
	}
	if arrastre.Saldo != 1000000 {
		t.Fatalf("saldo del arrastre: %d (se esperaban 10000.00)", arrastre.Saldo)
	}
	// Pago final: la factura queda pagada; queda además la compra de
	// utensilios (P-0031, 850.00) que también se paga. Con ambas saldadas,
	// el submayor de proveedores nacionales en CUP queda en cero.
	if _, err := fact.Cobrar(ctx(), arrastre.ID, servicios.CobroEntrada{
		Fecha: "2026-12-17", Importe: "10000.00", Medio: "banco_cup", Usuario: "ernesto"}); err != nil {
		t.Fatalf("pago final: %v", err)
	}
	utensilios := buscarFactura(t, a, "2026-12-09", "P-0031")
	if _, err := fact.Cobrar(ctx(), utensilios.ID, servicios.CobroEntrada{
		Fecha: "2026-12-17", Importe: "850.00", Medio: "banco_cup", Usuario: "ernesto"}); err != nil {
		t.Fatalf("pago utensilios: %v", err)
	}
	res, err := fact.Antiguedad(ctx(), fechaCorte)
	if err != nil {
		t.Fatalf("antigüedad: %v", err)
	}
	for _, c := range res.Cuadres {
		if c.Cuenta == "41100000" && c.Moneda == "CUP" {
			if c.Facturas != 0 || !c.Cuadra {
				t.Fatalf("CxP CUP tras pagar todo: %+v", c)
			}
		}
	}
}

// ─── Invariantes del módulo ───
func TestFacturacionInvariantes(t *testing.T) {
	a, _, _, _, _, _, _, fact, _, _, _, _ := preparar(t)

	// INV-COBRO: cobro mayor que el saldo.
	f := buscarFactura(t, a, "2026-12-05", "C-0142") // saldo 3650.00
	_, err := fact.Cobrar(ctx(), f.ID, servicios.CobroEntrada{
		Fecha: "2026-12-16", Importe: "9999.00", Medio: "banco_cup", Usuario: "dania"})
	esInv(t, err, "INV-COBRO", "excede el saldo pendiente")

	// INV-FACTURA: medio en moneda distinta a la de la factura.
	fUSD := buscarFactura(t, a, "2026-12-12", "C-0157") // USD, saldo 260.00
	_, err = fact.Cobrar(ctx(), fUSD.ID, servicios.CobroEntrada{
		Fecha: "2026-12-16", Importe: "100.00", Medio: "banco_cup", Usuario: "dania"})
	esInv(t, err, "INV-FACTURA", "trabaja en")

	// INV-FACTURA: tercero proveedor en una venta.
	_, _, err = fact.Emitir(ctx(), servicios.FacturaEntrada{
		Tipo: "venta", Tercero: "P-0071", Fecha: "2026-12-16", Moneda: "CUP", Usuario: "dania",
		Lineas: []servicios.LineaFacturaEntrada{{Producto: "MEN-01", Cantidad: 1}}})
	esInv(t, err, "INV-FACTURA", "no es del tipo cliente")

	// INV-FACTURA: línea sin cantidad.
	_, _, err = fact.Emitir(ctx(), servicios.FacturaEntrada{
		Tipo: "venta", Tercero: "C-0142", Fecha: "2026-12-16", Moneda: "CUP", Usuario: "dania",
		Lineas: []servicios.LineaFacturaEntrada{{Producto: "MEN-01", Cantidad: 0}}})
	esInv(t, err, "INV-FACTURA", "cantidad")

	// INV-PERIODO: la factura hereda el control de períodos del comprobante.
	_, _, err = fact.Emitir(ctx(), servicios.FacturaEntrada{
		Tipo: "venta", Tercero: "C-0142", Fecha: "2026-11-15", Moneda: "CUP", Usuario: "dania",
		Lineas: []servicios.LineaFacturaEntrada{{Producto: "MEN-01", Cantidad: 1}}})
	esInv(t, err, "INV-PERIODO", "período está cerrado")
}

// ─── Anulación: contrapartida automática y número no reutilizable ───
func TestFacturacionAnulacion(t *testing.T) {
	a, _, _, _, _, _, _, fact, _, _, _, _ := preparar(t)
	// Emitir y anular una factura de diciembre.
	f, _, err := fact.Emitir(ctx(), servicios.FacturaEntrada{
		Tipo: "venta", Tercero: "C-0157", Fecha: "2026-12-14", Moneda: "CUP", Usuario: "dania",
		Lineas: []servicios.LineaFacturaEntrada{{Producto: "VAS-01", Cantidad: 2}},
	})
	if err != nil {
		t.Fatalf("emitir: %v", err)
	}
	cb, err := fact.Anular(ctx(), f.ID, "prueba de anulación", "ernesto")
	if err != nil {
		t.Fatalf("anular: %v", err)
	}
	if cb.ContraparteDe != f.ComprobanteID {
		t.Fatalf("la contrapartida no enlaza al asiento de la factura")
	}
	detalle, _, _, err := a.FacturaPorID(ctx(), f.ID)
	if err != nil || detalle.Estado != "anulada" {
		t.Fatalf("estado tras anular: %s (%v)", detalle.Estado, err)
	}
	if detalle.Saldo != 0 {
		t.Fatalf("una factura anulada no tiene saldo: %d", detalle.Saldo)
	}
	// El número NO se reutiliza: la siguiente factura salta el hueco a
	// propósito (numeración consumida, audit trail intacto).
	sig, _, err := fact.Emitir(ctx(), servicios.FacturaEntrada{
		Tipo: "venta", Tercero: "C-0142", Fecha: "2026-12-16", Moneda: "CUP", Usuario: "dania",
		Lineas: []servicios.LineaFacturaEntrada{{Producto: "MEN-01", Cantidad: 1}},
	})
	if err != nil {
		t.Fatalf("emitir siguiente: %v", err)
	}
	if sig.Numero <= f.Numero {
		t.Fatalf("el número se reutilizó: %d ≤ %d", sig.Numero, f.Numero)
	}
	// No se puede anular dos veces.
	_, err = fact.Anular(ctx(), f.ID, "otra vez", "ernesto")
	esInv(t, err, "INV-FACTURA", "no admite anulación")
	// No se puede anular una factura con cobros.
	fc := buscarFactura(t, a, "2026-12-15", "C-0142") // tiene cobro parcial
	_, err = fact.Anular(ctx(), fc.ID, "intento", "ernesto")
	esInv(t, err, "INV-FACTURA", "cobros/pagos aplicados")
}

// ─── Flujo de efectivo: entradas = débitos a tesorería ───
// La apertura es saldo inicial (no flujo) y el flujo cierra con la posición
// real de tesorería: saldo inicial + Σ neto = posición actual (CUP).
func TestFacturacionFlujoEfectivo(t *testing.T) {
	_, _, _, _, _, _, _, fact, _, _, _, _ := preparar(t)
	fl, err := fact.FlujoCaja(ctx(), ej2026)
	if err != nil {
		t.Fatalf("flujo: %v", err)
	}
	// Apertura: 5 000 caja CUP + 220 000 banco CUP = 225 000.
	if fl.SaldoInicial != 22500000 {
		t.Fatalf("saldo inicial: %d (se esperaban 225 000.00 CUP)", fl.SaldoInicial)
	}
	// Diciembre: entradas por cobros y ventas (USD/MLC incluidos) superan
	// holgadamente el cobro parcial de 4 000; salidas incluyen el pago de 15 000.
	dic := fl.Filas[11]
	if dic.Entradas < 20000000 || dic.Salidas < 1500000 {
		t.Fatalf("diciembre: %+v", dic)
	}
	// Coherencia punta a punta con la posición de tesorería.
	pos, _ := fact.Tesoreria(ctx())
	var totalPos int64
	for _, p := range pos {
		totalPos += p.SaldoCUP
	}
	var neto int64
	for _, f := range fl.Filas {
		neto += f.Neto
	}
	if fl.SaldoInicial+neto != totalPos {
		t.Fatalf("flujo incoherente: inicial %d + neto %d ≠ tesorería %d",
			fl.SaldoInicial, neto, totalPos)
	}
}

// ─── Análisis en vivo (prevención de errores, Nielsen 5) ───
func TestFacturacionValidacionPrevia(t *testing.T) {
	_, _, _, _, _, _, _, fact, _, _, _, _ := preparar(t)
	ana, err := fact.Validar(ctx(), servicios.FacturaEntrada{
		Tipo: "venta", Tercero: "C-0142", Fecha: "2026-12-16", Moneda: "CUP", Usuario: "dania",
		Lineas: []servicios.LineaFacturaEntrada{
			{Producto: "MEN-01", Cantidad: 2}, {Producto: "AGU-01", Cantidad: 2}},
	})
	if err != nil {
		t.Fatalf("validar: %v", err)
	}
	if !ana.Cuadrado {
		t.Fatalf("el análisis debe cuadrar: %+v", ana)
	}
	if len(ana.Asiento) != 3 {
		t.Fatalf("asiento previsto: %d líneas (CxC + 511 + 512)", len(ana.Asiento))
	}
	if ana.Asiento[0].Cuenta != dominio.CuentaCxCPorMoneda(dominio.CUP) {
		t.Fatalf("primera línea del asiento: %s (se esperaba la CxC)", ana.Asiento[0].Cuenta)
	}
	if ana.Total != "3500.00" {
		t.Fatalf("total previsto: %s", ana.Total)
	}
}
