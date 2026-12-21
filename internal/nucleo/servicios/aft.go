// Servicio de Activos Fijos Tangibles (activos_fijos.feature · RF-018, RN-09).
//
// Cada operación (alta, traslado, baja) escribe libro + submayor en UNA
// transacción atómica (AlmacenTx): o queda todo, o no queda nada. El motor
// puro DepreciarMes alimenta el cierre mensual y la baja liquida la
// depreciación final pendiente del activo.
package servicios

import (
	"context"
	"fmt"
	"strings"

	"balanza/internal/nucleo/dominio"
	"balanza/internal/nucleo/puertos"
)

// ---------------------------------------------------------------------------
// Entradas y vistas del módulo
// ---------------------------------------------------------------------------

// AltaEntrada — alta de un activo por compra o aportación.
type AltaEntrada struct {
	Codigo             string `json:"codigo"`
	Nombre             string `json:"nombre"`
	Tipo               string `json:"tipo"` // Equipos, Edificaciones, Mobiliario, Vehículos…
	CuentaActivo       string `json:"cuenta_activo"`
	CuentaDepAcumulada string `json:"cuenta_dep_acumulada"`
	CuentaGasto        string `json:"cuenta_gasto"`
	Centro             string `json:"centro"`
	Valor              string `json:"valor"` // "12000.00" CUP
	VidaUtilMeses      int    `json:"vida_util_meses"`
	Fecha              string `json:"fecha"`
	Origen             string `json:"origen"` // compra | aportacion
	Medio              string `json:"medio"`  // medio de pago (solo compra)
	Usuario            string `json:"usuario"`
}

// BajaEntrada — baja con acta de aprobación (RF-018).
type BajaEntrada struct {
	Fecha        string `json:"fecha"`
	ValorRescate string `json:"valor_rescate"` // "0.00" CUP recibidos
	Acta         string `json:"acta"`          // número de acta de aprobación
	Motivo       string `json:"motivo"`
	Usuario      string `json:"usuario"`
}

// TrasladoEntrada — traslado interno entre centros de costo.
type TrasladoEntrada struct {
	CentroDestino string `json:"centro_destino"`
	Fecha         string `json:"fecha"`
	Motivo        string `json:"motivo"`
	Usuario       string `json:"usuario"`
}

// ResultadoBaja — cifras de la baja para la UI y la prueba del feature.
type ResultadoBaja struct {
	DepAcumulada  int64 `json:"dep_acumulada"`
	ValorEnLibros int64 `json:"valor_en_libros"`
	ValorRescate  int64 `json:"valor_rescate"`
	Perdida       int64 `json:"perdida"`
	Ganancia      int64 `json:"ganancia"`
}

// DetalleDepreciacion — línea del motor puro: un activo y su cuota del mes.
type DetalleDepreciacion struct {
	ActivoID           string
	Codigo             string
	CuentaGasto        string
	CuentaDepAcumulada string
	Centro             string
	Cuota              int64 // importe de este mes (tope INV-AFT aplicado)
	DepAcumulada       int64 // acumulada DESPUÉS de esta cuota
}

// AFT — servicio del submayor de activos fijos.
type AFT struct {
	almacen  puertos.Almacen
	registro *Registro
}

// NuevaAFT — construye el servicio sobre el almacén y el registro canónico.
func NuevaAFT(a puertos.Almacen, reg *Registro) *AFT { return &AFT{almacen: a, registro: reg} }

// ---------------------------------------------------------------------------
// Motor puro de depreciación (lo consume el cierre y la baja)
// ---------------------------------------------------------------------------

// DepreciarMes — función pura: cuota de cada activo vigente para (anio, mes)
// con el tope INV-AFT (la acumulada nunca excede el valor original). Un
// activo deprecia desde el mes SIGUIENTE al alta (escenario 2 del feature).
func DepreciarMes(activos []puertos.ActivoFijo, anio, mes int) []DetalleDepreciacion {
	out := make([]DetalleDepreciacion, 0, len(activos))
	for _, af := range activos {
		if !af.Vigente() || af.DepreciacionMensual <= 0 {
			continue
		}
		if dominio.MesesDepreciables(af.AltaFecha, anio, mes) < 1 {
			continue
		}
		restante := af.ValorInicial - af.DepAcumulada
		if restante <= 0 {
			continue // totalmente depreciado: jamás excede el original (INV-AFT)
		}
		cuota := af.DepreciacionMensual
		if cuota > restante {
			cuota = restante
		}
		out = append(out, DetalleDepreciacion{
			ActivoID: af.ID, Codigo: af.Codigo, CuentaGasto: af.CuentaGasto,
			CuentaDepAcumulada: af.CuentaDepAcumulada, Centro: af.Centro,
			Cuota: cuota, DepAcumulada: af.DepAcumulada + cuota,
		})
	}
	return out
}

// ---------------------------------------------------------------------------
// Lecturas
// ---------------------------------------------------------------------------

// Listar — todos los activos del submayor (vigentes y de baja).
func (s *AFT) Listar(ctx context.Context) ([]puertos.ActivoFijo, error) {
	return s.almacen.ActivosFijos(ctx)
}

// Detalle — el activo y su historia completa de movimientos.
func (s *AFT) Detalle(ctx context.Context, id string) (puertos.ActivoFijo, []puertos.MovimientoAFT, error) {
	af, err := s.almacen.ActivoFijoPorID(ctx, id)
	if err != nil {
		return af, nil, &ErrorNoEncontrado{Mensaje: "activo no encontrado"}
	}
	movs, err := s.almacen.MovimientosAFT(ctx, id)
	if err != nil {
		return af, nil, err
	}
	if movs == nil {
		movs = []puertos.MovimientoAFT{}
	}
	return af, movs, nil
}

// ---------------------------------------------------------------------------
// Altas (compra o aportación)
// ---------------------------------------------------------------------------

// DarAlta — registra el activo con su cuota congelada y el comprobante
// automático según el origen: compra (D activo / C medio) o aportación
// (D activo / C capital social). Todo en una transacción.
func (s *AFT) DarAlta(ctx context.Context, e AltaEntrada) (*puertos.ActivoFijo, *dominio.Comprobante, error) {
	u, err := s.almacen.UsuarioPorNombre(ctx, e.Usuario)
	if err != nil {
		return nil, nil, &ErrorPeticion{Mensaje: "usuario desconocido: " + e.Usuario}
	}
	if u.SoloLectura() || !u.PuedeRegistrar() {
		s.registro.registrarDenegacion(ctx, e.Usuario, "alta de activo fijo")
		return nil, nil, ErrorPermisoAPI(u.Rol)
	}
	if strings.TrimSpace(e.Codigo) == "" || strings.TrimSpace(e.Nombre) == "" {
		return nil, nil, &ErrorPeticion{Mensaje: "código y nombre del activo son obligatorios"}
	}
	valor, err := dominio.CentavosDesdeTexto(e.Valor)
	if err != nil || valor <= 0 {
		return nil, nil, &ErrorPeticion{Mensaje: "valor inválido: " + e.Valor}
	}
	if e.VidaUtilMeses <= 0 {
		return nil, nil, &ErrorPeticion{Mensaje: "la vida útil debe ser de al menos 1 mes"}
	}
	if !fechaValida(e.Fecha) {
		return nil, nil, &ErrorPeticion{Mensaje: "fecha inválida " + e.Fecha + " (use AAAA-MM-DD)"}
	}
	if e.Origen != "compra" && e.Origen != "aportacion" {
		return nil, nil, &ErrorPeticion{Mensaje: "origen inválido: compra | aportacion"}
	}
	contrapartida := "31100000" // aportación: capital social
	if e.Origen == "compra" {
		if !dominio.MedioValido(e.Medio) {
			return nil, nil, &ErrorPeticion{Mensaje: "la compra exige un medio de pago válido"}
		}
		contrapartida = dominio.MedioCobro(e.Medio).Cuenta()
	}

	af := puertos.ActivoFijo{
		ID: dominio.NuevoUUID(), Codigo: strings.TrimSpace(e.Codigo), Nombre: strings.TrimSpace(e.Nombre),
		Tipo: e.Tipo, CuentaActivo: e.CuentaActivo, CuentaDepAcumulada: e.CuentaDepAcumulada,
		CuentaGasto: e.CuentaGasto, Centro: e.Centro, ValorInicial: valor,
		VidaUtilMeses: e.VidaUtilMeses, DepreciacionMensual: valor / int64(e.VidaUtilMeses),
		AltaFecha: e.Fecha, Estado: "vigente",
	}

	cb, err := s.registro.PrepararParaServicio(ctx, ComprobanteEntrada{
		Tipo: string(dominio.TOperaciones), Fecha: e.Fecha, Usuario: e.Usuario,
		Descripcion: fmt.Sprintf("Alta de activo fijo %s (%s) por %s", af.Codigo, af.Nombre, e.Origen),
		Movimientos: []dominio.MovimientoEntrada{
			{Cuenta: af.CuentaActivo, Moneda: string(dominio.CUP), Debito: e.Valor},
			{Cuenta: contrapartida, Moneda: string(dominio.CUP), Credito: e.Valor},
		},
	})
	if err != nil {
		return nil, nil, err
	}

	err = s.almacen.Tx(ctx, func(tx puertos.AlmacenTx) error {
		if err := tx.InsertarActivoFijo(ctx, af); err != nil {
			return err
		}
		if err := s.registro.RegistrarEnTx(ctx, tx, cb); err != nil {
			return err
		}
		mov := puertos.MovimientoAFT{
			ID: dominio.NuevoUUID(), ActivoID: af.ID, Tipo: "alta", Fecha: e.Fecha,
			CentroDestino: af.Centro, Importe: valor, DepAcumulada: 0,
			ComprobanteID: cb.ID, Detalle: "alta por " + e.Origen, UsuarioID: e.Usuario, CreadoEn: ahora(),
		}
		return tx.InsertarMovimientoAFT(ctx, mov)
	})
	if err != nil {
		return nil, nil, err
	}
	return &af, cb, nil
}

// ---------------------------------------------------------------------------
// Traslados internos
// ---------------------------------------------------------------------------

// Trasladar — mueve el activo entre centros: sin valor, con historia completa
// en el submayor. Traslado al mismo centro: INV-AFT.
func (s *AFT) Trasladar(ctx context.Context, id string, e TrasladoEntrada) error {
	u, err := s.almacen.UsuarioPorNombre(ctx, e.Usuario)
	if err != nil {
		return &ErrorPeticion{Mensaje: "usuario desconocido: " + e.Usuario}
	}
	if u.SoloLectura() || !u.PuedeRegistrar() {
		s.registro.registrarDenegacion(ctx, e.Usuario, "traslado de activo fijo")
		return ErrorPermisoAPI(u.Rol)
	}
	af, err := s.almacen.ActivoFijoPorID(ctx, id)
	if err != nil {
		return &ErrorNoEncontrado{Mensaje: "activo no encontrado"}
	}
	if !af.Vigente() {
		return dominio.ErrAFTInvariante("INV-AFT: no se traslada un activo dado de baja")
	}
	if e.CentroDestino == af.Centro {
		return dominio.ErrAFTInvariante("INV-AFT: el traslado exige un centro destino distinto del actual (" + af.Centro + ")")
	}
	if !existeCentro(ctx, s.almacen, e.CentroDestino) {
		return &ErrorPeticion{Mensaje: "centro de costo desconocido: " + e.CentroDestino}
	}
	if !fechaValida(e.Fecha) {
		return &ErrorPeticion{Mensaje: "fecha inválida " + e.Fecha + " (use AAAA-MM-DD)"}
	}
	// INV-PERIODO del libro: la fecha del traslado cae en un período abierto.
	if _, _, err := s.almacen.PeriodoPorFecha(ctx, e.Fecha); err != nil {
		return dominio.ErrPeriodo()
	}
	return s.almacen.Tx(ctx, func(tx puertos.AlmacenTx) error {
		mov := puertos.MovimientoAFT{
			ID: dominio.NuevoUUID(), ActivoID: af.ID, Tipo: "traslado", Fecha: e.Fecha,
			CentroOrigen: af.Centro, CentroDestino: e.CentroDestino,
			Detalle: e.Motivo, UsuarioID: e.Usuario, CreadoEn: ahora(),
		}
		if err := tx.InsertarMovimientoAFT(ctx, mov); err != nil {
			return err
		}
		return tx.ActualizarActivoFijo(ctx, af.ID, af.Estado, e.CentroDestino, af.DepAcumulada, af.FechaBaja)
	})
}

// ---------------------------------------------------------------------------
// Bajas con acta
// ---------------------------------------------------------------------------

// DarBaja — liquida la depreciación final pendiente, genera el comprobante
// de baja (dep. acumulada contra activo, con pérdida o ganancia según el
// rescate) y saca el activo de los cálculos futuros. Todo en una transacción.
func (s *AFT) DarBaja(ctx context.Context, id string, e BajaEntrada) (*dominio.Comprobante, *ResultadoBaja, error) {
	u, err := s.almacen.UsuarioPorNombre(ctx, e.Usuario)
	if err != nil {
		return nil, nil, &ErrorPeticion{Mensaje: "usuario desconocido: " + e.Usuario}
	}
	if u.SoloLectura() || !u.PuedeRegistrar() {
		s.registro.registrarDenegacion(ctx, e.Usuario, "baja de activo fijo")
		return nil, nil, ErrorPermisoAPI(u.Rol)
	}
	af, err := s.almacen.ActivoFijoPorID(ctx, id)
	if err != nil {
		return nil, nil, &ErrorNoEncontrado{Mensaje: "activo no encontrado"}
	}
	if !af.Vigente() {
		return nil, nil, dominio.ErrAFTInvariante("INV-AFT: el activo ya está dado de baja")
	}
	if strings.TrimSpace(e.Acta) == "" {
		return nil, nil, dominio.ErrAFTActa()
	}
	if !fechaValida(e.Fecha) {
		return nil, nil, &ErrorPeticion{Mensaje: "fecha inválida " + e.Fecha + " (use AAAA-MM-DD)"}
	}
	rescate, err := dominio.CentavosDesdeTexto(e.ValorRescate)
	if err != nil || rescate < 0 {
		return nil, nil, &ErrorPeticion{Mensaje: "valor de rescate inválido: " + e.ValorRescate}
	}

	// Depreciación final pendiente hasta el mes de la baja (inclusive).
	anio, mes := anioMesDeFecha(e.Fecha)
	trasBaja := dominio.MesesDepreciables(af.AltaFecha, anio, mes)
	afDep := af
	afDep.DepAcumulada = af.DepAcumulada // se incrementa con las cuotas finales
	var depFinal int64
	if trasBaja > 0 && af.DepreciacionMensual > 0 {
		mesesPagados := int(af.DepAcumulada / af.DepreciacionMensual)
		mesesPendientes := trasBaja - mesesPagados
		if mesesPendientes > 0 {
			depFinal = af.DepreciacionMensual * int64(mesesPendientes)
			if resto := af.ValorInicial - af.DepAcumulada; depFinal > resto {
				depFinal = resto // tope INV-AFT
			}
			afDep.DepAcumulada += depFinal
		}
	}

	res := &ResultadoBaja{
		DepAcumulada:  afDep.DepAcumulada,
		ValorEnLibros: afDep.ValorEnLibros(),
		ValorRescate:  rescate,
	}
	if res.ValorEnLibros > rescate {
		res.Perdida = res.ValorEnLibros - rescate
	} else {
		res.Ganancia = rescate - res.ValorEnLibros
	}

	// Comprobante de la depreciación final (si hay cuota pendiente) + baja.
	movsCb := []dominio.MovimientoEntrada{
		{Cuenta: af.CuentaDepAcumulada, Moneda: string(dominio.CUP), Debito: dominio.TextoDesdeCentavos(afDep.DepAcumulada)},
		{Cuenta: af.CuentaActivo, Moneda: string(dominio.CUP), Credito: dominio.TextoDesdeCentavos(af.ValorInicial)},
	}
	if rescate > 0 {
		movsCb = append(movsCb, dominio.MovimientoEntrada{
			Cuenta: "11100000", Moneda: string(dominio.CUP), Debito: dominio.TextoDesdeCentavos(rescate)})
	}
	if res.Perdida > 0 {
		movsCb = append(movsCb, dominio.MovimientoEntrada{
			Cuenta: "61700000", Moneda: string(dominio.CUP), Debito: dominio.TextoDesdeCentavos(res.Perdida)})
	}
	if res.Ganancia > 0 {
		movsCb = append(movsCb, dominio.MovimientoEntrada{
			Cuenta: "52200000", Moneda: string(dominio.CUP), Credito: dominio.TextoDesdeCentavos(res.Ganancia)})
	}
	cb, err := s.registro.PrepararParaServicio(ctx, ComprobanteEntrada{
		Tipo: string(dominio.TOperaciones), Fecha: e.Fecha, Usuario: e.Usuario,
		Descripcion: fmt.Sprintf("Baja del activo %s · acta %s · %s", af.Codigo, e.Acta, e.Motivo),
		Movimientos: movsCb,
	})
	if err != nil {
		return nil, nil, err
	}

	// La depreciación final viaja en su propio comprobante de cierre (gasto
	// del período) cuando existe cuota pendiente.
	var cbDep *dominio.Comprobante
	if depFinal > 0 {
		cbDep, err = s.registro.PrepararParaServicio(ctx, ComprobanteEntrada{
			Tipo: string(dominio.TCierre), Fecha: e.Fecha, Usuario: e.Usuario,
			Descripcion: fmt.Sprintf("Depreciación final en baja · %s", af.Codigo),
			Movimientos: []dominio.MovimientoEntrada{
				{Cuenta: af.CuentaGasto, Moneda: string(dominio.CUP), Debito: dominio.TextoDesdeCentavos(depFinal)},
				{Cuenta: af.CuentaDepAcumulada, Moneda: string(dominio.CUP), Credito: dominio.TextoDesdeCentavos(depFinal)},
			},
		})
		if err != nil {
			return nil, nil, err
		}
	}

	err = s.almacen.Tx(ctx, func(tx puertos.AlmacenTx) error {
		if cbDep != nil {
			if err := s.registro.RegistrarEnTx(ctx, tx, cbDep); err != nil {
				return err
			}
			if err := tx.InsertarMovimientoAFT(ctx, puertos.MovimientoAFT{
				ID: dominio.NuevoUUID(), ActivoID: af.ID, Tipo: "depreciacion", Fecha: e.Fecha,
				Importe: depFinal, DepAcumulada: afDep.DepAcumulada, ComprobanteID: cbDep.ID,
				Detalle: "depreciación final hasta la baja", UsuarioID: e.Usuario, CreadoEn: ahora(),
			}); err != nil {
				return err
			}
		}
		if err := s.registro.RegistrarEnTx(ctx, tx, cb); err != nil {
			return err
		}
		if err := tx.InsertarMovimientoAFT(ctx, puertos.MovimientoAFT{
			ID: dominio.NuevoUUID(), ActivoID: af.ID, Tipo: "baja", Fecha: e.Fecha,
			Importe: rescate, DepAcumulada: afDep.DepAcumulada, ComprobanteID: cb.ID,
			Detalle: "baja · acta " + e.Acta + " · " + e.Motivo, UsuarioID: e.Usuario, CreadoEn: ahora(),
		}); err != nil {
			return err
		}
		return tx.ActualizarActivoFijo(ctx, af.ID, "baja", af.Centro, afDep.DepAcumulada, e.Fecha)
	})
	if err != nil {
		return nil, nil, err
	}
	return cb, res, nil
}

// anioMesDeFecha — "2026-12-15" → (2026, 12).
func anioMesDeFecha(f string) (int, int) {
	var a, m int
	_, _ = fmt.Sscanf(f, "%d-%d", &a, &m)
	return a, m
}

// existeCentro — el centro de costo está en el catálogo de la empresa.
func existeCentro(ctx context.Context, a puertos.Almacen, codigo string) bool {
	centros, err := a.Centros(ctx)
	if err != nil {
		return false
	}
	for _, c := range centros {
		if c.Codigo == codigo {
			return true
		}
	}
	return false
}
