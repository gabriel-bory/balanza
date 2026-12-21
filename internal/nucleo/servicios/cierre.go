// Servicio de cierre guiado del ejercicio (cierre.feature · RF-011, RN-12).
// Checklist → doce meses con depreciación AFT → cancelación de resultados
// → estados NCIF → congelación con sello encadenado y apertura del año
// siguiente. Cada paso queda en bitácora y en cierre_paso (evidencia).

package servicios

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"strings"
	"time"

	"balanza/internal/nucleo/dominio"
	"balanza/internal/nucleo/puertos"
)

// ---------------------------------------------------------------------------
// Tipos de lectura (GET /v1/ejercicios/{id}/cierre)
// ---------------------------------------------------------------------------

// PasoCierreUI — línea del asistente que la SPA pinta (nombre técnico + título).
type PasoCierreUI struct {
	Nombre string `json:"nombre"`
	Titulo string `json:"titulo"`
	Estado string `json:"estado"` // listo | pendiente
}

// EstadoCierre — lectura canónica del panel de cierre.
type EstadoCierre struct {
	Ejercicio          dominio.Ejercicio   `json:"ejercicio"`
	Periodos           []dominio.Periodo   `json:"periodos"`
	Pendientes         []puertos.Pendiente `json:"pendientes"`
	TotalMesesCerrados int                 `json:"total_meses_cerrados"`
	Pasos              []PasoCierreUI      `json:"pasos"`
}

// EstadosEmitidos — evidencia verificable de los estados NCIF del ejercicio.
type EstadosEmitidos struct {
	EjercicioID string             `json:"ejercicio_id"`
	Anio        int                `json:"anio"`
	Balance     *InformeBalance    `json:"balance"`
	Resultados  *InformeResultados `json:"resultados"`
	Evidencia   string             `json:"evidencia"` // SHA-256 de la serialización canónica
}

// ---------------------------------------------------------------------------
// Servicio
// ---------------------------------------------------------------------------

// Cierre — caso de uso de fin de ejercicio sobre el almacén y el registro.
type Cierre struct {
	almacen  puertos.Almacen
	registro *Registro
}

// NuevoCierre — construye el servicio (hexágono: solo puertos).
func NuevoCierre(a puertos.Almacen, reg *Registro) *Cierre {
	return &Cierre{almacen: a, registro: reg}
}

// nombresMes — español, para descripciones y errores legibles.
var nombresMes = [12]string{
	"enero", "febrero", "marzo", "abril", "mayo", "junio",
	"julio", "agosto", "septiembre", "octubre", "noviembre", "diciembre",
}

// ultimoDiaMes — "2026-02-28"; el día 0 del mes siguiente cae en el último
// día del mes pedido (truqueño pero exacto, también con bisiestos).
func ultimoDiaMes(anio, mes int) string {
	return time.Date(anio, time.Month(mes)+1, 0, 0, 0, 0, 0, time.UTC).Format("2006-01-02")
}

// comprobantesCierreRegistrados — tipo "cierre" ya registrado dentro del mes.
// La cancelación de resultados también es tipo cierre: si existe una, la
// depreciación del mes ya está en el libro (viene incluida allí).
func comprobantesCierreRegistrados(ctx context.Context, a puertos.Almacen, anio, mes int) ([]dominio.Comprobante, error) {
	return a.Comprobantes(ctx, puertos.FiltroComprobantes{
		Tipo:   string(dominio.TCierre),
		Estado: string(dominio.ERegistrado),
		Desde:  fmt.Sprintf("%04d-%02d-01", anio, mes),
		Hasta:  ultimoDiaMes(anio, mes),
	})
}

// ---------------------------------------------------------------------------
// CerrarMes — paso 2 del asistente
// ---------------------------------------------------------------------------

// CerrarMes resuelve la lista de verificación del mes, registra la
// depreciación AFT (libro + submayor, una sola transacción) y bloquea el
// período. La cancelación de resultados generada antes incluye las cuotas
// de diciembre: en ese caso no se duplica nada (la depreciación ya está).
func (s *Cierre) CerrarMes(ctx context.Context, ejercicioID string, mes int, usuario string) error {
	if mes < 1 || mes > 12 {
		return &ErrorPeticion{Mensaje: "indique el mes (1-12)"}
	}
	ej, err := s.almacen.EjercicioPorID(ctx, ejercicioID)
	if err != nil {
		return &ErrorNoEncontrado{Mensaje: "ejercicio no encontrado"}
	}
	if ej.Estado != dominio.EjAbierto {
		return &ErrorEstado{Mensaje: "el ejercicio está congelado: no admite más cierres"}
	}
	u, err := s.almacen.UsuarioPorNombre(ctx, usuario)
	if err != nil {
		return &ErrorNoEncontrado{Mensaje: "usuario no encontrado: " + usuario}
	}
	if u.SoloLectura() {
		return ErrorPermisoAPI(u.Rol)
	}
	var periodo dominio.Periodo
	ps, err := s.almacen.Periodos(ctx, ejercicioID)
	if err != nil {
		return err
	}
	for _, p := range ps {
		if p.Mes == mes {
			periodo = p
			break
		}
	}
	if periodo.ID == "" {
		return &ErrorNoEncontrado{Mensaje: fmt.Sprintf("el ejercicio %d no tiene período para el mes %d", ej.Anio, mes)}
	}
	if periodo.Estado != dominio.Abierto {
		return &ErrorEstado{Mensaje: fmt.Sprintf("el período de %s ya está %s", nombresMes[mes-1], string(periodo.Estado))}
	}
	// Lista de verificación: borradores y conciliaciones bloquean el mes.
	pend, err := s.almacen.PendientesCierre(ctx, ejercicioID, mes)
	if err != nil {
		return err
	}
	if len(pend) > 0 {
		return &ErrorCierrePendientes{Pendientes: pend}
	}
	// Lecturas de contexto ANTES de abrir la transacción.
	activos, err := s.almacen.ActivosFijosVigentes(ctx)
	if err != nil {
		return err
	}
	detalles := DepreciarMes(activos, ej.Anio, mes)
	yaEnLibro := false
	if cbs, err := comprobantesCierreRegistrados(ctx, s.almacen, ej.Anio, mes); err == nil && len(cbs) > 0 {
		yaEnLibro = true
	}
	fecha := ultimoDiaMes(ej.Anio, mes)
	var cb *dominio.Comprobante
	if !yaEnLibro && len(detalles) > 0 {
		movs := make([]dominio.MovimientoEntrada, 0, len(detalles)*2)
		for _, d := range detalles {
			movs = append(movs,
				dominio.MovimientoEntrada{
					Cuenta: d.CuentaGasto, Centro: d.Centro, Moneda: string(dominio.CUP),
					Debito: dominio.TextoDesdeCentavos(d.Cuota),
				},
				dominio.MovimientoEntrada{
					Cuenta: d.CuentaDepAcumulada, Moneda: string(dominio.CUP),
					Credito: dominio.TextoDesdeCentavos(d.Cuota),
				},
			)
		}
		cb, err = s.registro.PrepararParaServicio(ctx, ComprobanteEntrada{
			Tipo: string(dominio.TCierre), Fecha: fecha, Moneda: string(dominio.CUP), Usuario: usuario,
			Descripcion: fmt.Sprintf("Depreciación mensual · mes %d · %d", mes, ej.Anio),
			Movimientos: movs,
		})
		if err != nil {
			return err
		}
	}
	return s.almacen.Tx(ctx, func(tx puertos.AlmacenTx) error {
		if cb != nil {
			if err := s.registro.RegistrarEnTx(ctx, tx, cb); err != nil {
				return err
			}
		}
		if !yaEnLibro {
			for _, d := range detalles {
				if err := tx.ActualizarActivoFijo(ctx, d.ActivoID, "vigente", d.Centro, d.DepAcumulada, ""); err != nil {
					return err
				}
				mov := puertos.MovimientoAFT{
					ID: dominio.NuevoUUID(), ActivoID: d.ActivoID, Tipo: "depreciacion", Fecha: fecha,
					CentroDestino: d.Centro, Importe: d.Cuota, DepAcumulada: d.DepAcumulada,
					Detalle:   fmt.Sprintf("cuota de %s %d", nombresMes[mes-1], ej.Anio),
					UsuarioID: usuario, CreadoEn: ahora(),
				}
				if cb != nil {
					mov.ComprobanteID = cb.ID
				}
				if err := tx.InsertarMovimientoAFT(ctx, mov); err != nil {
					return err
				}
			}
		}
		if err := tx.CambiarEstadoPeriodo(ctx, periodo.ID, dominio.Cerrado); err != nil {
			return err
		}
		evidencia := ""
		if cb != nil {
			evidencia = cb.Etiqueta(ej.Anio)
		}
		if err := tx.InsertarCierrePaso(ctx, ejercicioID, mes, "cerrar_mes", "hecho", evidencia); err != nil {
			return err
		}
		ult, err := bitacoraPrev(ctx, tx)
		if err != nil {
			return err
		}
		ent := dominio.SellarEntrada(ult, ahora(), usuario, "MesCerrado", "periodo", periodo.ID,
			fmt.Sprintf("cierre del mes de %s · ejercicio %d", nombresMes[mes-1], ej.Anio))
		return tx.InsertarBitacora(ctx, &ent)
	})
}

// ---------------------------------------------------------------------------
// Cancelación de resultados — paso 3
// ---------------------------------------------------------------------------

// CancelacionResultados genera EN BORRADOR el comprobante que lleva las
// cuentas 5/6 a cero contra 33100000 (Utilidad del ejercicio). Incluye las
// cuotas de depreciación de diciembre cuando el mes aún no se ha cerrado,
// para que el gasto del año sea completo. El borrador se revisa y se
// registra desde la UI (transición auditada).
func (s *Cierre) CancelacionResultados(ctx context.Context, ejercicioID, usuario string) (*dominio.Comprobante, error) {
	ej, err := s.almacen.EjercicioPorID(ctx, ejercicioID)
	if err != nil {
		return nil, &ErrorNoEncontrado{Mensaje: "ejercicio no encontrado"}
	}
	if ej.Estado != dominio.EjAbierto {
		return nil, &ErrorEstado{Mensaje: "el ejercicio está congelado"}
	}
	u, err := s.almacen.UsuarioPorNombre(ctx, usuario)
	if err != nil {
		return nil, &ErrorNoEncontrado{Mensaje: "usuario no encontrado: " + usuario}
	}
	if u.SoloLectura() {
		return nil, ErrorPermisoAPI(u.Rol)
	}
	// Saldos del año por (cuenta, centro) en clases 5 y 6: el año arranca en
	// cero, así Debe−Haber del rango completo es el saldo final.
	filas, err := s.almacen.SaldosPorCuentaCentro(ctx,
		fmt.Sprintf("%04d-01-01", ej.Anio), fmt.Sprintf("%04d-12-31", ej.Anio), []int{5, 6})
	if err != nil {
		return nil, err
	}
	yaCierre, err := comprobantesCierreRegistrados(ctx, s.almacen, ej.Anio, 12)
	if err != nil {
		return nil, err
	}
	yaEnLibro := len(yaCierre) > 0
	activos, err := s.almacen.ActivosFijosVigentes(ctx)
	if err != nil {
		return nil, err
	}
	detalles := DepreciarMes(activos, ej.Anio, 12)
	movs := make([]dominio.MovimientoEntrada, 0, len(filas)*2+4)
	cuotaDic := map[string]int64{} // "cuenta|centro" → cuota de diciembre aún no registrada
	if !yaEnLibro {
		for _, d := range detalles {
			cuotaDic[d.CuentaGasto+"|"+d.Centro] += d.Cuota
			movs = append(movs,
				dominio.MovimientoEntrada{
					Cuenta: d.CuentaGasto, Centro: d.Centro, Moneda: string(dominio.CUP),
					Debito: dominio.TextoDesdeCentavos(d.Cuota),
				},
				dominio.MovimientoEntrada{
					Cuenta: d.CuentaDepAcumulada, Moneda: string(dominio.CUP),
					Credito: dominio.TextoDesdeCentavos(d.Cuota),
				},
			)
		}
	}
	// Cancelación propiamente dicha: cada (cuenta, centro) de resultado a
	// cero contra 33100000 «Utilidad del ejercicio» (NCIF).
	const cuentaResultado = "33100000"
	var totalGastos, totalIngresos int64
	for _, f := range filas {
		neto := f.Debe - f.Haber + cuotaDic[f.Cuenta+"|"+f.Centro]
		if neto == 0 {
			continue
		}
		if neto > 0 { // gasto con saldo deudor: se cancela al crédito
			totalGastos += neto
			movs = append(movs, dominio.MovimientoEntrada{
				Cuenta: f.Cuenta, Centro: f.Centro, Moneda: string(dominio.CUP),
				Credito: dominio.TextoDesdeCentavos(neto),
			})
		} else { // ingreso con saldo acreedor: se cancela al débito
			totalIngresos += -neto
			movs = append(movs, dominio.MovimientoEntrada{
				Cuenta: f.Cuenta, Centro: f.Centro, Moneda: string(dominio.CUP),
				Debito: dominio.TextoDesdeCentavos(-neto),
			})
		}
	}
	if totalGastos > 0 {
		movs = append(movs, dominio.MovimientoEntrada{
			Cuenta: cuentaResultado, Moneda: string(dominio.CUP),
			Debito: dominio.TextoDesdeCentavos(totalGastos),
		})
	}
	if totalIngresos > 0 {
		movs = append(movs, dominio.MovimientoEntrada{
			Cuenta: cuentaResultado, Moneda: string(dominio.CUP),
			Credito: dominio.TextoDesdeCentavos(totalIngresos),
		})
	}
	if len(movs) == 0 {
		return nil, &ErrorEstado{Mensaje: "no hay saldos de resultado que cancelar"}
	}
	return s.registro.GuardarBorrador(ctx, ComprobanteEntrada{
		Tipo:        string(dominio.TCierre),
		Fecha:       ultimoDiaMes(ej.Anio, 12),
		Moneda:      string(dominio.CUP),
		Usuario:     usuario,
		Descripcion: fmt.Sprintf("Cancelación de resultados del ejercicio %d", ej.Anio),
		Movimientos: movs,
	})
}

// ---------------------------------------------------------------------------
// Estados financieros — paso 4
// ---------------------------------------------------------------------------

// EmitirEstados calcula el balance general y el estado de resultados NCIF
// del ejercicio y sella la evidencia (SHA-256 de la serialización canónica).
func (s *Cierre) EmitirEstados(ctx context.Context, ejercicioID, usuario string) (*EstadosEmitidos, error) {
	ej, err := s.almacen.EjercicioPorID(ctx, ejercicioID)
	if err != nil {
		return nil, &ErrorNoEncontrado{Mensaje: "ejercicio no encontrado"}
	}
	if ej.Estado != dominio.EjAbierto {
		return nil, &ErrorEstado{Mensaje: "el ejercicio está congelado"}
	}
	u, err := s.almacen.UsuarioPorNombre(ctx, usuario)
	if err != nil {
		return nil, &ErrorNoEncontrado{Mensaje: "usuario no encontrado: " + usuario}
	}
	if u.SoloLectura() {
		return nil, ErrorPermisoAPI(u.Rol)
	}
	inf := NuevosInformes(s.almacen)
	hasta := ultimoDiaMes(ej.Anio, 12)
	bal, err := inf.BalanceGeneral(ctx, ejercicioID, hasta)
	if err != nil {
		return nil, err
	}
	res, err := inf.EstadoResultados(ctx, ejercicioID, fmt.Sprintf("%04d-01-01", ej.Anio), hasta)
	if err != nil {
		return nil, err
	}
	cadena := fmt.Sprintf("ejercicio:%d|hasta:%s|cuadra:%t|activo:%d|pasivo:%d|patrimonio:%d|ingresos:%d|gastos:%d|utilidad:%d",
		ej.Anio, hasta, bal.Cuadra, bal.TotalActivo, bal.TotalPasivo, bal.TotalPatrimonio,
		res.TotalIngresos, res.TotalGastos, res.Utilidad)
	suma := sha256.Sum256([]byte(cadena))
	evidencia := hex.EncodeToString(suma[:])
	ev := &EstadosEmitidos{
		EjercicioID: ejercicioID, Anio: ej.Anio, Balance: bal, Resultados: res, Evidencia: evidencia,
	}
	return ev, s.almacen.Tx(ctx, func(tx puertos.AlmacenTx) error {
		if err := tx.InsertarCierrePaso(ctx, ejercicioID, 12, "estados", "hecho", evidencia); err != nil {
			return err
		}
		ult, err := bitacoraPrev(ctx, tx)
		if err != nil {
			return err
		}
		ent := dominio.SellarEntrada(ult, ahora(), usuario, "EstadosEmitidos", "ejercicio", ejercicioID,
			"estados NCIF sellados · evidencia "+evidencia)
		return tx.InsertarBitacora(ctx, &ent)
	})
}

// ---------------------------------------------------------------------------
// Congelación — paso 5 (punto sin retorno)
// ---------------------------------------------------------------------------

// Congelar sella el ejercicio con el hash encadenado de sus comprobantes,
// bloquea sus períodos y abre el ejercicio siguiente con sus doce meses.
// El arrastre contable es implícito en el mayor continuo (ADR-009).
func (s *Cierre) Congelar(ctx context.Context, ejercicioID, usuario string) (string, error) {
	ej, err := s.almacen.EjercicioPorID(ctx, ejercicioID)
	if err != nil {
		return "", &ErrorNoEncontrado{Mensaje: "ejercicio no encontrado"}
	}
	if ej.Estado != dominio.EjAbierto {
		return "", &ErrorEstado{Mensaje: "el ejercicio ya está congelado"}
	}
	u, err := s.almacen.UsuarioPorNombre(ctx, usuario)
	if err != nil {
		return "", &ErrorNoEncontrado{Mensaje: "usuario no encontrado: " + usuario}
	}
	if u.SoloLectura() {
		return "", ErrorPermisoAPI(u.Rol)
	}
	ps, err := s.almacen.Periodos(ctx, ejercicioID)
	if err != nil {
		return "", err
	}
	abiertos := 0
	for _, p := range ps {
		if p.Estado == dominio.Abierto {
			abiertos++
		}
	}
	if abiertos > 0 || len(ps) < 12 {
		return "", &ErrorEstado{Mensaje: fmt.Sprintf("faltan %d meses por cerrar antes de congelar", abiertos)}
	}
	sellos, err := s.almacen.SellosComprobantes(ctx, ejercicioID)
	if err != nil {
		return "", err
	}
	// Sello final: hash encadenado de los sellos de todos los comprobantes.
	base := strings.Join(sellos, "|") + "|" + fmt.Sprintf("ejercicio:%d", ej.Anio)
	suma := sha256.Sum256([]byte(base))
	sello := hex.EncodeToString(suma[:])
	siguiente := ej.Anio + 1
	siguienteID := fmt.Sprintf("e%04d000-0000-7000-8000-000000000001", siguiente)
	return sello, s.almacen.Tx(ctx, func(tx puertos.AlmacenTx) error {
		if err := tx.CambiarEstadoEjercicio(ctx, ejercicioID, dominio.EjCongelado, sello); err != nil {
			return err
		}
		for _, p := range ps {
			if err := tx.CambiarEstadoPeriodo(ctx, p.ID, dominio.Congelado); err != nil {
				return err
			}
		}
		if err := tx.InsertarEjercicio(ctx, dominio.Ejercicio{ID: siguienteID, Anio: siguiente, Estado: dominio.EjAbierto}); err != nil {
			return err
		}
		for mes := 1; mes <= 12; mes++ {
			nuevo := dominio.Periodo{
				ID:          fmt.Sprintf("p%04d%02d-0000-7000-8000-000000000001", siguiente, mes),
				EjercicioID: siguienteID, Mes: mes, Estado: dominio.Abierto,
			}
			if err := tx.InsertarPeriodo(ctx, nuevo); err != nil {
				return err
			}
		}
		if err := tx.InsertarCierrePaso(ctx, ejercicioID, 12, "congelar", "hecho", sello); err != nil {
			return err
		}
		ult, err := bitacoraPrev(ctx, tx)
		if err != nil {
			return err
		}
		ent := dominio.SellarEntrada(ult, ahora(), usuario, "EjercicioCongelado", "ejercicio", ejercicioID,
			"sello final "+sello)
		return tx.InsertarBitacora(ctx, &ent)
	})
}

// ---------------------------------------------------------------------------
// Lectura del asistente
// ---------------------------------------------------------------------------

// Estado devuelve el tablero completo: ejercicio, períodos, pendientes y el
// estado de cada paso del asistente (deriva del dato, no del registro de
// pasos: la bitácora y el libro son la única verdad).
func (s *Cierre) Estado(ctx context.Context, ejercicioID string) (*EstadoCierre, error) {
	ej, err := s.almacen.EjercicioPorID(ctx, ejercicioID)
	if err != nil {
		return nil, &ErrorNoEncontrado{Mensaje: "ejercicio no encontrado"}
	}
	ps, err := s.almacen.Periodos(ctx, ejercicioID)
	if err != nil {
		return nil, err
	}
	pend, err := s.almacen.PendientesCierre(ctx, ejercicioID, 0)
	if err != nil {
		return nil, err
	}
	cerrados := 0
	for _, p := range ps {
		if p.Estado != dominio.Abierto {
			cerrados++
		}
	}
	// ¿Cancelación de resultados ya registrada? (tipo cierre con descripción canónica).
	hayCancelacion := false
	cbs, err := s.almacen.Comprobantes(ctx, puertos.FiltroComprobantes{
		Tipo:   string(dominio.TCierre),
		Estado: string(dominio.ERegistrado),
		Desde:  fmt.Sprintf("%04d-01-01", ej.Anio),
		Hasta:  fmt.Sprintf("%04d-12-31", ej.Anio),
	})
	if err == nil {
		for _, c := range cbs {
			if strings.Contains(c.Descripcion, "Cancelación de resultados") {
				hayCancelacion = true
				break
			}
		}
	}
	// ¿Estados NCIF emitidos? La evidencia vive en la bitácora auditable.
	hayEstados := false
	if bit, err := s.almacen.Bitacora(ctx); err == nil {
		for _, e := range bit {
			if e.Accion == "EstadosEmitidos" {
				hayEstados = true
				break
			}
		}
	}
	listo := func(ok bool) string {
		if ok {
			return "listo"
		}
		return "pendiente"
	}
	if pend == nil {
		pend = []puertos.Pendiente{}
	}
	if ps == nil {
		ps = []dominio.Periodo{}
	}
	return &EstadoCierre{
		Ejercicio: ej, Periodos: ps, Pendientes: pend, TotalMesesCerrados: cerrados,
		Pasos: []PasoCierreUI{
			{Nombre: "checklist", Titulo: "Lista de verificación", Estado: listo(len(pend) == 0)},
			{Nombre: "cerrar_mes", Titulo: "Cerrar los doce meses", Estado: listo(len(ps) > 0 && cerrados >= len(ps))},
			{Nombre: "cancelacion", Titulo: "Cancelación de resultados", Estado: listo(hayCancelacion)},
			{Nombre: "estados", Titulo: "Estados financieros NCIF", Estado: listo(hayEstados)},
			{Nombre: "congelar", Titulo: "Congelar el ejercicio", Estado: listo(ej.Estado == dominio.EjCongelado)},
		},
	}, nil
}

// ---------------------------------------------------------------------------
// Operaciones autorizadas sobre períodos cerrados
// ---------------------------------------------------------------------------

// ReabrirPeriodo — solo Administrador, con motivo auditable en bitácora.
// Un período congelado es irreversible: el ejercicio sellado no se toca.
func (s *Cierre) ReabrirPeriodo(ctx context.Context, periodoID, motivo, usuario string) error {
	u, err := s.almacen.UsuarioPorNombre(ctx, usuario)
	if err != nil {
		return &ErrorNoEncontrado{Mensaje: "usuario no encontrado: " + usuario}
	}
	if u.Rol != "Administrador" {
		return &dominio.ErrorPermiso{Mensaje: "Permiso denegado: la reapertura de períodos exige rol Administrador"}
	}
	motivo = strings.TrimSpace(motivo)
	if motivo == "" {
		return &ErrorPeticion{Mensaje: "indique el motivo: la reapertura queda auditada en bitácora"}
	}
	p, ej, err := s.almacen.PeriodoPorID(ctx, periodoID)
	if err != nil {
		return &ErrorNoEncontrado{Mensaje: "período no encontrado"}
	}
	if ej.Estado != dominio.EjAbierto {
		return &ErrorEstado{Mensaje: "el ejercicio está congelado: la reapertura es imposible"}
	}
	if p.Estado == dominio.Abierto {
		return &ErrorEstado{Mensaje: "el período ya está abierto"}
	}
	return s.almacen.Tx(ctx, func(tx puertos.AlmacenTx) error {
		if err := tx.CambiarEstadoPeriodo(ctx, periodoID, dominio.Abierto); err != nil {
			return err
		}
		ult, err := bitacoraPrev(ctx, tx)
		if err != nil {
			return err
		}
		ent := dominio.SellarEntrada(ult, ahora(), usuario, "PeriodoReabierto", "periodo", periodoID, motivo)
		return tx.InsertarBitacora(ctx, &ent)
	})
}

// ClasificarConciliacion resuelve una diferencia bancaria del checklist.
func (s *Cierre) ClasificarConciliacion(ctx context.Context, conciliacionID, usuario string) error {
	if _, err := s.almacen.UsuarioPorNombre(ctx, usuario); err != nil {
		return &ErrorNoEncontrado{Mensaje: "usuario no encontrado: " + usuario}
	}
	return s.almacen.Tx(ctx, func(tx puertos.AlmacenTx) error {
		if err := tx.ClasificarConciliacion(ctx, conciliacionID); err != nil {
			return err
		}
		ult, err := bitacoraPrev(ctx, tx)
		if err != nil {
			return err
		}
		ent := dominio.SellarEntrada(ult, ahora(), usuario, "ConciliacionClasificada",
			"conciliacion", conciliacionID, "diferencia bancaria resuelta")
		return tx.InsertarBitacora(ctx, &ent)
	})
}
