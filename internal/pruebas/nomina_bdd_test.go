// Pruebas BDD del módulo de Nómina (D5 · nomina.feature · Ley 149/2022).
// Cada prueba cita el escenario que verifica; el cifrado AES-256-GCM de la
// identidad y el enmascaramiento por rol se ejercitan de punta a punta.

package pruebas

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"testing/fstest"

	"balanza/internal/adaptadores/httpapi"
	"balanza/internal/nucleo/dominio"
	"balanza/internal/nucleo/servicios"
)

// Antecedentes del feature: 3 trabajadores activos con salario básico
// cargado (4200 + 3100 + 1800 = 9100.00 CUP), catálogo de conceptos y
// retenciones firmado vigente y el usuario "rrhh" con el rol "Nómina".
func TestNominaAntecedentes(t *testing.T) {
	a, _, _, _, _, _, _, _, _, _, _, _ := preparar(t)
	u, err := a.UsuarioPorNombre(ctx(), "rrhh")
	if err != nil || u.Rol != "Nómina" {
		t.Fatalf("usuario rrhh: %v (rol %s)", err, u.Rol)
	}
	g, err := a.UsuarioPorNombre(ctx(), "gerente")
	if err != nil || g.Rol != "Gerencia" {
		t.Fatalf("usuario gerente: %v (rol %s)", err, g.Rol)
	}
	// La identidad viaja CIFRADA al almacén: el BLOB no contiene el nombre.
	trs, err := a.Trabajadores(ctx())
	if err != nil {
		t.Fatalf("trabajadores: %v", err)
	}
	if len(trs) != 3 {
		t.Fatalf("trabajadores activos: %d; se esperaban 3", len(trs))
	}
	var suma int64
	for _, tr := range trs {
		if tr.Estado != "activo" {
			t.Fatalf("trabajador %s no activo", tr.Codigo)
		}
		// AES-256-GCM: nonce (12) + ciphertext + tag (16) > texto en claro.
		if len(tr.NombreCifrado) <= len("Marta Elena Díaz") {
			t.Fatalf("el nombre del trabajador %s parece estar en claro en la base", tr.Codigo)
		}
		// El BLOB jamás contiene el texto en claro (ni el nombre ni el CI).
		if strings.Contains(string(tr.NombreCifrado), "Yoandra") ||
			strings.Contains(string(tr.CICifrada), "91021545112") {
			t.Fatal("fuga de datos personales en claro en la base")
		}
		suma += tr.SalarioBasico
	}
	if suma != 910000 {
		t.Fatalf("Σ salarios básicos: %s; se esperaban 9100.00 CUP", dominio.TextoDesdeCentavos(suma))
	}
	// Catálogo de conceptos firmado vigente.
	conceptos, err := a.ConceptosNomina(ctx())
	if err != nil || len(conceptos) != 3 {
		t.Fatalf("catálogo de conceptos: %v (%d)", err, len(conceptos))
	}
	for _, c := range conceptos {
		if c.Firma == "" {
			t.Fatalf("concepto %s sin firma del catálogo", c.Codigo)
		}
	}
	// Los meses 1-11 quedaron contabilizados por la siembra (noviembre
	// intacta: premisa del escenario 2).
	nov, err := a.NominaPorPeriodo(ctx(), 2026, 11)
	if err != nil || nov.Estado != "contabilizada" {
		t.Fatalf("nómina de noviembre: %v (estado %s)", err, nov.Estado)
	}
	if nov.TotalDevengado != 910000 || nov.TotalRetenciones != 136500 || nov.TotalNeto != 773500 {
		t.Fatalf("totales de noviembre: %+v", nov)
	}
}

// Escenario 1: "Procesar la nómina del mes y contabilizarla"
//
//	Cuando procesa la nómina de "Diciembre" y la aprueba
//	Entonces el total devengado iguala la suma de los devengos por trabajador
//	Y las retenciones aplican las tasas del catálogo vigentes al período
//	Y el comprobante de nómina refleja gastos por centro de costos y pasivos
//	  por pagar
//	Y el estado de la nómina pasa a "Contabilizada"
func TestNominaProcesarYContabilizar(t *testing.T) {
	a, _, _, _, _, _, _, _, _, _, nom, _ := preparar(t)

	n, err := nom.Procesar(ctx(), 2026, 12, "rrhh")
	if err != nil {
		t.Fatalf("procesar: %v", err)
	}
	// El total devengado iguala la suma de los devengos por trabajador.
	lineas, err := a.LineasNomina(ctx(), n.ID)
	if err != nil {
		t.Fatalf("líneas: %v", err)
	}
	var sumaDev, sumaRet int64
	for _, l := range lineas {
		sumaDev += l.Devengado
		sumaRet += l.Retenciones
	}
	if len(lineas) != 3 || sumaDev != n.TotalDevengado {
		t.Fatalf("devengado %s ≠ Σ por trabajador %s (%d líneas)",
			dominio.TextoDesdeCentavos(n.TotalDevengado), dominio.TextoDesdeCentavos(sumaDev), len(lineas))
	}
	// Retenciones con las tasas del catálogo vigentes: SS 5 % + ITP 10 %
	// sobre 9100.00 → 455.00 + 910.00 = 1365.00.
	if sumaRet != 136500 || n.TotalRetenciones != 136500 || n.TotalNeto != 773500 {
		t.Fatalf("retenciones/neto: %+v", n)
	}
	// Por trabajador: TRAB-001 gana 4200.00 → SS 210.00, ITP 420.00.
	if !strings.Contains(lineas[0].Detalle, "RET-SS=210.00") || !strings.Contains(lineas[0].Detalle, "RET-ITP=420.00") {
		t.Fatalf("detalle de retenciones de TRAB-001: %s", lineas[0].Detalle)
	}
	// El gerente no puede procesar la nómina (rol Nómina).
	if _, err := nom.Procesar(ctx(), 2026, 12, "gerente"); err == nil {
		t.Fatal("la Gerencia procesó la nómina (solo el rol Nómina)")
	}

	n2, cb, err := nom.Contabilizar(ctx(), n.ID, "rrhh")
	if err != nil {
		t.Fatalf("contabilizar: %v", err)
	}
	// El estado pasa a "Contabilizada".
	if n2.Estado != "contabilizada" {
		t.Fatalf("estado: %s; se esperaba contabilizada", n2.Estado)
	}
	// El comprobante refleja gastos por centro de costos y pasivos por pagar.
	var gastoCOC, gastoSAL, gastoADM, ss, itp, neto int64
	for _, m := range cb.Movimientos {
		switch {
		case m.Cuenta == "61200000" && m.Centro == "COC":
			gastoCOC = m.Debito
		case m.Cuenta == "61200000" && m.Centro == "SAL":
			gastoSAL = m.Debito
		case m.Cuenta == "61200000" && m.Centro == "ADM":
			gastoADM = m.Debito
		case m.Cuenta == "41400000":
			ss = m.Credito
		case m.Cuenta == "41300000":
			itp = m.Credito
		case m.Cuenta == "41500000":
			neto = m.Credito
		}
	}
	if gastoCOC != 420000 || gastoSAL != 310000 || gastoADM != 180000 {
		t.Fatalf("gastos por centro: COC %d, SAL %d, ADM %d", gastoCOC, gastoSAL, gastoADM)
	}
	if ss != 45500 || itp != 91000 || neto != 773500 {
		t.Fatalf("pasivos: SS %d, ITP %d, neto %d", ss, itp, neto)
	}
	// Una nómina contabilizada no se recalcula (libro de solo anexión).
	if _, err := nom.Procesar(ctx(), 2026, 12, "rrhh"); err == nil {
		t.Fatal("se reprocesó una nómina contabilizada")
	}
}

// Escenario 2: "Un cambio de tasa rige desde su fecha de vigencia"
//
//	Dado un cambio de tasa de retención publicado con vigencia desde
//	  2026-12-01
//	Cuando procesa la nómina de "Diciembre"
//	Entonces la nómina usa la tasa nueva
//	Y la nómina de "Noviembre" ya contabilizada permanece intacta
func TestNominaCambioTasaRigeDesdeVigencia(t *testing.T) {
	a, _, _, _, _, _, _, _, _, _, nom, _ := preparar(t)

	// Noviembre contabilizada con la tasa del 5 % (sembrada).
	novAntes, err := a.NominaPorPeriodo(ctx(), 2026, 11)
	if err != nil {
		t.Fatalf("noviembre: %v", err)
	}
	// Cambio de tasa publicado: SS del 5 % (500 pb) al 6 % (600 pb)
	// con vigencia desde 2026-12-01.
	if _, err := nom.PublicarTasa(ctx(), servicios.TasaConceptoEntrada{
		Concepto: "RET-SS", VigenteDesde: "2026-12-01", TasaBP: 600,
		Fuente: "Resolución de ensayo (escenario 2)", Usuario: "rrhh"}); err != nil {
		t.Fatalf("publicar tasa: %v", err)
	}
	// La tasa nueva rige la nómina de Diciembre: 6 % de 9100.00 = 546.00.
	n, err := nom.Procesar(ctx(), 2026, 12, "rrhh")
	if err != nil {
		t.Fatalf("procesar diciembre: %v", err)
	}
	if n.TotalRetenciones != 145600 { // 546.00 (SS) + 910.00 (ITP)
		t.Fatalf("retenciones de diciembre: %s; se esperaban 1456.00 (tasa nueva 6%%)",
			dominio.TextoDesdeCentavos(n.TotalRetenciones))
	}
	// Noviembre permanece intacta: mismas cifras, mismo comprobante.
	novDespues, err := a.NominaPorPeriodo(ctx(), 2026, 11)
	if err != nil {
		t.Fatalf("noviembre: %v", err)
	}
	if novDespues.TotalRetenciones != novAntes.TotalRetenciones ||
		novDespues.TotalDevengado != novAntes.TotalDevengado ||
		novDespues.ComprobanteID != novAntes.ComprobanteID ||
		novDespues.ProcesadaEn != novAntes.ProcesadaEn {
		t.Fatalf("la nómina de noviembre contabilizada cambió: %+v → %+v", novAntes, novDespues)
	}
	// La historia de tasas no se edita: ambas vigencias coexisten.
	tasas, err := a.TasasConcepto(ctx())
	if err != nil {
		t.Fatalf("tasas: %v", err)
	}
	vigencias := 0
	for _, tc := range tasas {
		if tc.Concepto == "RET-SS" {
			vigencias++
		}
	}
	if vigencias != 2 {
		t.Fatalf("historia de tasas de RET-SS: %d vigencias; se esperaban 2", vigencias)
	}
}

// Escenario 3: "Un usuario sin rol de RRHH solo ve totales"
//
//	Dado el usuario "gerente" con el rol "Gerencia"
//	Cuando consulta el reporte de nómina del mes
//	Entonces ve los totales por concepto y centro de costos
//	Y no ve nombres, identidades ni salarios individuales
func TestNominaGerenciaSoloVeTotales(t *testing.T) {
	_, _, _, _, _, _, _, _, _, _, nom, _ := preparar(t)
	n, err := nom.Procesar(ctx(), 2026, 12, "rrhh")
	if err != nil {
		t.Fatalf("procesar: %v", err)
	}
	if _, _, err := nom.Contabilizar(ctx(), n.ID, "rrhh"); err != nil {
		t.Fatalf("contabilizar: %v", err)
	}

	// La Gerencia consulta el reporte: totales por concepto y centro.
	rep, err := nom.Reporte(ctx(), 2026, 12, "gerente")
	if err != nil {
		t.Fatalf("reporte gerencia: %v", err)
	}
	if rep.DetalleIndividual {
		t.Fatal("el reporte marcó detalle individual para la Gerencia")
	}
	if len(rep.Lineas) != 0 {
		t.Fatalf("la Gerencia vio líneas individuales (salarios por trabajador): %+v", rep.Lineas)
	}
	if len(rep.PorConcepto) != 3 || len(rep.PorCentro) != 3 {
		t.Fatalf("totales por concepto/centro incompletos: %+v / %+v", rep.PorConcepto, rep.PorCentro)
	}
	if rep.TotalDevengado != "9100.00" || rep.TotalNeto != "7735.00" {
		t.Fatalf("totales del reporte: %s / %s", rep.TotalDevengado, rep.TotalNeto)
	}
	// Ni nombres ni identidades: nada que descifrar llega a la Gerencia.
	if rep2, _ := nom.Reporte(ctx(), 2026, 12, "gerente"); len(rep2.Lineas) != 0 {
		t.Fatal("la Gerencia recibió identidad de trabajadores")
	}
	// El listado de trabajadores directamente: PERMISO denegado.
	if _, err := nom.Trabajadores(ctx(), "gerente"); err == nil {
		t.Fatal("la Gerencia listó los trabajadores con identidad completa")
	}
	// El rol Nómina sí ve el detalle individual.
	repRRHH, err := nom.Reporte(ctx(), 2026, 12, "rrhh")
	if err != nil {
		t.Fatalf("reporte rrhh: %v", err)
	}
	if !repRRHH.DetalleIndividual || len(repRRHH.Lineas) != 3 {
		t.Fatalf("detalle individual del rol Nómina: %+v", repRRHH.Lineas)
	}
	if repRRHH.Lineas[0].Nombre == "" || !strings.Contains(repRRHH.Lineas[0].Nombre, " ") {
		t.Fatalf("el rol Nómina no vio el nombre descifrado: %+v", repRRHH.Lineas[0])
	}
}

// Escenario 4: "Los datos personales se tratan según la Ley 149/2022"
//
//	Cuando un auditor solicita la exportación de datos personales de
//	  trabajadores
//	Entonces el sistema exige registrar la finalidad del acceso
//	Y la entrega queda en bitácora conforme al principio de mínimo necesario
func TestNominaLey149ExportacionDatos(t *testing.T) {
	a, _, _, _, _, _, _, _, _, _, nom, _ := preparar(t)

	// Sin finalidad el sistema rechaza: la Ley 149 la exige.
	if _, err := nom.ExportarDatos(ctx(), servicios.ExportacionEntrada{
		Finalidad: "corta", Usuario: "marisol"}); err == nil {
		t.Fatal("se admitió una exportación sin finalidad registrada")
	}
	// Un rol sin competencia no puede exportar (mínimo necesario).
	if _, err := nom.ExportarDatos(ctx(), servicios.ExportacionEntrada{
		Finalidad: "revisión interna de gastos", Usuario: "ernesto"}); err == nil {
		t.Fatal("el Contador exportó datos personales de trabajadores")
	}
	// La auditora solicita la exportación CON finalidad.
	res, err := nom.ExportarDatos(ctx(), servicios.ExportacionEntrada{
		Finalidad: "Auditoría anual de nómina para la ONAT (expediente 2026-4471)",
		Usuario:   "marisol"})
	if err != nil {
		t.Fatalf("exportar: %v", err)
	}
	// Principio de mínimo necesario: la entrega lleva la identidad
	// enmascarada y NINGÚN salario individual.
	if registros, _ := res["registros"].(int); registros != 3 {
		t.Fatalf("registros exportados: %v; se esperaban 3", res["registros"])
	}
	if nota, _ := res["nota"].(string); !strings.Contains(nota, "mínimo necesario") {
		t.Fatalf("la entrega no declara el principio de mínimo necesario: %v", res["nota"])
	}
	// La entrega queda en bitácora encadenada (Ley 149/2022).
	bit, err := a.Bitacora(ctx())
	if err != nil {
		t.Fatalf("bitácora: %v", err)
	}
	exportada := false
	for _, e := range bit {
		if e.Accion == "DatosPersonalesExportados" && e.UsuarioID == "marisol" &&
			strings.Contains(e.Detalle, "149/2022") {
			exportada = true
		}
	}
	if !exportada {
		t.Fatal("la exportación no quedó en la bitácora encadenada")
	}
	// Y en el registro de accesos con su finalidad.
	accesos, err := nom.AccesosRegistrados(ctx())
	if err != nil || len(accesos) != 1 {
		t.Fatalf("registro de accesos: %v (%d)", err, len(accesos))
	}
	if accesos[0].Usuario != "marisol" || accesos[0].Registros != 3 ||
		!strings.Contains(accesos[0].Finalidad, "ONAT") {
		t.Fatalf("acceso registrado: %+v", accesos[0])
	}
}

// TestNominaAPIMascaraPorRol — la API aplica el mismo enmascaramiento por
// rol (escenario 3) y el 422/403 canónicos de los demás módulos.
func TestNominaAPIMascaraPorRol(t *testing.T) {
	a, reg, inf, cie, sync, resp, tas, fact, aft, inv, nom, ses := preparar(t)
	web := fstest.MapFS{"index.html": &fstest.MapFile{Data: []byte("<!DOCTYPE html><title>Balanza</title>")}}
	srv := httpapi.Nuevo(a, reg, inf, cie, sync, resp, tas, fact, aft, inv, nom, ses, "test", nil, nil, web)
	ts := httptest.NewServer(srv.Handler())
	defer ts.Close()

	// rrhh procesa y contabiliza diciembre por la API.
	rrhh := entrar(t, ts.URL, "rrhh")
	cod, m := rrhh.hacer(http.MethodPost, "/v1/nomina/procesar", `{"anio":2026,"mes":12}`)
	if cod != http.StatusCreated {
		t.Fatalf("procesar por API: %d %v", cod, m)
	}
	nominaID, _ := m["nomina"].(map[string]any)["id"].(string)
	cod, m = rrhh.hacer(http.MethodPost, "/v1/nomina/"+nominaID+"/contabilizar", `{}`)
	if cod != http.StatusOK || m["estado"] != "Contabilizada" {
		t.Fatalf("contabilizar por API: %d %v", cod, m)
	}
	// La Gerencia consulta el reporte: totales, sin líneas individuales.
	gerente := entrar(t, ts.URL, "gerente")
	cod, m = gerente.hacer(http.MethodGet, "/v1/nomina/reporte?anio=2026&mes=12", "")
	if cod != http.StatusOK {
		t.Fatalf("reporte gerencia: %d %v", cod, m)
	}
	lineas, _ := m["lineas"].([]any)
	if len(lineas) != 0 {
		t.Fatalf("la Gerencia vio salarios individuales por la API: %v", m["lineas"])
	}
	if m["total_devengado"] != "9100.00" {
		t.Fatalf("totales del reporte API: %v", m["total_devengado"])
	}
	// El listado de trabajadores para la Gerencia: 403 PERMISO.
	cod, _ = gerente.hacer(http.MethodGet, "/v1/nomina/trabajadores", "")
	if cod != http.StatusForbidden {
		t.Fatalf("trabajadores para gerencia: %d (se esperaba 403)", cod)
	}
	// El Contador tampoco ve el detalle individual.
	ernesto := entrar(t, ts.URL, "ernesto")
	cod, m = ernesto.hacer(http.MethodGet, "/v1/nomina/reporte?anio=2026&mes=12", "")
	if cod != http.StatusOK {
		t.Fatalf("reporte contador: %d", cod)
	}
	if detalle, _ := m["detalle_individual"].(bool); detalle {
		t.Fatal("el Contador recibió detalle individual de nómina")
	}
	if l2, _ := m["lineas"].([]any); len(l2) != 0 {
		t.Fatal("el Contador recibió líneas individuales de nómina")
	}
	// rrhh sí ve las líneas con nombre descifrado.
	cod, m = rrhh.hacer(http.MethodGet, "/v1/nomina/reporte?anio=2026&mes=12", "")
	if cod != http.StatusOK {
		t.Fatalf("reporte rrhh: %d", cod)
	}
	if l3, _ := m["lineas"].([]any); len(l3) != 3 {
		t.Fatalf("rrhh debía ver 3 líneas individuales: %v", m["lineas"])
	}
	// Exportación por la API: la finalidad es obligatoria (Ley 149/2022).
	marisol := entrar(t, ts.URL, "marisol")
	cod, _ = marisol.hacer(http.MethodPost, "/v1/nomina/exportar-datos", `{"finalidad":"x"}`)
	if cod != http.StatusBadRequest {
		t.Fatalf("exportación sin finalidad: %d (se esperaba 400)", cod)
	}
	cod, m = marisol.hacer(http.MethodPost, "/v1/nomina/exportar-datos",
		`{"finalidad":"Auditoría anual ONAT expediente 2026-4471"}`)
	if cod != http.StatusOK {
		t.Fatalf("exportación válida: %d %v", cod, m)
	}
	if nota, _ := m["nota"].(string); nota == "" || m["registros"] != float64(3) {
		t.Fatalf("exportación mínima necesaria: %v", m)
	}
}
