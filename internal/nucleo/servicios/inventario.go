package servicios

// Servicio de Inventarios a costo promedio ponderado móvil (inventario.feature
// · RF-013, RF-014, RN-10). Cada operación escribe libro contable + kardex +
// ficha del artículo en UNA sola transacción AlmacenTx: INV o nada. El ajuste
// por conteo físico exige doble aprobación: solicitud y aprobación son dos
// usuarios distintos y ambos quedan en la bitácora encadenada.

import (
	"context"
	"fmt"

	"balanza/internal/nucleo/dominio"
	"balanza/internal/nucleo/puertos"
)

// CuentaSobranteInventario — ingreso por sobrante en conteo físico (mapa
// contable del ajuste; el faltante carga a "Otros gastos operacionales").
const CuentaSobranteInventario = "52300000"

// Inventario — servicio del kardex valorizado a costo promedio.
type Inventario struct {
	almacen  puertos.Almacen
	registro *Registro
}

// NuevaInventario construye el servicio con sus puertos.
func NuevaInventario(a puertos.Almacen, r *Registro) *Inventario {
	return &Inventario{almacen: a, registro: r}
}

// EntradaInventarioEntrada — datos de una entrada por compra.
type EntradaInventarioEntrada struct {
	Articulo      string `json:"articulo"`
	Cantidad      int64  `json:"cantidad"`       // unidades enteras (kg, lotes…)
	CostoUnitario string `json:"costo_unitario"` // "150.00" CUP por unidad
	Fecha         string `json:"fecha"`
	Tercero       string `json:"tercero"` // proveedor (C xCxP) o vacío
	Medio         string `json:"medio"`   // caja_cup/banco_cup… si se paga al contado
	Descripcion   string `json:"descripcion"`
	Usuario       string `json:"usuario"`
}

// SalidaInventarioEntrada — consumo/venta valorizado al promedio vigente.
type SalidaInventarioEntrada struct {
	Articulo string `json:"articulo"`
	Cantidad int64  `json:"cantidad"`
	Fecha    string `json:"fecha"`
	Motivo   string `json:"motivo"`
	Usuario  string `json:"usuario"`
}

// AjusteEntrada — conteo físico que inicia el flujo de doble aprobación.
type AjusteEntrada struct {
	Articulo         string `json:"articulo"`
	ExistenciaFisica int64  `json:"existencia_fisica"`
	Fecha            string `json:"fecha"`
	Motivo           string `json:"motivo"`
	Usuario          string `json:"usuario"`
}

// ---------------------------------------------------------------------------
// Entrada por compra (escenario 1: recalcula el costo promedio)
// ---------------------------------------------------------------------------

// RegistrarEntrada registra la compra: comprobante (D inventario / C proveedor
// o medio de pago), línea de kardex y ficha actualizada, todo atómico.
// Devuelve la ficha actualizada y el comprobante del asiento.
func (s *Inventario) RegistrarEntrada(ctx context.Context, e EntradaInventarioEntrada) (*puertos.Articulo, *dominio.Comprobante, error) {
	u, err := s.almacen.UsuarioPorNombre(ctx, e.Usuario)
	if err != nil {
		return nil, nil, &ErrorPeticion{Mensaje: "usuario desconocido: " + e.Usuario}
	}
	if u.SoloLectura() || !u.PuedeRegistrar() {
		s.registro.registrarDenegacion(ctx, e.Usuario, "entrada de inventario")
		return nil, nil, ErrorPermisoAPI(u.Rol)
	}
	art, err := s.almacen.ArticuloPorCodigo(ctx, dominio.NormalizarCodigo(e.Articulo))
	if err != nil {
		return nil, nil, dominio.ErrArticuloNoEncontrado(e.Articulo)
	}
	costo, err := dominio.CentavosDesdeTexto(e.CostoUnitario)
	if err != nil || costo <= 0 {
		return nil, nil, &ErrorPeticion{Mensaje: "costo unitario inválido: " + e.CostoUnitario}
	}
	nuevaExistencia, nuevoProm, err := dominio.RecalcularPromedio(art.Existencia, art.CostoPromedio, e.Cantidad, costo)
	if err != nil {
		return nil, nil, err
	}
	importe := e.Cantidad * costo
	// Contrapartida de la compra: proveedor (crédito) o medio de pago (contado).
	credito := dominio.MovimientoEntrada{Cuenta: art.CuentaInventario, Moneda: string(dominio.CUP),
		Debito: dominio.TextoDesdeCentavos(importe)}
	var contraparte dominio.MovimientoEntrada
	switch {
	case e.Tercero != "":
		contraparte = dominio.MovimientoEntrada{Cuenta: dominio.CuentaCxPPorMoneda(dominio.CUP),
			Tercero: e.Tercero, Moneda: string(dominio.CUP), Credito: dominio.TextoDesdeCentavos(importe)}
	case dominio.MedioValido(e.Medio):
		contraparte = dominio.MovimientoEntrada{Cuenta: dominio.MedioCobro(e.Medio).Cuenta(),
			Moneda: string(dominio.CUP), Credito: dominio.TextoDesdeCentavos(importe)}
	default:
		return nil, nil, &ErrorPeticion{Mensaje: "indique el proveedor (tercero) o el medio de pago de la compra"}
	}
	descripcion := e.Descripcion
	if descripcion == "" {
		descripcion = fmt.Sprintf("Entrada de inventario · %s · %d %s a %s CUP/%s",
			art.Codigo, e.Cantidad, art.Unidad, dominio.TextoDesdeCentavos(costo), art.Unidad)
	}
	cb, err := s.registro.PrepararParaRegistro(ctx, ComprobanteEntrada{
		Tipo: string(dominio.TOperaciones), Fecha: e.Fecha, Usuario: e.Usuario,
		Descripcion: descripcion, Movimientos: []dominio.MovimientoEntrada{credito, contraparte},
	})
	if err != nil {
		return nil, nil, err
	}
	mov := puertos.MovimientoKardex{
		ID: dominio.NuevoUUID(), Articulo: art.Codigo, Tipo: string(dominio.InvEntrada),
		Fecha: e.Fecha, Cantidad: e.Cantidad, CostoUnitario: costo, Importe: importe,
		ExistenciaDespues: nuevaExistencia, CostoPromDespues: nuevoProm,
		ComprobanteID: cb.ID, Detalle: "compra · " + descripcion, UsuarioID: e.Usuario,
		CreadoEn: ahora(),
	}
	err = s.almacen.Tx(ctx, func(tx puertos.AlmacenTx) error {
		if err := s.registro.RegistrarEnTx(ctx, tx, cb); err != nil {
			return err
		}
		if err := tx.InsertarMovimientoKardex(ctx, mov); err != nil {
			return err
		}
		return tx.ActualizarArticulo(ctx, art.Codigo, nuevaExistencia, nuevoProm)
	})
	if err != nil {
		return nil, nil, err
	}
	art.Existencia, art.CostoPromedio = nuevaExistencia, nuevoProm
	return &art, cb, nil
}

// ---------------------------------------------------------------------------
// Salida valorizada al costo promedio vigente (escenarios 2 y 3)
// ---------------------------------------------------------------------------

// RegistrarSalida registra el consumo: INV-EXISTENCIA se valida ANTES de
// tocar nada (escenario 3: "salida (200) mayor que existencia (150)").
func (s *Inventario) RegistrarSalida(ctx context.Context, e SalidaInventarioEntrada) (*puertos.Articulo, *dominio.Comprobante, error) {
	u, err := s.almacen.UsuarioPorNombre(ctx, e.Usuario)
	if err != nil {
		return nil, nil, &ErrorPeticion{Mensaje: "usuario desconocido: " + e.Usuario}
	}
	if u.SoloLectura() || !u.PuedeRegistrar() {
		s.registro.registrarDenegacion(ctx, e.Usuario, "salida de inventario")
		return nil, nil, ErrorPermisoAPI(u.Rol)
	}
	art, err := s.almacen.ArticuloPorCodigo(ctx, dominio.NormalizarCodigo(e.Articulo))
	if err != nil {
		return nil, nil, dominio.ErrArticuloNoEncontrado(e.Articulo)
	}
	if err := dominio.ValidarSalida(art.Existencia, e.Cantidad); err != nil {
		return nil, nil, err
	}
	importe := dominio.ValorSalida(e.Cantidad, art.CostoPromedio)
	descripcion := e.Motivo
	if descripcion == "" {
		descripcion = fmt.Sprintf("Salida de inventario · %s · %d %s", art.Codigo, e.Cantidad, art.Unidad)
	}
	cb, err := s.registro.PrepararParaRegistro(ctx, ComprobanteEntrada{
		Tipo: string(dominio.TOperaciones), Fecha: e.Fecha, Usuario: e.Usuario,
		Descripcion: descripcion,
		Movimientos: []dominio.MovimientoEntrada{
			{Cuenta: art.CuentaGasto, Centro: art.Centro, Moneda: string(dominio.CUP),
				Debito: dominio.TextoDesdeCentavos(importe)},
			{Cuenta: art.CuentaInventario, Moneda: string(dominio.CUP),
				Credito: dominio.TextoDesdeCentavos(importe)},
		},
	})
	if err != nil {
		return nil, nil, err
	}
	mov := puertos.MovimientoKardex{
		ID: dominio.NuevoUUID(), Articulo: art.Codigo, Tipo: string(dominio.InvSalida),
		Fecha: e.Fecha, Cantidad: -e.Cantidad, CostoUnitario: art.CostoPromedio, Importe: importe,
		ExistenciaDespues: art.Existencia - e.Cantidad, CostoPromDespues: art.CostoPromedio,
		ComprobanteID: cb.ID, Detalle: "salida · " + descripcion, UsuarioID: e.Usuario,
		CreadoEn: ahora(),
	}
	err = s.almacen.Tx(ctx, func(tx puertos.AlmacenTx) error {
		if err := s.registro.RegistrarEnTx(ctx, tx, cb); err != nil {
			return err
		}
		if err := tx.InsertarMovimientoKardex(ctx, mov); err != nil {
			return err
		}
		return tx.ActualizarArticulo(ctx, art.Codigo, art.Existencia-e.Cantidad, art.CostoPromedio)
	})
	if err != nil {
		return nil, nil, err
	}
	art.Existencia -= e.Cantidad
	return &art, cb, nil
}

// ---------------------------------------------------------------------------
// Ajuste por conteo físico con doble aprobación (escenario 4)
// ---------------------------------------------------------------------------

// RegistrarAjuste deja el conteo físico en estado "Pendiente de aprobación":
// sin comprobante y sin tocar existencias hasta que un segundo usuario apruebe.
func (s *Inventario) RegistrarAjuste(ctx context.Context, e AjusteEntrada) (*puertos.AjusteInventario, error) {
	u, err := s.almacen.UsuarioPorNombre(ctx, e.Usuario)
	if err != nil {
		return nil, &ErrorPeticion{Mensaje: "usuario desconocido: " + e.Usuario}
	}
	if u.SoloLectura() || !u.PuedeRegistrar() {
		s.registro.registrarDenegacion(ctx, e.Usuario, "ajuste de inventario")
		return nil, ErrorPermisoAPI(u.Rol)
	}
	art, err := s.almacen.ArticuloPorCodigo(ctx, dominio.NormalizarCodigo(e.Articulo))
	if err != nil {
		return nil, dominio.ErrArticuloNoEncontrado(e.Articulo)
	}
	if !dominio.FechaValidaISO(e.Fecha) {
		return nil, &ErrorPeticion{Mensaje: "fecha inválida " + e.Fecha + " (use AAAA-MM-DD)"}
	}
	dif, err := dominio.ValidarAjusteFisico(art.Existencia, e.ExistenciaFisica)
	if err != nil {
		return nil, err
	}
	if dif == 0 {
		return nil, &ErrorPeticion{Mensaje: "el conteo coincide con el libro: no hay diferencia que ajustar"}
	}
	aj := &puertos.AjusteInventario{
		ID: dominio.NuevoUUID(), Articulo: art.Codigo, Fecha: e.Fecha,
		ExistenciaLibro: art.Existencia, ExistenciaFisica: e.ExistenciaFisica,
		Diferencia: dif, Importe: 0, Estado: string(dominio.AjustePendiente),
		SolicitadoPor: e.Usuario, Motivo: e.Motivo, CreadoEn: ahora(),
	}
	err = s.almacen.Tx(ctx, func(tx puertos.AlmacenTx) error {
		if err := tx.InsertarAjusteInventario(ctx, *aj); err != nil {
			return err
		}
		ult, err := bitacoraPrev(ctx, tx)
		if err != nil {
			return err
		}
		ent := dominio.SellarEntrada(ult, ahora(), e.Usuario, "InventarioAjusteSolicitado",
			"inventario", aj.ID, fmt.Sprintf(`{"articulo":"%s","libro":%d,"fisica":%d,"diferencia":%d}`,
				art.Codigo, art.Existencia, e.ExistenciaFisica, dif))
		return tx.InsertarBitacora(ctx, &ent)
	})
	if err != nil {
		return nil, err
	}
	return aj, nil
}

// AprobarAjuste — segunda persona: valida que el aprobador sea distinto del
// solicitante, emite el comprobante de la diferencia valorizada al costo
// promedio, corrige la existencia y deja el kardex y la bitácora con ambos
// usuarios. Todo en una transacción.
func (s *Inventario) AprobarAjuste(ctx context.Context, ajusteID, usuario string) (*puertos.AjusteInventario, *dominio.Comprobante, error) {
	u, err := s.almacen.UsuarioPorNombre(ctx, usuario)
	if err != nil {
		return nil, nil, &ErrorPeticion{Mensaje: "usuario desconocido: " + usuario}
	}
	if u.SoloLectura() || !u.PuedeRegistrar() {
		s.registro.registrarDenegacion(ctx, usuario, "aprobación de ajuste de inventario")
		return nil, nil, ErrorPermisoAPI(u.Rol)
	}
	aj, err := s.almacen.AjustePorID(ctx, ajusteID)
	if err != nil {
		return nil, nil, dominio.ErrAjusteInv("ajuste no encontrado: " + ajusteID)
	}
	if aj.Estado != string(dominio.AjustePendiente) {
		return nil, nil, dominio.ErrAjusteInv("el ajuste ya fue aprobado; el libro no se reescribe")
	}
	if aj.SolicitadoPor == usuario {
		return nil, nil, dominio.ErrAjusteInv("el ajuste exige la aprobación de un segundo usuario distinto del solicitante")
	}
	art, err := s.almacen.ArticuloPorCodigo(ctx, aj.Articulo)
	if err != nil {
		return nil, nil, dominio.ErrArticuloNoEncontrado(aj.Articulo)
	}
	// La diferencia se recalcula contra el libro VIGENTE al momento de aprobar.
	dif, err := dominio.ValidarAjusteFisico(art.Existencia, aj.ExistenciaFisica)
	if err != nil {
		return nil, nil, err
	}
	importe := int64(0)
	if dif < 0 {
		importe = -dif * art.CostoPromedio
	} else {
		importe = dif * art.CostoPromedio
	}
	// Comprobante de la diferencia: faltante → gasto; sobrante → ingreso.
	var movs []dominio.MovimientoEntrada
	if dif < 0 {
		movs = []dominio.MovimientoEntrada{
			{Cuenta: art.CuentaGasto, Centro: art.Centro, Moneda: string(dominio.CUP),
				Debito: dominio.TextoDesdeCentavos(importe)},
			{Cuenta: art.CuentaInventario, Moneda: string(dominio.CUP),
				Credito: dominio.TextoDesdeCentavos(importe)},
		}
	} else {
		movs = []dominio.MovimientoEntrada{
			{Cuenta: art.CuentaInventario, Moneda: string(dominio.CUP),
				Debito: dominio.TextoDesdeCentavos(importe)},
			{Cuenta: CuentaSobranteInventario, Moneda: string(dominio.CUP),
				Credito: dominio.TextoDesdeCentavos(importe)},
		}
	}
	var cb *dominio.Comprobante
	if dif != 0 {
		cb, err = s.registro.PrepararParaRegistro(ctx, ComprobanteEntrada{
			Tipo: string(dominio.TAjuste), Fecha: aj.Fecha, Usuario: usuario,
			Descripcion: fmt.Sprintf("Ajuste de inventario por conteo físico · %s · diferencia %d %s",
				art.Codigo, dif, art.Unidad),
			Movimientos: movs,
		})
		if err != nil {
			return nil, nil, err
		}
	}
	mov := puertos.MovimientoKardex{
		ID: dominio.NuevoUUID(), Articulo: art.Codigo, Tipo: string(dominio.InvAjuste),
		Fecha: aj.Fecha, Cantidad: dif, CostoUnitario: art.CostoPromedio, Importe: importe,
		ExistenciaDespues: aj.ExistenciaFisica, CostoPromDespues: art.CostoPromedio,
		Detalle: fmt.Sprintf("ajuste por conteo físico · libro %d · física %d · solicitó %s · aprobó %s",
			art.Existencia, aj.ExistenciaFisica, aj.SolicitadoPor, usuario),
		UsuarioID: aj.SolicitadoPor, AprobadoPor: usuario, CreadoEn: ahora(),
	}
	err = s.almacen.Tx(ctx, func(tx puertos.AlmacenTx) error {
		if cb != nil {
			if err := s.registro.RegistrarEnTx(ctx, tx, cb); err != nil {
				return err
			}
		}
		if err := tx.InsertarMovimientoKardex(ctx, mov); err != nil {
			return err
		}
		if err := tx.ActualizarArticulo(ctx, art.Codigo, aj.ExistenciaFisica, art.CostoPromedio); err != nil {
			return err
		}
		comprobanteID := ""
		if cb != nil {
			comprobanteID = cb.ID
		}
		if err := tx.ActualizarAjusteInventario(ctx, aj.ID, string(dominio.AjusteAprobado),
			usuario, comprobanteID, ahora()); err != nil {
			return err
		}
		ult, err := bitacoraPrev(ctx, tx)
		if err != nil {
			return err
		}
		ent := dominio.SellarEntrada(ult, ahora(), usuario, "InventarioAjusteAprobado",
			"inventario", aj.ID, fmt.Sprintf(`{"articulo":"%s","diferencia":%d,"importe":"%s","solicito":"%s","aprobo":"%s"}`,
				art.Codigo, dif, dominio.TextoDesdeCentavos(importe), aj.SolicitadoPor, usuario))
		return tx.InsertarBitacora(ctx, &ent)
	})
	if err != nil {
		return nil, nil, err
	}
	aj.Estado = string(dominio.AjusteAprobado)
	aj.AprobadoPor = usuario
	aj.Diferencia = dif
	aj.Importe = importe
	if cb != nil {
		aj.ComprobanteID = cb.ID
	}
	return &aj, cb, nil
}

// ---------------------------------------------------------------------------
// Lecturas para la API/UI
// ---------------------------------------------------------------------------

// Listar — almacenes, artículos y ajustes pendientes de aprobación.
func (s *Inventario) Listar(ctx context.Context) ([]puertos.AlmacenInv, []puertos.Articulo, []puertos.AjusteInventario, error) {
	almacenes, err := s.almacen.AlmacenesInv(ctx)
	if err != nil {
		return nil, nil, nil, err
	}
	articulos, err := s.almacen.Articulos(ctx)
	if err != nil {
		return nil, nil, nil, err
	}
	ajustes, err := s.almacen.AjustesInventario(ctx, string(dominio.AjustePendiente))
	if err != nil {
		return nil, nil, nil, err
	}
	if ajustes == nil {
		ajustes = []puertos.AjusteInventario{}
	}
	return almacenes, articulos, ajustes, nil
}

// Kardex — ficha del artículo: entradas, salidas y saldos valorizados.
func (s *Inventario) Kardex(ctx context.Context, codigo string) (puertos.Articulo, []puertos.MovimientoKardex, error) {
	art, err := s.almacen.ArticuloPorCodigo(ctx, dominio.NormalizarCodigo(codigo))
	if err != nil {
		return art, nil, dominio.ErrArticuloNoEncontrado(codigo)
	}
	movs, err := s.almacen.KardexArticulo(ctx, art.Codigo)
	if err != nil {
		return art, nil, err
	}
	if movs == nil {
		movs = []puertos.MovimientoKardex{}
	}
	return art, movs, nil
}

// Ajustes — lista de ajustes por estado (vacío = todos).
func (s *Inventario) Ajustes(ctx context.Context, estado string) ([]puertos.AjusteInventario, error) {
	return s.almacen.AjustesInventario(ctx, estado)
}
