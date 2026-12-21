// Pruebas BDD del módulo de Inventarios (D5 · inventario.feature).
// Cada prueba cita el escenario que verifica; los códigos INV-EXISTENCIA,
// INV-STOCK e INV-AJUSTE son los mismos del .feature, del dominio y de la API.

package pruebas

import (
	"errors"
	"testing"

	"balanza/internal/nucleo/dominio"
	"balanza/internal/nucleo/servicios"
)

// escenarioInventarioBase — Antecedentes del feature: el almacén "Principal"
// con el artículo "HARINA-500" en existencia 100 kg a costo promedio
// 120.00 CUP/kg (sembrado en el kardex como inventario inicial).
func escenarioInventarioBase(t *testing.T, inv *servicios.Inventario) {
	t.Helper()
	_, movs, err := inv.Kardex(ctx(), "HARINA-500")
	if err != nil {
		t.Fatalf("kardex base: %v", err)
	}
	if len(movs) != 1 || movs[0].Tipo != "entrada" || movs[0].ExistenciaDespues != 100 {
		t.Fatalf("inventario inicial del kardex: %+v", movs)
	}
	_, articulos, _, err := inv.Listar(ctx())
	if err != nil {
		t.Fatalf("listar: %v", err)
	}
	for _, a := range articulos {
		if a.Codigo == "HARINA-500" {
			if a.Existencia != 100 || a.CostoPromedio != 12000 {
				t.Fatalf("antecedentes: existencia %d @ %d; se esperaban 100 kg @ 120.00 CUP/kg",
					a.Existencia, a.CostoPromedio)
			}
			return
		}
	}
	t.Fatal("artículo HARINA-500 no sembrado")
}

// Escenario 1: "La entrada de compra recalcula el costo promedio"
//
//	Dado el almacén "Principal" con el artículo "HARINA-500" en existencia
//	  100 kg a costo promedio 120.00 CUP/kg
//	Cuando registra una compra de 100 kg a 150.00 CUP/kg
//	Entonces la existencia pasa a 200 kg
//	Y el costo promedio pasa a 135.00 CUP/kg
//	Y el comprobante de entrada valora la mercancía a 15000.00 CUP
func TestInventarioEntradaRecalculaCostoPromedio(t *testing.T) {
	a, _, _, _, _, _, _, _, _, inv, _, _ := preparar(t)
	escenarioInventarioBase(t, inv)

	art, cb, err := inv.RegistrarEntrada(ctx(), servicios.EntradaInventarioEntrada{
		Articulo: "HARINA-500", Cantidad: 100, CostoUnitario: "150.00",
		Fecha: "2026-12-18", Tercero: "P-0071", Usuario: "ernesto",
	})
	if err != nil {
		t.Fatalf("entrada: %v", err)
	}
	// La existencia pasa a 200 kg y el costo promedio a 135.00 CUP/kg:
	// (100×120.00 + 100×150.00) / 200 = 135.00 exacto, sin coma flotante.
	if art.Existencia != 200 {
		t.Fatalf("existencia: %d; se esperaban 200 kg", art.Existencia)
	}
	if art.CostoPromedio != 13500 {
		t.Fatalf("costo promedio: %s; se esperaba 135.00 CUP/kg",
			dominio.TextoDesdeCentavos(art.CostoPromedio))
	}
	// El comprobante de entrada valora la mercancía a 15000.00 CUP:
	// D Mercancías 15000.00 / C Proveedores (La Cuevita) 15000.00.
	if cb == nil || len(cb.Movimientos) != 2 {
		t.Fatalf("comprobante de entrada incompleto: %+v", cb)
	}
	if cb.Movimientos[0].Cuenta != "12100000" || cb.Movimientos[0].Debito != 1500000 {
		t.Fatalf("D del inventario: %+v", cb.Movimientos[0])
	}
	if cb.Movimientos[1].Cuenta != "41100000" || cb.Movimientos[1].Credito != 1500000 ||
		cb.Movimientos[1].Tercero != "P-0071" {
		t.Fatalf("C del proveedor: %+v", cb.Movimientos[1])
	}
	// El kardex congela el estado después del movimiento.
	movs, err := a.KardexArticulo(ctx(), "HARINA-500")
	if err != nil {
		t.Fatalf("kardex: %v", err)
	}
	ult := movs[len(movs)-1]
	if ult.Tipo != "entrada" || ult.ExistenciaDespues != 200 || ult.CostoPromDespues != 13500 {
		t.Fatalf("kardex tras entrada: %+v", ult)
	}
	if ult.ComprobanteID != cb.ID {
		t.Fatal("la línea del kardex no enlaza su comprobante contable")
	}
}

// Escenario 2: "La salida valoriza al costo promedio vigente"
//
//	Dado el artículo con existencia 200 kg y costo promedio 135.00 CUP/kg
//	Cuando registra una venta de 50 kg
//	Entonces la existencia pasa a 150 kg
//	Y el costo de la salida es 6750.00 CUP al costo promedio
//	Y el kardex muestra la ficha del artículo con entradas, salidas y saldos
//	  valorizados
func TestInventarioSalidaValorizaAlCostoPromedio(t *testing.T) {
	a, _, _, _, _, _, _, _, _, inv, _, _ := preparar(t)
	escenarioInventarioBase(t, inv)
	// Llega al estado inicial del escenario: 200 kg a 135.00.
	if _, _, err := inv.RegistrarEntrada(ctx(), servicios.EntradaInventarioEntrada{
		Articulo: "HARINA-500", Cantidad: 100, CostoUnitario: "150.00",
		Fecha: "2026-12-18", Tercero: "P-0071", Usuario: "ernesto"}); err != nil {
		t.Fatalf("entrada previa: %v", err)
	}

	art, cb, err := inv.RegistrarSalida(ctx(), servicios.SalidaInventarioEntrada{
		Articulo: "HARINA-500", Cantidad: 50, Fecha: "2026-12-19",
		Motivo: "producción del fin de semana", Usuario: "ernesto"})
	if err != nil {
		t.Fatalf("salida: %v", err)
	}
	if art.Existencia != 150 {
		t.Fatalf("existencia: %d; se esperaban 150 kg", art.Existencia)
	}
	// El costo de la salida es 6750.00 CUP al costo promedio: 50 × 135.00.
	if cb == nil || len(cb.Movimientos) != 2 ||
		cb.Movimientos[0].Cuenta != "61100000" || cb.Movimientos[0].Debito != 675000 ||
		cb.Movimientos[0].Centro != "COC" ||
		cb.Movimientos[1].Cuenta != "12100000" || cb.Movimientos[1].Credito != 675000 {
		t.Fatalf("comprobante de salida (costo promedio): %+v", cb.Movimientos)
	}
	// La ficha del kardex muestra entradas, salidas y saldos valorizados.
	movs, err := a.KardexArticulo(ctx(), "HARINA-500")
	if err != nil {
		t.Fatalf("kardex: %v", err)
	}
	if len(movs) != 3 { // inventario inicial + entrada + salida
		t.Fatalf("ficha del kardex incompleta: %d líneas", len(movs))
	}
	salida := movs[2]
	if salida.Tipo != "salida" || salida.Cantidad != -50 || salida.Importe != 675000 ||
		salida.ExistenciaDespues != 150 || salida.CostoPromDespues != 13500 {
		t.Fatalf("línea de salida del kardex: %+v", salida)
	}
	// Saldos valorizados: 150 kg × 135.00 = 20250.00 CUP.
	if v := salida.ExistenciaDespues * salida.CostoPromDespues; v != 2025000 {
		t.Fatalf("saldo valorizado: %s; se esperaban 20250.00 CUP", dominio.TextoDesdeCentavos(v))
	}
}

// Escenario 3: "Rechazar una salida sin existencia suficiente"
//
//	Dado el artículo con existencia 150 kg
//	Cuando intenta registrar una salida de 200 kg
//	Entonces el sistema rechaza la operación con el error
//	  "INV-EXISTENCIA: salida (200) mayor que existencia (150)"
func TestInventarioRechazaSalidaSinExistencia(t *testing.T) {
	a, _, _, _, _, _, _, _, _, inv, _, _ := preparar(t)
	escenarioInventarioBase(t, inv)
	if _, _, err := inv.RegistrarEntrada(ctx(), servicios.EntradaInventarioEntrada{
		Articulo: "HARINA-500", Cantidad: 100, CostoUnitario: "150.00",
		Fecha: "2026-12-18", Tercero: "P-0071", Usuario: "ernesto"}); err != nil {
		t.Fatalf("entrada previa: %v", err)
	}
	if _, _, err := inv.RegistrarSalida(ctx(), servicios.SalidaInventarioEntrada{
		Articulo: "HARINA-500", Cantidad: 50, Fecha: "2026-12-19", Usuario: "ernesto"}); err != nil {
		t.Fatalf("salida previa: %v", err)
	}

	_, _, err := inv.RegistrarSalida(ctx(), servicios.SalidaInventarioEntrada{
		Articulo: "HARINA-500", Cantidad: 200, Fecha: "2026-12-20", Usuario: "ernesto"})
	if err == nil {
		t.Fatal("se admitió una salida mayor que la existencia (INV-EXISTENCIA)")
	}
	// El mensaje es EXACTAMENTE el del .feature (mismo contrato INV-*).
	quiere := "INV-EXISTENCIA: salida (200) mayor que existencia (150)"
	if err.Error() != quiere {
		t.Fatalf("mensaje INV-EXISTENCIA: %q; se esperaba %q", err.Error(), quiere)
	}
	var inv2 *dominio.ErrorInvariante
	if !asErrorInvariante(err, &inv2) || inv2.Codigo != "INV-EXISTENCIA" {
		t.Fatalf("el error no lleva el código INV-EXISTENCIA: %v", err)
	}
	// INV-STOCK: nada cambió — la operación es atómica (INV o nada).
	movs, err := a.KardexArticulo(ctx(), "HARINA-500")
	if err != nil {
		t.Fatalf("kardex: %v", err)
	}
	if len(movs) != 3 {
		t.Fatalf("la salida rechazada dejó líneas en el kardex: %d", len(movs))
	}
	if movs[2].ExistenciaDespues != 150 {
		t.Fatalf("existencia tras rechazo: %d", movs[2].ExistenciaDespues)
	}
}

// Escenario 4: "El ajuste por conteo físico exige doble aprobación"
//
//	Dado un conteo físico que arroja 148 kg contra 150 kg en libro
//	Cuando registra el ajuste de inventario
//	Entonces el ajuste queda en estado "Pendiente de aprobación"
//	Y al aprobarlo un segundo usuario se genera el comprobante de diferencia
//	Y el ajuste completo queda trazado en bitácora con ambos usuarios
func TestInventarioAjusteExigeDobleAprobacion(t *testing.T) {
	a, _, _, _, _, _, _, _, _, inv, _, _ := preparar(t)
	escenarioInventarioBase(t, inv)
	if _, _, err := inv.RegistrarEntrada(ctx(), servicios.EntradaInventarioEntrada{
		Articulo: "HARINA-500", Cantidad: 100, CostoUnitario: "150.00",
		Fecha: "2026-12-18", Tercero: "P-0071", Usuario: "ernesto"}); err != nil {
		t.Fatalf("entrada previa: %v", err)
	}
	if _, _, err := inv.RegistrarSalida(ctx(), servicios.SalidaInventarioEntrada{
		Articulo: "HARINA-500", Cantidad: 50, Fecha: "2026-12-19", Usuario: "ernesto"}); err != nil {
		t.Fatalf("salida previa: %v", err)
	}

	// Conteo físico: 148 kg contra 150 kg en libro.
	aj, err := inv.RegistrarAjuste(ctx(), servicios.AjusteEntrada{
		Articulo: "HARINA-500", ExistenciaFisica: 148, Fecha: "2026-12-20",
		Motivo: "conteo físico fin de año", Usuario: "ernesto"})
	if err != nil {
		t.Fatalf("ajuste: %v", err)
	}
	if aj.Estado != "pendiente" {
		t.Fatalf("estado del ajuste: %s; se esperaba Pendiente de aprobación", aj.Estado)
	}
	// La existencia NO cambia hasta la segunda aprobación.
	if art, _ := a.ArticuloPorCodigo(ctx(), "HARINA-500"); art.Existencia != 150 {
		t.Fatalf("el ajuste pendiente movió la existencia: %d", art.Existencia)
	}
	// El mismo usuario no puede auto-aprobar (doble aprobación real).
	if _, _, err := inv.AprobarAjuste(ctx(), aj.ID, "ernesto"); err == nil {
		t.Fatal("el solicitante auto-aprobó su propio ajuste")
	}
	// Un segundo usuario lo aprueba: comprobante de la diferencia al costo
	// promedio vigente (2 kg × 135.00 = 270.00 CUP de faltante).
	ajAprobado, cb, err := inv.AprobarAjuste(ctx(), aj.ID, "dania")
	if err != nil {
		t.Fatalf("aprobar: %v", err)
	}
	if ajAprobado.Estado != "aprobado" || ajAprobado.AprobadoPor != "dania" {
		t.Fatalf("ajuste aprobado: %+v", ajAprobado)
	}
	if cb == nil || len(cb.Movimientos) != 2 ||
		cb.Movimientos[0].Cuenta != "61100000" || cb.Movimientos[0].Debito != 27000 ||
		cb.Movimientos[1].Cuenta != "12100000" || cb.Movimientos[1].Credito != 27000 {
		t.Fatalf("comprobante de diferencia: %+v", cb.Movimientos)
	}
	// La existencia pasa al conteo físico y el kardex lo registra.
	if art, _ := a.ArticuloPorCodigo(ctx(), "HARINA-500"); art.Existencia != 148 {
		t.Fatalf("existencia tras aprobación: %d", art.Existencia)
	}
	movs, _ := a.KardexArticulo(ctx(), "HARINA-500")
	if movs[len(movs)-1].Tipo != "ajuste" || movs[len(movs)-1].Cantidad != -2 ||
		movs[len(movs)-1].AprobadoPor != "dania" {
		t.Fatalf("kardex del ajuste: %+v", movs[len(movs)-1])
	}
	// El ajuste completo queda trazado en bitácora con AMBOS usuarios.
	bit, err := a.Bitacora(ctx())
	if err != nil {
		t.Fatalf("bitácora: %v", err)
	}
	var solicito, aprobo bool
	for _, e := range bit {
		if e.AgregadoID == aj.ID && e.Accion == "InventarioAjusteSolicitado" && e.UsuarioID == "ernesto" {
			solicito = true
		}
		if e.AgregadoID == aj.ID && e.Accion == "InventarioAjusteAprobado" && e.UsuarioID == "dania" {
			aprobo = true
		}
	}
	if !solicito || !aprobo {
		t.Fatalf("bitácora del ajuste incompleta: solicitó=%v aprobó=%v", solicito, aprobo)
	}
	// INV-AJUSTE: el ajuste aprobado no se reaprueba (libro de solo anexión).
	if _, _, err := inv.AprobarAjuste(ctx(), aj.ID, "dania"); err == nil {
		t.Fatal("se reaprobó un ajuste ya aprobado")
	}
	// INV-STOCK: un conteo físico negativo jamás entra.
	if _, err := inv.RegistrarAjuste(ctx(), servicios.AjusteEntrada{
		Articulo: "HARINA-500", ExistenciaFisica: -3, Fecha: "2026-12-21", Usuario: "ernesto"}); err == nil {
		t.Fatal("se admitió un conteo físico negativo (INV-STOCK)")
	}
	// El Auditor no puede registrar ajustes (RBAC conservado).
	if _, err := inv.RegistrarAjuste(ctx(), servicios.AjusteEntrada{
		Articulo: "HARINA-500", ExistenciaFisica: 147, Fecha: "2026-12-21", Usuario: "marisol"}); err == nil {
		t.Fatal("el Auditor registró un ajuste de inventario (debe ser solo lectura)")
	}
}

// ───────── helpers ─────────

// asErrorInvariante — errors.As tipado (admite errores envueltos).
func asErrorInvariante(err error, destino **dominio.ErrorInvariante) bool {
	return errors.As(err, destino)
}
