package servicios

// Servicio de Nómina cubana con conceptos parametrizables y protección de
// datos personales (nomina.feature · RF-015, RF-016, RF-017, RN-11,
// Ley 149/2022). La identidad de los trabajadores viaja cifrada (AES-256-GCM
// del adaptador seg a través del puerto Cifrador); el desglose por concepto
// nunca contiene datos personales. El enmascaramiento por rol vive aquí:
// solo el rol Nómina ve nombres, identidades y salarios individuales.

import (
	"context"
	"fmt"
	"sort"
	"strings"

	"balanza/internal/nucleo/dominio"
	"balanza/internal/nucleo/puertos"
)

// CuentaNominasPorPagar — pasivo del neto a pagar (mapa contable de nómina).
const CuentaNominasPorPagar = "41500000"

// Nomina — servicio del módulo de nómina.
type Nomina struct {
	almacen  puertos.Almacen
	registro *Registro
	cifrador puertos.Cifrador
}

// NuevaNomina construye el servicio con sus puertos (cifrador de datos
// personales en reposo, Ley 149/2022).
func NuevaNomina(a puertos.Almacen, r *Registro, c puertos.Cifrador) *Nomina {
	return &Nomina{almacen: a, registro: r, cifrador: c}
}

// TrabajadorEntrada — alta de un trabajador (identidad en claro solo aquí).
type TrabajadorEntrada struct {
	Codigo        string `json:"codigo"`
	Nombre        string `json:"nombre"` // se cifra antes de tocar el almacén
	CI            string `json:"ci"`     // carne de identidad: cifrada en reposo
	Cargo         string `json:"cargo"`
	Centro        string `json:"centro"`
	SalarioBasico string `json:"salario_basico"` // "4200.00" CUP
	Usuario       string `json:"usuario"`
}

// TasaConceptoEntrada — publicación de una tasa de concepto con vigencia (RN-11).
type TasaConceptoEntrada struct {
	Concepto     string `json:"concepto"`
	VigenteDesde string `json:"vigente_desde"`
	TasaBP       int64  `json:"tasa_bp"` // 500 pb = 5,00 %
	Fuente       string `json:"fuente"`  // "Resolución X", "Gaceta…"
	Usuario      string `json:"usuario"`
}

// ExportacionEntrada — solicitud de datos personales con finalidad (Ley 149).
type ExportacionEntrada struct {
	Finalidad string `json:"finalidad"`
	Usuario   string `json:"usuario"`
}

// TrabajadorVista — proyección para la API con el nivel de detalle que el rol
// autoriza (Ley 149/2022): la identidad solo viaja para el rol Nómina.
type TrabajadorVista struct {
	ID      string `json:"id"`
	Codigo  string `json:"codigo"`
	Nombre  string `json:"nombre"`
	CI      string `json:"ci"`
	Cargo   string `json:"cargo"`
	Centro  string `json:"centro"`
	Salario string `json:"salario_basico"`
	Estado  string `json:"estado"`
}

// LineaReporte — línea del reporte con datos individuales (solo rol Nómina).
type LineaReporte struct {
	Trabajador  string `json:"trabajador"`
	Codigo      string `json:"codigo"`
	Nombre      string `json:"nombre"`
	Centro      string `json:"centro"`
	Devengado   string `json:"devengado"`
	Retenciones string `json:"retenciones"`
	Neto        string `json:"neto"`
	Conceptos   string `json:"conceptos"`
}

// TotalConcepto — total por concepto del catálogo firmado.
type TotalConcepto struct {
	Codigo  string `json:"codigo"`
	Nombre  string `json:"nombre"`
	Tipo    string `json:"tipo"`
	Importe string `json:"importe"`
}

// TotalCentro — total devengado por centro de costo.
type TotalCentro struct {
	Centro    string `json:"centro"`
	Devengado string `json:"devengado"`
}

// ReporteNomina — reporte del período con enmascaramiento por rol: sin el rol
// Nómina no hay líneas individuales ni identidad alguna (escenario 3).
type ReporteNomina struct {
	ID                string          `json:"id"` // identificador de la nómina (para contabilizar)
	Anio              int             `json:"anio"`
	Mes               int             `json:"mes"`
	Estado            string          `json:"estado"`
	TotalDevengado    string          `json:"total_devengado"`
	TotalRetenciones  string          `json:"total_retenciones"`
	TotalNeto         string          `json:"total_neto"`
	PorConcepto       []TotalConcepto `json:"por_concepto"`
	PorCentro         []TotalCentro   `json:"por_centro"`
	Lineas            []LineaReporte  `json:"lineas"` // vacío si el rol no es Nómina
	DetalleIndividual bool            `json:"detalle_individual"`
	ComprobanteID     string          `json:"comprobante_id"`
}

// ---------------------------------------------------------------------------
// Trabajadores (identidad cifrada en reposo)
// ---------------------------------------------------------------------------

// AltaTrabajador — rol Nómina: cifra nombre y CI ANTES de persistirlos.
func (s *Nomina) AltaTrabajador(ctx context.Context, e TrabajadorEntrada) (*TrabajadorVista, error) {
	u, err := s.almacen.UsuarioPorNombre(ctx, e.Usuario)
	if err != nil {
		return nil, &ErrorPeticion{Mensaje: "usuario desconocido: " + e.Usuario}
	}
	if !u.PuedeNomina() {
		s.registro.registrarDenegacion(ctx, e.Usuario, "alta de trabajador")
		return nil, ErrorPermisoAPI(u.Rol)
	}
	codigo := dominio.NormalizarCodigo(e.Codigo)
	if codigo == "" || strings.TrimSpace(e.Nombre) == "" {
		return nil, &ErrorPeticion{Mensaje: "código y nombre del trabajador son obligatorios"}
	}
	ci := strings.TrimSpace(e.CI)
	if len(ci) != 11 {
		return nil, &ErrorPeticion{Mensaje: "la carne de identidad debe tener 11 dígitos"}
	}
	for _, c := range ci {
		if c < '0' || c > '9' {
			return nil, &ErrorPeticion{Mensaje: "la carne de identidad solo admite dígitos"}
		}
	}
	salario, err := dominio.CentavosDesdeTexto(e.SalarioBasico)
	if err != nil || salario <= 0 {
		return nil, &ErrorPeticion{Mensaje: "salario básico inválido: " + e.SalarioBasico}
	}
	existentes, err := s.almacen.Trabajadores(ctx)
	if err != nil {
		return nil, err
	}
	for _, t := range existentes {
		if t.Codigo == codigo {
			return nil, dominio.ErrTrabajadorDuplicado(codigo)
		}
	}
	nombreCifrado, err := s.cifrador.Cifrar(strings.TrimSpace(e.Nombre))
	if err != nil {
		return nil, err
	}
	ciCifrada, err := s.cifrador.Cifrar(ci)
	if err != nil {
		return nil, err
	}
	tr := puertos.Trabajador{
		ID: dominio.NuevoUUID(), Codigo: codigo, NombreCifrado: nombreCifrado,
		CICifrada: ciCifrada, Cargo: strings.TrimSpace(e.Cargo), Centro: e.Centro,
		SalarioBasico: salario, Estado: "activo", CreadoEn: ahora(),
	}
	if err := s.almacen.Tx(ctx, func(tx puertos.AlmacenTx) error {
		return tx.InsertarTrabajador(ctx, tr)
	}); err != nil {
		return nil, err
	}
	return &TrabajadorVista{ID: tr.ID, Codigo: tr.Codigo, Nombre: strings.TrimSpace(e.Nombre),
		CI: ci, Cargo: tr.Cargo, Centro: tr.Centro,
		Salario: dominio.TextoDesdeCentavos(salario), Estado: tr.Estado}, nil
}

// Trabajadores — solo el rol Nómina ve la identidad completa (descifrada).
func (s *Nomina) Trabajadores(ctx context.Context, usuario string) ([]TrabajadorVista, error) {
	u, err := s.almacen.UsuarioPorNombre(ctx, usuario)
	if err != nil {
		return nil, &ErrorPeticion{Mensaje: "usuario desconocido: " + usuario}
	}
	if !u.VeNominaIndividual() {
		s.registro.registrarDenegacion(ctx, usuario, "listado de trabajadores")
		return nil, ErrorPermisoAPI(u.Rol)
	}
	trs, err := s.almacen.Trabajadores(ctx)
	if err != nil {
		return nil, err
	}
	out := make([]TrabajadorVista, 0, len(trs))
	for _, t := range trs {
		nombre, errN := s.cifrador.Descifrar(t.NombreCifrado)
		ci, errC := s.cifrador.Descifrar(t.CICifrada)
		if errN != nil || errC != nil {
			return nil, fmt.Errorf("descifrando la identidad del trabajador %s: %w", t.Codigo, errN)
		}
		out = append(out, TrabajadorVista{ID: t.ID, Codigo: t.Codigo, Nombre: nombre, CI: ci,
			Cargo: t.Cargo, Centro: t.Centro,
			Salario: dominio.TextoDesdeCentavos(t.SalarioBasico), Estado: t.Estado})
	}
	return out, nil
}

// ---------------------------------------------------------------------------
// Catálogo firmado: conceptos y tasas con vigencia (RN-11)
// ---------------------------------------------------------------------------

// PublicarTasa — rol Nómina o Administrador: publica la nueva tasa con su
// fecha de vigencia; la historia nunca se edita (escenario 2 del feature).
func (s *Nomina) PublicarTasa(ctx context.Context, e TasaConceptoEntrada) (*puertos.TasaConcepto, error) {
	u, err := s.almacen.UsuarioPorNombre(ctx, e.Usuario)
	if err != nil {
		return nil, &ErrorPeticion{Mensaje: "usuario desconocido: " + e.Usuario}
	}
	if !u.PuedeNomina() && !u.EsAdmin() {
		s.registro.registrarDenegacion(ctx, e.Usuario, "publicación de tasa de nómina")
		return nil, ErrorPermisoAPI(u.Rol)
	}
	if _, err := s.almacen.ConceptoPorCodigo(ctx, dominio.NormalizarCodigo(e.Concepto)); err != nil {
		return nil, dominio.ErrConceptoNoEncontrado(e.Concepto)
	}
	if !dominio.FechaValidaISO(e.VigenteDesde) {
		return nil, &ErrorPeticion{Mensaje: "fecha de vigencia inválida " + e.VigenteDesde + " (use AAAA-MM-DD)"}
	}
	if e.TasaBP < 0 || e.TasaBP > dominio.PuntosBasicosPorUnidad {
		return nil, &ErrorPeticion{Mensaje: "la tasa debe estar entre 0 y 10000 puntos básicos"}
	}
	concepto := dominio.NormalizarCodigo(e.Concepto)
	tc := puertos.TasaConcepto{
		ID: dominio.NuevoUUID(), Concepto: concepto,
		VigenteDesde: e.VigenteDesde, TasaBP: e.TasaBP, CreadoEn: ahora(),
		Firma: dominio.HashSHA256(fmt.Sprintf("tasa|%s|%s|%d|%s", concepto, e.VigenteDesde, e.TasaBP, e.Fuente)),
	}
	if err := s.almacen.Tx(ctx, func(tx puertos.AlmacenTx) error {
		return tx.InsertarTasaConcepto(ctx, tc)
	}); err != nil {
		return nil, err
	}
	return &tc, nil
}

// ---------------------------------------------------------------------------
// Procesar y contabilizar (escenario 1)
// ---------------------------------------------------------------------------

// Procesar — rol Nómina: calcula la nómina del período con las tasas del
// catálogo vigentes al mes (FechaVigenciaNomina = último día del período,
// escenario 2). Deja la nómina en estado "procesada", sin asiento.
func (s *Nomina) Procesar(ctx context.Context, anio, mes int, usuario string) (*puertos.Nomina, error) {
	u, err := s.almacen.UsuarioPorNombre(ctx, usuario)
	if err != nil {
		return nil, &ErrorPeticion{Mensaje: "usuario desconocido: " + usuario}
	}
	if !u.PuedeNomina() {
		s.registro.registrarDenegacion(ctx, usuario, "procesar nómina")
		return nil, ErrorPermisoAPI(u.Rol)
	}
	if mes < 1 || mes > 12 {
		return nil, &ErrorPeticion{Mensaje: "el mes debe estar entre 1 y 12"}
	}
	// Período del calendario contable.
	per, ej, err := s.almacen.PeriodoPorFecha(ctx, fmt.Sprintf("%04d-%02d-01", anio, mes))
	if err != nil {
		return nil, dominio.ErrPeriodo()
	}
	conceptos, err := s.almacen.ConceptosNomina(ctx)
	if err != nil {
		return nil, err
	}
	if len(conceptos) == 0 {
		return nil, dominio.ErrConceptoNoEncontrado("(catálogo vacío)")
	}
	trabajadores, err := s.almacen.Trabajadores(ctx)
	if err != nil {
		return nil, err
	}
	fechaVigencia := dominio.FechaVigenciaNomina(anio, mes)
	var lineas []puertos.LineaNomina
	var totalDev, totalRet int64
	nominaID := dominio.NuevoUUID()
	for _, t := range trabajadores {
		if t.Estado != "activo" {
			continue
		}
		devengado := int64(0)
		retenciones := int64(0)
		desglose := map[string]int64{}
		for _, c := range conceptos {
			tc, errT := s.almacen.TasaConceptoVigente(ctx, c.Codigo, fechaVigencia)
			if errT != nil {
				return nil, dominio.ErrTasaConcepto(c.Codigo, fechaVigencia)
			}
			importe := dominio.AplicarTasa(t.SalarioBasico, tc.TasaBP)
			if importe == 0 {
				continue
			}
			desglose[c.Codigo] = importe
			if c.Tipo == string(dominio.Devengo) {
				devengado += importe
			} else {
				retenciones += importe
			}
		}
		neto, errN := dominio.TotalNomina(devengado, retenciones)
		if errN != nil {
			return nil, errN
		}
		totalDev += devengado
		totalRet += retenciones
		lineas = append(lineas, puertos.LineaNomina{
			ID: dominio.NuevoUUID(), NominaID: nominaID, TrabajadorID: t.ID,
			Centro: t.Centro, Devengado: devengado, Retenciones: retenciones, Neto: neto,
			Detalle: detalleConceptos(desglose),
		})
	}
	if len(lineas) == 0 {
		return nil, dominio.ErrTrabajadorNoEncontrado("(sin trabajadores activos)")
	}
	// Nómina previa: contabilizada es inmutable (noviembre intacta); procesada
	// se recalcula (reproceso del período).
	anterior, errA := s.almacen.NominaPorPeriodo(ctx, anio, mes)
	reemplaza := false
	if errA == nil {
		if anterior.Estado == string(dominio.NomContabilizada) {
			return nil, dominio.ErrNominaEstado(anterior.Estado, "reproceso")
		}
		nominaID = anterior.ID
		reemplaza = true
	}
	n := &puertos.Nomina{
		ID: nominaID, EjercicioID: ej.ID, PeriodoID: per.ID, Anio: anio, Mes: mes,
		Estado: string(dominio.NomProcesada), TotalDevengado: totalDev,
		TotalRetenciones: totalRet, TotalNeto: totalDev - totalRet,
		ProcesadaPor: usuario, ProcesadaEn: ahora(),
	}
	if reemplaza {
		err = s.almacen.Tx(ctx, func(tx puertos.AlmacenTx) error {
			return tx.ReemplazarNomina(ctx, n, lineas)
		})
	} else {
		err = s.almacen.Tx(ctx, func(tx puertos.AlmacenTx) error {
			return tx.InsertarNomina(ctx, n, lineas)
		})
	}
	if err != nil {
		return nil, err
	}
	return n, nil
}

// Contabilizar — rol Nómina: aprueba la nómina procesada y emite el
// comprobante con gastos por centro de costo y pasivos por pagar. Atómico.
func (s *Nomina) Contabilizar(ctx context.Context, nominaID, usuario string) (*puertos.Nomina, *dominio.Comprobante, error) {
	u, err := s.almacen.UsuarioPorNombre(ctx, usuario)
	if err != nil {
		return nil, nil, &ErrorPeticion{Mensaje: "usuario desconocido: " + usuario}
	}
	if !u.PuedeNomina() {
		s.registro.registrarDenegacion(ctx, usuario, "contabilizar nómina")
		return nil, nil, ErrorPermisoAPI(u.Rol)
	}
	n, err := s.almacen.NominaPorID(ctx, nominaID)
	if err != nil {
		return nil, nil, dominio.ErrNominaPorID(nominaID)
	}
	if n.Estado != string(dominio.NomProcesada) {
		return nil, nil, dominio.ErrNominaEstado(n.Estado, "contabilización")
	}
	lineas, err := s.almacen.LineasNomina(ctx, n.ID)
	if err != nil {
		return nil, nil, err
	}
	conceptos, err := s.almacen.ConceptosNomina(ctx)
	if err != nil {
		return nil, nil, err
	}
	porCodigo := map[string]puertos.ConceptoNomina{}
	for _, c := range conceptos {
		porCodigo[c.Codigo] = c
	}
	// Gasto por (cuenta, centro) según los devengos; pasivos por retención.
	gastoPor := map[string]int64{}  // "cuenta|centro" → importe
	pasivoPor := map[string]int64{} // cuenta → importe
	for _, l := range lineas {
		for parte := range strings.SplitSeq(l.Detalle, ";") {
			if parte == "" {
				continue
			}
			kv := strings.SplitN(parte, "=", 2)
			if len(kv) != 2 {
				continue
			}
			importe, errI := dominio.CentavosDesdeTexto(kv[1])
			if errI != nil {
				continue
			}
			c, ok := porCodigo[kv[0]]
			if !ok {
				continue
			}
			if c.Tipo == string(dominio.Devengo) {
				gastoPor[c.CuentaGasto+"|"+l.Centro] += importe
			} else {
				pasivoPor[c.CuentaPasivo] += importe
			}
		}
	}
	claves := make([]string, 0, len(gastoPor))
	for k := range gastoPor {
		claves = append(claves, k)
	}
	sort.Strings(claves)
	movs := make([]dominio.MovimientoEntrada, 0, len(claves)+len(pasivoPor)+1)
	for _, k := range claves {
		cuenta, centro, _ := strings.Cut(k, "|")
		movs = append(movs, dominio.MovimientoEntrada{Cuenta: cuenta, Centro: centro,
			Moneda: string(dominio.CUP), Debito: dominio.TextoDesdeCentavos(gastoPor[k])})
	}
	for _, cuenta := range sortedKeys(pasivoPor) {
		movs = append(movs, dominio.MovimientoEntrada{Cuenta: cuenta, Moneda: string(dominio.CUP),
			Credito: dominio.TextoDesdeCentavos(pasivoPor[cuenta])})
	}
	movs = append(movs, dominio.MovimientoEntrada{Cuenta: CuentaNominasPorPagar,
		Moneda: string(dominio.CUP), Credito: dominio.TextoDesdeCentavos(n.TotalNeto)})
	cb, err := s.registro.PrepararParaServicio(ctx, ComprobanteEntrada{
		Tipo:  string(dominio.TOperaciones),
		Fecha: fmt.Sprintf("%04d-%02d-28", n.Anio, n.Mes), Usuario: usuario,
		Descripcion: fmt.Sprintf("Nómina de %s %d · %d trabajadores · devengado %s · neto %s",
			nombreMes(n.Mes), n.Anio, len(lineas),
			dominio.TextoDesdeCentavos(n.TotalDevengado), dominio.TextoDesdeCentavos(n.TotalNeto)),
		Movimientos: movs,
	})
	if err != nil {
		return nil, nil, err
	}
	err = s.almacen.Tx(ctx, func(tx puertos.AlmacenTx) error {
		if err := s.registro.RegistrarEnTx(ctx, tx, cb); err != nil {
			return err
		}
		if err := tx.ActualizarNominaContabilizada(ctx, n.ID, string(dominio.NomContabilizada), cb.ID); err != nil {
			return err
		}
		ult, errB := bitacoraPrev(ctx, tx)
		if errB != nil {
			return errB
		}
		ent := dominio.SellarEntrada(ult, ahora(), usuario, "NominaContabilizada", "nomina", n.ID,
			fmt.Sprintf(`{"anio":%d,"mes":%d,"devengado":"%s","neto":"%s","comprobante":"%s"}`,
				n.Anio, n.Mes, dominio.TextoDesdeCentavos(n.TotalDevengado),
				dominio.TextoDesdeCentavos(n.TotalNeto), cb.ID))
		return tx.InsertarBitacora(ctx, &ent)
	})
	if err != nil {
		return nil, nil, err
	}
	n.Estado = string(dominio.NomContabilizada)
	n.ComprobanteID = cb.ID
	return &n, cb, nil
}

// ---------------------------------------------------------------------------
// Reporte con enmascaramiento por rol (escenario 3)
// ---------------------------------------------------------------------------

// Reporte — totales por concepto y centro para todos los roles; líneas con
// nombres, identidades y salarios individuales SOLO para el rol Nómina.
func (s *Nomina) Reporte(ctx context.Context, anio, mes int, usuario string) (*ReporteNomina, error) {
	u, err := s.almacen.UsuarioPorNombre(ctx, usuario)
	if err != nil {
		return nil, &ErrorPeticion{Mensaje: "usuario desconocido: " + usuario}
	}
	n, err := s.almacen.NominaPorPeriodo(ctx, anio, mes)
	if err != nil {
		return nil, &ErrorNoEncontrado{Mensaje: fmt.Sprintf("no existe nómina de %d-%02d", anio, mes)}
	}
	lineas, err := s.almacen.LineasNomina(ctx, n.ID)
	if err != nil {
		return nil, err
	}
	conceptos, err := s.almacen.ConceptosNomina(ctx)
	if err != nil {
		return nil, err
	}
	porCodigo := map[string]puertos.ConceptoNomina{}
	for _, c := range conceptos {
		porCodigo[c.Codigo] = c
	}
	r := &ReporteNomina{ID: n.ID, Anio: anio, Mes: mes, Estado: n.Estado, ComprobanteID: n.ComprobanteID,
		TotalDevengado:   dominio.TextoDesdeCentavos(n.TotalDevengado),
		TotalRetenciones: dominio.TextoDesdeCentavos(n.TotalRetenciones),
		TotalNeto:        dominio.TextoDesdeCentavos(n.TotalNeto),
		PorConcepto:      []TotalConcepto{}, PorCentro: []TotalCentro{}, Lineas: []LineaReporte{},
		DetalleIndividual: u.VeNominaIndividual(),
	}
	porConcepto := map[string]int64{}
	porCentro := map[string]int64{}
	for _, l := range lineas {
		porCentro[l.Centro] += l.Devengado
		for parte := range strings.SplitSeq(l.Detalle, ";") {
			if parte == "" {
				continue
			}
			kv := strings.SplitN(parte, "=", 2)
			if len(kv) != 2 {
				continue
			}
			importe, errI := dominio.CentavosDesdeTexto(kv[1])
			if errI != nil {
				continue
			}
			porConcepto[kv[0]] += importe
		}
	}
	for _, codigo := range sortedKeys(porConcepto) {
		c := porCodigo[codigo]
		r.PorConcepto = append(r.PorConcepto, TotalConcepto{Codigo: codigo, Nombre: c.Nombre,
			Tipo: c.Tipo, Importe: dominio.TextoDesdeCentavos(porConcepto[codigo])})
	}
	for _, centro := range sortedKeys(porCentro) {
		r.PorCentro = append(r.PorCentro, TotalCentro{Centro: centro,
			Devengado: dominio.TextoDesdeCentavos(porCentro[centro])})
	}
	// Enmascaramiento por rol: fuera del rol Nómina no hay líneas individuales.
	if !u.VeNominaIndividual() {
		return r, nil
	}
	for _, l := range lineas {
		t, errT := s.almacen.TrabajadorPorID(ctx, l.TrabajadorID)
		if errT != nil {
			continue
		}
		nombre, _ := s.cifrador.Descifrar(t.NombreCifrado)
		r.Lineas = append(r.Lineas, LineaReporte{Trabajador: t.ID, Codigo: t.Codigo, Nombre: nombre,
			Centro: l.Centro, Devengado: dominio.TextoDesdeCentavos(l.Devengado),
			Retenciones: dominio.TextoDesdeCentavos(l.Retenciones),
			Neto:        dominio.TextoDesdeCentavos(l.Neto), Conceptos: l.Detalle})
	}
	return r, nil
}

// ---------------------------------------------------------------------------
// Exportación de datos personales (Ley 149/2022, escenario 4)
// ---------------------------------------------------------------------------

// ExportarDatos — Auditor/Administrador: exige finalidad, entrega el mínimo
// necesario (identidad enmascarada, sin salarios individuales) y registra el
// acceso en nom_acceso_datos + bitácora encadenada.
func (s *Nomina) ExportarDatos(ctx context.Context, e ExportacionEntrada) (map[string]any, error) {
	u, err := s.almacen.UsuarioPorNombre(ctx, e.Usuario)
	if err != nil {
		return nil, &ErrorPeticion{Mensaje: "usuario desconocido: " + e.Usuario}
	}
	if !u.PuedeExportarDatos() {
		s.registro.registrarDenegacion(ctx, e.Usuario, "exportación de datos personales")
		return nil, ErrorPermisoAPI(u.Rol)
	}
	finalidad := strings.TrimSpace(e.Finalidad)
	if len(finalidad) < 10 {
		return nil, &ErrorPeticion{Mensaje: "la Ley 149/2022 exige registrar una finalidad del acceso (mínimo 10 caracteres)"}
	}
	trabajadores, err := s.almacen.Trabajadores(ctx)
	if err != nil {
		return nil, err
	}
	type filaExport struct {
		Codigo string `json:"codigo"`
		Nombre string `json:"nombre"` // ENMASCARADO: mínimo necesario
		CI     string `json:"ci"`     // ENMASCARADA
		Cargo  string `json:"cargo"`
		Centro string `json:"centro"`
	}
	filas := make([]filaExport, 0, len(trabajadores))
	porCentro := map[string][]int64{}
	for _, t := range trabajadores {
		nombre, errN := s.cifrador.Descifrar(t.NombreCifrado)
		if errN != nil {
			return nil, errN
		}
		ci, errC := s.cifrador.Descifrar(t.CICifrada)
		if errC != nil {
			return nil, errC
		}
		filas = append(filas, filaExport{Codigo: t.Codigo,
			Nombre: dominio.EnmascararNombre(nombre), CI: dominio.EnmascararCI(ci),
			Cargo: t.Cargo, Centro: t.Centro})
		if t.Estado == "activo" {
			porCentro[t.Centro] = append(porCentro[t.Centro], t.SalarioBasico)
		}
	}
	// Agregados por centro (sin salarios individuales: mínimo necesario).
	agregados := map[string]string{}
	for centro, salarios := range porCentro {
		var suma int64
		for _, v := range salarios {
			suma += v
		}
		agregados[centro] = dominio.TextoDesdeCentavos(suma / int64(len(salarios)))
	}
	// La entrega queda registrada: Ley 149/2022 (finalidad + volumen).
	acc := puertos.AccesoDatos{ID: dominio.NuevoUUID(), Usuario: e.Usuario,
		Finalidad: finalidad, Registros: len(filas), CreadoEn: ahora()}
	err = s.almacen.Tx(ctx, func(tx puertos.AlmacenTx) error {
		if err := tx.InsertarAccesoDatos(ctx, acc); err != nil {
			return err
		}
		ult, errB := bitacoraPrev(ctx, tx)
		if errB != nil {
			return errB
		}
		ent := dominio.SellarEntrada(ult, ahora(), e.Usuario, "DatosPersonalesExportados",
			"nomina", acc.ID, fmt.Sprintf(`{"ley":"149/2022","finalidad":"%s","registros":%d}`,
				finalidad, len(filas)))
		return tx.InsertarBitacora(ctx, &ent)
	})
	if err != nil {
		return nil, err
	}
	return map[string]any{
		"ley": "149/2022", "finalidad": finalidad, "registros": len(filas),
		"trabajadores": filas, "salario_promedio_por_centro": agregados,
		"nota": "identidad enmascarada y salarios omitidos: principio de mínimo necesario",
	}, nil
}

// ---------------------------------------------------------------------------
// Lecturas
// ---------------------------------------------------------------------------

// NominaDelPeriodo — estado de la nómina del mes (para la UI).
func (s *Nomina) NominaDelPeriodo(ctx context.Context, anio, mes int) (*puertos.Nomina, error) {
	n, err := s.almacen.NominaPorPeriodo(ctx, anio, mes)
	if err != nil {
		return nil, &ErrorNoEncontrado{Mensaje: fmt.Sprintf("no existe nómina de %d-%02d", anio, mes)}
	}
	return &n, nil
}

// Conceptos — catálogo de conceptos con su tasa vigente a la fecha dada.
func (s *Nomina) Conceptos(ctx context.Context, fecha string) ([]map[string]any, error) {
	conceptos, err := s.almacen.ConceptosNomina(ctx)
	if err != nil {
		return nil, err
	}
	out := make([]map[string]any, 0, len(conceptos))
	for _, c := range conceptos {
		tasa := ""
		if tc, errT := s.almacen.TasaConceptoVigente(ctx, c.Codigo, fecha); errT == nil {
			tasa = fmt.Sprintf("%.2f%%", float64(tc.TasaBP)/100)
		}
		out = append(out, map[string]any{"codigo": c.Codigo, "nombre": c.Nombre,
			"tipo": c.Tipo, "cuenta_gasto": c.CuentaGasto, "cuenta_pasivo": c.CuentaPasivo,
			"tasa_vigente": tasa, "firma": c.Firma[:16] + "…"})
	}
	return out, nil
}

// AccesosRegistrados — Ley 149/2022: trazabilidad de exportaciones.
func (s *Nomina) AccesosRegistrados(ctx context.Context) ([]puertos.AccesoDatos, error) {
	return s.almacen.AccesosDatosPersonales(ctx)
}

// ───────── helpers del módulo ─────────

// detalleConceptos — desglose "CODIGO=importe;…" sin datos personales.
func detalleConceptos(conceptos map[string]int64) string {
	claves := make([]string, 0, len(conceptos))
	for k := range conceptos {
		claves = append(claves, k)
	}
	sort.Strings(claves)
	partes := make([]string, 0, len(claves))
	for _, k := range claves {
		partes = append(partes, fmt.Sprintf("%s=%s", k, dominio.TextoDesdeCentavos(conceptos[k])))
	}
	return strings.Join(partes, ";")
}

// sortedKeys — claves ordenadas de un mapa int64 (orden estable en reportes).
func sortedKeys(m map[string]int64) []string {
	ks := make([]string, 0, len(m))
	for k := range m {
		ks = append(ks, k)
	}
	sort.Strings(ks)
	return ks
}

// nombreMes — enero…diciembre (compartido con la UI).
func nombreMes(m int) string {
	nombres := []string{"", "Enero", "Febrero", "Marzo", "Abril", "Mayo", "Junio",
		"Julio", "Agosto", "Septiembre", "Octubre", "Noviembre", "Diciembre"}
	if m >= 1 && m <= 12 {
		return nombres[m]
	}
	return "?"
}
