// Pruebas BDD del módulo de Activos Fijos Tangibles (D5 · activos_fijos.feature).
// Cada prueba cita el escenario que verifica; los códigos INV-AFT son los
// mismos del .feature y de la API.
package pruebas

import (
	"strings"
	"testing"

	"balanza/internal/nucleo/dominio"
	"balanza/internal/nucleo/puertos"
	"balanza/internal/nucleo/servicios"
)

// Escenario 1: "La depreciación mensual se calcula y contabiliza"
//
//	Dado el activo "EQ-001" tipo "Equipos" con valor original 12000.00 CUP
//	Y el coeficiente de depreciación mensual del tipo "Equipos" del catálogo
//	Cuando ejecuta la depreciación del período "Noviembre"
//	Entonces se genera una línea de depreciación por activo vigente
//	Y la depreciación acumulada nunca excede el valor original
//	Y el comprobante automático refleja gasto y depreciación acumulada
//	  según el mapa contable
func TestAFTDepreciacionMensualSeCalculaYContabiliza(t *testing.T) {
	a, reg, _, cie, _, _, _, _, _, _, _, _ := preparar(t)

	// El escenario cierra enero–noviembre con el servicio canónico: cada
	// mes generó una línea de depreciación por activo vigente.
	activos, err := a.ActivosFijosVigentes(ctx())
	if err != nil {
		t.Fatalf("activos: %v", err)
	}
	if len(activos) == 0 {
		t.Fatal("sin activos vigentes en el submayor")
	}
	// Línea de depreciación por activo y por mes: 11 meses × activos.
	af2 := activoPorCodigo(t, activos, "EQ-002")
	movs := movimientosDe(t, a, af2.ID)
	deps := contarTipo(movs, "depreciacion")
	if deps != 11 {
		t.Fatalf("EQ-002: %d depreciaciones tras 11 meses cerrados; se esperaban 11", deps)
	}
	// La acumulada cuadra con la cuota congelada y NO excede el original.
	if af2.DepAcumulada != af2.DepreciacionMensual*11 {
		t.Fatalf("acumulada %d ≠ cuota %d × 11", af2.DepAcumulada, af2.DepreciacionMensual)
	}
	if af2.DepAcumulada > af2.ValorInicial {
		t.Fatalf("INV-AFT: acumulada %d excede el valor original %d", af2.DepAcumulada, af2.ValorInicial)
	}
	// Cada línea enlaza su comprobante (gasto ↔ dep. acumulada del mapa).
	for _, m := range movs {
		if m.Tipo == "depreciacion" && m.ComprobanteID == "" {
			t.Fatal("línea de depreciación sin comprobante contable vinculado")
		}
	}

	// El comprobante de noviembre refleja el mapa contable: débito al gasto
	// 61500000 y crédito a la dep. acumulada por tipo, cuadrado.
	cbs, err := a.Comprobantes(ctx(), puertos.FiltroComprobantes{
		Tipo: "cierre", Desde: "2026-11-01", Hasta: "2026-11-30", Estado: "registrado", Limite: 50})
	if err != nil {
		t.Fatalf("comprobantes: %v", err)
	}
	var cbNov *dominio.Comprobante
	for i := range cbs {
		if strings.Contains(cbs[i].Descripcion, "Depreciación mensual · mes 11") {
			cbNov = &cbs[i]
		}
	}
	if cbNov == nil {
		t.Fatal("no existe el comprobante de depreciación de noviembre")
	}
	var gasto, acum int64
	for _, m := range cbNov.Movimientos {
		if m.Cuenta == "61500000" {
			gasto += m.DebitoCUP
		}
		if strings.HasPrefix(m.Cuenta, "22") {
			acum += m.CreditoCUP
		}
	}
	if gasto == 0 || gasto != acum {
		t.Fatalf("comprobante de depreciación descuadrado: gasto %d ≠ dep. acumulada %d", gasto, acum)
	}
	// El total cuadra con la suma de las cuotas del mes de los vigentes.
	var cuotas int64
	for _, af := range activos {
		cuotas += af.DepreciacionMensual
	}
	if gasto != cuotas {
		t.Fatalf("gasto %d ≠ Σ cuotas %d (una línea por activo)", gasto, cuotas)
	}
	_ = reg
	_ = cie

	// Tope INV-AFT: un activo a un mes de agotarse no pasa del original.
	casi := []puertos.ActivoFijo{{
		ID: "x", Codigo: "EQ-999", Estado: "vigente", ValorInicial: 10000,
		VidaUtilMeses: 2, DepreciacionMensual: 5000, DepAcumulada: 5000,
		AltaFecha: "2026-09-01", CuentaGasto: "61500000", CuentaDepAcumulada: "22200000",
	}}
	det := serviciosDepreciarMes(casi, 2026, 12)
	if len(det) != 1 || det[0].Cuota != 5000 {
		t.Fatalf("cuota final esperada 5000: %+v", det)
	}
	// Al mes siguiente ya está total: cero líneas (nunca excede el original).
	casi[0].DepAcumulada = 10000
	if det := serviciosDepreciarMes(casi, 2027, 1); len(det) != 0 {
		t.Fatalf("activo totalmente depreciado sigue generando líneas: %+v", det)
	}
}

// Escenario 2: "Registrar un alta con inicio de depreciación al mes siguiente"
//
//	Cuando registra el alta de un activo con fecha 2026-11-20
//	Entonces el activo queda vigente en el submayor
//	Y la primera depreciación corresponde al período "Diciembre"
func TestAFTAltaIniciaDepreciacionMesSiguiente(t *testing.T) {
	a, _, _, cie, _, _, _, _, aft, _, _, _ := preparar(t)

	// Noviembre está cerrado: la registración tardía del alta 2026-11-20
	// exige reapertura autorizada (cierre.feature / RN-04).
	reabrirNoviembre(t, cie)

	af, cb, err := aft.DarAlta(ctx(), serviciosAltaEntrada())
	if err != nil {
		t.Fatalf("alta: %v", err)
	}
	// Vigente en el submayor con su cuota congelada (12000.00 / 60 = 200.00).
	if af.Estado != "vigente" || af.DepreciacionMensual != 20000 {
		t.Fatalf("alta mal congelada: %+v", af)
	}
	// Comprobante automático: D Equipo 12000.00 / C Banco 12000.00.
	if cb == nil || len(cb.Movimientos) != 2 {
		t.Fatalf("comprobante del alta incompleto: %+v", cb)
	}
	if cb.Movimientos[0].Cuenta != "21200000" || cb.Movimientos[0].Debito != 1200000 ||
		cb.Movimientos[1].Cuenta != "11500000" || cb.Movimientos[1].Credito != 1200000 {
		t.Fatalf("mapa contable del alta incorrecto: %+v", cb.Movimientos)
	}
	// El submayor registra el alta con su comprobante.
	movs := movimientosDe(t, a, af.ID)
	if len(movs) != 1 || movs[0].Tipo != "alta" || movs[0].ComprobanteID != cb.ID {
		t.Fatalf("movimiento de alta incorrecto: %+v", movs)
	}

	// Noviembre NO se deprecia (mes del alta); Diciembre sí (mes siguiente).
	if n := dominio.MesesDepreciables("2026-11-20", 2026, 11); n != 0 {
		t.Fatalf("el mes del alta depreció %d meses; deben ser 0", n)
	}
	if n := dominio.MesesDepreciables("2026-11-20", 2026, 12); n != 1 {
		t.Fatalf("diciembre debe ser el primer mes depreciable: %d", n)
	}
	// El motor del cierre lo incluye solo desde diciembre.
	activos, _ := a.ActivosFijosVigentes(ctx())
	if det := serviciosDepreciarMes(activos, 2026, 11); contiene(det, af.ID) {
		t.Fatal("el alta de noviembre se depreció en noviembre (debe iniciar en diciembre)")
	}
	det := serviciosDepreciarMes(activos, 2026, 12)
	if !contiene(det, af.ID) {
		t.Fatal("la primera depreciación no corresponde a diciembre")
	}
	// Y al cerrar diciembre (pendientes resueltos como en el escenario del
	// cierre) la línea de diciembre queda en el submayor enlazada al libro.
	resolverPendientesDic(t, a, cie)
	if err := cie.CerrarMes(ctx(), ej2026, 12, "ernesto"); err != nil {
		t.Fatalf("cierre diciembre: %v", err)
	}
	movs = movimientosDe(t, a, af.ID)
	if contarTipo(movs, "depreciacion") != 1 {
		t.Fatalf("tras cerrar diciembre: %d depreciaciones (se esperaba 1)", contarTipo(movs, "depreciacion"))
	}
	if movs := movs; movs[len(movs)-1].DepAcumulada != 20000 {
		t.Fatalf("acumulada tras diciembre: %d", movs[len(movs)-1].DepAcumulada)
	}
}

// Escenario 3: "La baja genera comprobante y detiene la depreciación"
//
//	Dado un activo totalmente depreciado
//	Cuando registra la baja con acta de aprobación
//	Entonces se genera el comprobante de baja del activo
//	Y el activo queda fuera de los cálculos de depreciación futuros
//	Y su historia completa queda en el submayor y la bitácora
func TestAFTBajaGeneraComprobanteYDetieneDepreciacion(t *testing.T) {
	a, _, _, cie, _, _, _, _, aft, _, _, _ := preparar(t)

	// Activo totalmente depreciado: alta 2026-11-05 (noviembre reabierto),
	// vida 1 mes → su única depreciación (diciembre) agota el valor.
	reabrirNoviembre(t, cie)

	af, _, err := aft.DarAlta(ctx(), serviciosAltaEntrada2())
	if err != nil {
		t.Fatalf("alta: %v", err)
	}
	cb, res, err := aft.DarBaja(ctx(), af.ID, servicios.BajaEntrada{
		Fecha: "2026-12-15", ValorRescate: "0.00",
		Acta: "ACTA-07/2026", Motivo: "obsoleto", Usuario: "ernesto",
	})
	if err != nil {
		t.Fatalf("baja: %v", err)
	}
	// Comprobante de baja: D dep. acumulada 1200.00 / C activo 1200.00.
	if cb == nil || len(cb.Movimientos) != 2 {
		t.Fatalf("comprobante de baja incompleto: %+v", cb)
	}
	if cb.Movimientos[0].Cuenta != "22200000" || cb.Movimientos[0].Debito != 120000 ||
		cb.Movimientos[1].Cuenta != "21200000" || cb.Movimientos[1].Credito != 120000 {
		t.Fatalf("mapa contable de la baja incorrecto: %+v", cb.Movimientos)
	}
	if res.DepAcumulada != 120000 || res.ValorEnLibros != 0 || res.Perdida != 0 {
		t.Fatalf("cifras de la baja de un activo total: %+v", res)
	}
	// Fuera de los cálculos futuros.
	despues, _ := a.ActivosFijosVigentes(ctx())
	if contieneAF(despues, af.ID) {
		t.Fatal("el activo dado de baja sigue entre los vigentes")
	}
	activosTodos, _ := a.ActivosFijos(ctx())
	baja := activoPorID(activosTodos, af.ID)
	if baja.Estado != "baja" || baja.FechaBaja != "2026-12-15" {
		t.Fatalf("estado tras baja: %+v", baja)
	}
	// Historia completa en el submayor: alta + depreciación final + baja.
	movs := movimientosDe(t, a, af.ID)
	if len(movs) != 3 || movs[0].Tipo != "alta" ||
		movs[1].Tipo != "depreciacion" || movs[2].Tipo != "baja" {
		t.Fatalf("historia del submayor incompleta: %+v", movs)
	}
	// Y en la bitácora encadenada quedó el comprobante de la baja.
	bit, err := a.Bitacora(ctx())
	if err != nil {
		t.Fatalf("bitácora: %v", err)
	}
	historiado := false
	for _, e := range bit {
		if e.AgregadoID == cb.ID && e.Accion == "ComprobanteRegistrado" {
			historiado = true
		}
	}
	if !historiado {
		t.Fatal("la baja no quedó en la bitácora encadenada")
	}
	// Rechazos INV-AFT: doble baja y baja sin acta.
	if _, _, err := aft.DarBaja(ctx(), af.ID, servicios.BajaEntrada{
		Fecha: "2026-12-20", ValorRescate: "0.00", Acta: "ACTA-08", Usuario: "ernesto"}); err == nil {
		t.Fatal("se admitió una segunda baja del mismo activo")
	}
	af3, _, err := aft.DarAlta(ctx(), serviciosAltaEntrada())
	if err != nil {
		t.Fatalf("alta 3: %v", err)
	}
	if _, _, err := aft.DarBaja(ctx(), af3.ID, servicios.BajaEntrada{
		Fecha: "2026-12-20", ValorRescate: "0.00", Acta: "", Usuario: "ernesto"}); err == nil {
		t.Fatal("se admitió una baja sin acta de aprobación")
	}
	// El Auditor no puede dar de baja (RBAC conservado).
	if _, _, err := aft.DarBaja(ctx(), af3.ID, servicios.BajaEntrada{
		Fecha: "2026-12-20", ValorRescate: "0.00", Acta: "A-1", Usuario: "marisol"}); err == nil {
		t.Fatal("el Auditor dio de baja un activo (debe ser solo lectura)")
	}
}

// TestAFTTrasladoEntreCentros — traslado interno con historia y sin valor.
func TestAFTTrasladoEntreCentros(t *testing.T) {
	a, _, _, cie, _, _, _, _, aft, _, _, _ := preparar(t)
	reabrirNoviembre(t, cie)
	af, _, err := aft.DarAlta(ctx(), serviciosAltaEntrada())
	if err != nil {
		t.Fatalf("alta: %v", err)
	}
	if err := aft.Trasladar(ctx(), af.ID, servicios.TrasladoEntrada{
		CentroDestino: "SAL", Fecha: "2026-12-10", Motivo: "remodelación del salón", Usuario: "ernesto",
	}); err != nil {
		t.Fatalf("traslado: %v", err)
	}
	activos, _ := a.ActivosFijos(ctx())
	movid := activoPorID(activos, af.ID)
	if movid.Centro != "SAL" || movid.ValorInicial != 1200000 {
		t.Fatalf("traslado alteró centro o valor: %+v", movid)
	}
	movs := movimientosDe(t, a, af.ID)
	if len(movs) != 2 || movs[1].Tipo != "traslado" ||
		movs[1].CentroOrigen != "COC" || movs[1].CentroDestino != "SAL" {
		t.Fatalf("movimiento de traslado incorrecto: %+v", movs)
	}
	// Traslado al mismo centro: INV-AFT.
	if err := aft.Trasladar(ctx(), af.ID, servicios.TrasladoEntrada{
		CentroDestino: "SAL", Fecha: "2026-12-11", Motivo: "repetido", Usuario: "ernesto"}); err == nil {
		t.Fatal("traslado al mismo centro admitido")
	}
}

// TestMINFPCatalogoVersionado — Bloque B.5: versión firmada con vigencia.
func TestMINFPCatalogoVersionado(t *testing.T) {
	a, _, _, _, _, _, _, _, _, _, _, _ := preparar(t)
	v, err := a.CatalogoMINFP(ctx())
	if err != nil {
		t.Fatalf("catálogo MINFP: %v", err)
	}
	if v.Version != "RES-494-16" || v.VigenteDesde != "2017-01-01" || v.VigenteHasta != "" {
		t.Fatalf("versión/vigencia incorrectas: %+v", v)
	}
	if len(v.Grupos) != 9 || v.Grupos[0].Codigo != "100" || v.Grupos[8].Codigo != "900" {
		t.Fatalf("se esperaban los grupos 100…900: %+v", v.Grupos)
	}
	if v.Grupos[0].Nombre != "Activo" || v.Grupos[8].Nombre != "Cuentas de orden" {
		t.Fatalf("nombres oficiales de los grupos extremos: %+v", v.Grupos)
	}
	if v.Firma == "" {
		t.Fatal("catálogo MINFP sin firma digital")
	}
}

// ───────── helpers ─────────

func serviciosAltaEntrada() servicios.AltaEntrada {
	return servicios.AltaEntrada{
		Codigo: "EQ-100", Nombre: "Congelador industrial", Tipo: "Equipos",
		CuentaActivo: "21200000", CuentaDepAcumulada: "22200000", CuentaGasto: "61500000",
		Centro: "COC", Valor: "12000.00", VidaUtilMeses: 60, Fecha: "2026-11-20",
		Origen: "compra", Medio: "banco_cup", Usuario: "ernesto",
	}
}

// serviciosAltaEntrada2 — vida 1 mes: la depreciación del mes siguiente
// al alta agota el valor original por completo.
func serviciosAltaEntrada2() servicios.AltaEntrada {
	return servicios.AltaEntrada{
		Codigo: "EQ-101", Nombre: "Batidora veterana", Tipo: "Equipos",
		CuentaActivo: "21200000", CuentaDepAcumulada: "22200000", CuentaGasto: "61500000",
		Centro: "COC", Valor: "1200.00", VidaUtilMeses: 1, Fecha: "2026-11-05",
		Origen: "aportacion", Usuario: "ernesto",
	}
}

// reabrirNoviembre — reapertura autorizada por el Administrador (RN-04).
func reabrirNoviembre(t *testing.T, cie *servicios.Cierre) {
	t.Helper()
	nov := "p202611-0000-7000-8000-000000000001"
	if err := cie.ReabrirPeriodo(ctx(), nov, "registración tardía de alta de activo", "alejandro"); err != nil {
		t.Fatalf("reabrir noviembre: %v", err)
	}
}

func activoPorCodigo(t *testing.T, activos []puertos.ActivoFijo, codigo string) puertos.ActivoFijo {
	t.Helper()
	for _, a := range activos {
		if a.Codigo == codigo {
			return a
		}
	}
	t.Fatalf("activo %s no encontrado", codigo)
	return puertos.ActivoFijo{}
}

func activoPorID(activos []puertos.ActivoFijo, id string) puertos.ActivoFijo {
	for _, a := range activos {
		if a.ID == id {
			return a
		}
	}
	return puertos.ActivoFijo{}
}

func movimientosDe(t *testing.T, a puertos.Almacen, id string) []puertos.MovimientoAFT {
	t.Helper()
	movs, err := a.MovimientosAFT(ctx(), id)
	if err != nil {
		t.Fatalf("movimientos AFT: %v", err)
	}
	return movs
}

func contarTipo(movs []puertos.MovimientoAFT, tipo string) int {
	n := 0
	for _, m := range movs {
		if m.Tipo == tipo {
			n++
		}
	}
	return n
}

func contiene(det []servicios.DetalleDepreciacion, activoID string) bool {
	for _, d := range det {
		if d.ActivoID == activoID {
			return true
		}
	}
	return false
}

func contieneAF(activos []puertos.ActivoFijo, id string) bool {
	for _, a := range activos {
		if a.ID == id {
			return true
		}
	}
	return false
}

// serviciosDepreciarMes — envoltura de pruebas sobre el motor puro.
func serviciosDepreciarMes(activos []puertos.ActivoFijo, anio, mes int) []servicios.DetalleDepreciacion {
	return servicios.DepreciarMes(activos, anio, mes)
}

// resolverPendientesDic — deja diciembre listo para cerrar (como el
// escenario del cierre en bdd_test.go: conciliaciones + borradores).
func resolverPendientesDic(t *testing.T, a puertos.Almacen, cie *servicios.Cierre) {
	t.Helper()
	pend, err := a.PendientesCierre(ctx(), ej2026, 12)
	if err != nil {
		t.Fatalf("pendientes: %v", err)
	}
	for _, p := range pend {
		switch p.Tipo {
		case "conciliacion":
			if err := cie.ClasificarConciliacion(ctx(), p.Ref, "ernesto"); err != nil {
				t.Fatalf("conciliación %s: %v", p.Ref, err)
			}
		case "borrador":
			cbs, err := a.Comprobantes(ctx(), puertos.FiltroComprobantes{Estado: "borrador", Limite: 500})
			if err != nil {
				t.Fatalf("borradores: %v", err)
			}
			reg := servicios.NuevoRegistro(a)
			for _, cb := range cbs {
				if cb.Fecha >= "2026-12-01" && cb.Fecha <= "2026-12-31" {
					if _, err := reg.RegistrarBorrador(ctx(), cb.ID, "ernesto"); err != nil {
						t.Fatalf("registrar borrador %s: %v", cb.ID, err)
					}
				}
			}
		}
	}
}
