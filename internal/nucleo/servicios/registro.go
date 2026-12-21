// Package servicios implementa los casos de uso del núcleo (capa de aplicación del
// hexágono, ADR-008). Orquestan el dominio a través de los puertos.
package servicios

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"balanza/internal/nucleo/dominio"
	"balanza/internal/nucleo/puertos"
)

// ---------------------------------------------------------------------------
// Errores de aplicación que la API mapea a códigos HTTP canónicos.
// ---------------------------------------------------------------------------

// ErrorPeticion -> 400
type ErrorPeticion struct{ Mensaje string }

func (e *ErrorPeticion) Error() string { return e.Mensaje }

// ErrorNoEncontrado -> 404
type ErrorNoEncontrado struct{ Mensaje string }

func (e *ErrorNoEncontrado) Error() string { return e.Mensaje }

// ErrorPermisoAPI -> 403 (mensaje exacto de seguridad.feature)
func ErrorPermisoAPI(rol string) error {
	return &dominio.ErrorPermiso{Mensaje: fmt.Sprintf("Permiso denegado: rol %s es de solo lectura", rol)}
}

// ErrorEstado -> 409 (conflicto de estado: período ya cerrado, ejercicio congelado...)
type ErrorEstado struct{ Mensaje string }

func (e *ErrorEstado) Error() string { return e.Mensaje }

// ErrorCierrePendientes -> 409 con lista y ubicación exacta (cierre.feature)
type ErrorCierrePendientes struct{ Pendientes []puertos.Pendiente }

func (e *ErrorCierrePendientes) Error() string {
	return fmt.Sprintf("CIERRE-PENDIENTES: hay %d pendientes sin resolver", len(e.Pendientes))
}

// ErrorSync -> 400 (firma inválida, paquete corrupto)
type ErrorSync struct{ Mensaje string }

func (e *ErrorSync) Error() string { return e.Mensaje }

// Cuentas de redondeo por diferencia de tasa (multimoneda.feature).
const (
	CuentaRedondeoIngreso = "52900000" // Ingresos por Diferencia en Redondeo
	CuentaRedondeoGasto   = "62900000" // Gastos por Diferencia en Redondeo
)

// ---------------------------------------------------------------------------
// Servicio de registro de comprobantes (UC-01) y contrapartidas (UC-03).
// ---------------------------------------------------------------------------

// ComprobanteEntrada — type forma parte del contrato del paquete (ver D4).
type ComprobanteEntrada struct {
	Tipo          string
	Fecha         string
	Descripcion   string
	Moneda        string
	Usuario       string
	ContraparteDe string
	Movimientos   []dominio.MovimientoEntrada
}

// AnalisisLinea — diagnóstico por línea para la validación en vivo de la UI.
type AnalisisLinea struct {
	Numero     int    `json:"numero"`
	Cuenta     string `json:"cuenta"`
	Nombre     string `json:"nombre"`
	Moneda     string `json:"moneda"`
	Tasa       int64  `json:"tasa"`
	DebitoCUP  int64  `json:"debito_cup"`
	CreditoCUP int64  `json:"credito_cup"`
	Error      string `json:"error"`
}

// Analisis — resultado del análisis sin persistir (prevención de errores,
// heurística Nielsen 5; la UI lo consulta en cada cambio).
type Analisis struct {
	Lineas     []AnalisisLinea `json:"lineas"`
	TotalDebe  int64           `json:"total_debe"`
	TotalHaber int64           `json:"total_haber"`
	Delta      int64           `json:"delta"`
	Cuadrado   bool            `json:"cuadrado"`
	Redondeo   bool            `json:"redondeo"`
	Errores    []string        `json:"errores"`
}

// Registro — type forma parte del contrato del paquete (ver D4).
type Registro struct {
	almacen puertos.Almacen
}

// NuevoRegistro — func forma parte del contrato del paquete (ver D4).
func NuevoRegistro(a puertos.Almacen) *Registro { return &Registro{almacen: a} }

// bitacoraPrev — última entrada de la cadena, o nil si aún no existe ninguna
// (ErrBitacoraVacia del dominio se normaliza aquí; los adaptadores la emiten).
func bitacoraPrev(ctx context.Context, tx puertos.AlmacenTx) (*dominio.EntradaBitacora, error) {
	ult, err := tx.BitacoraUltima(ctx)
	if errors.Is(err, dominio.ErrBitacoraVacia) {
		return nil, nil
	}
	return ult, err
}

func ahora() string { return time.Now().Format(time.RFC3339) }

func (s *Registro) usuario(ctx context.Context, nombre string) (dominio.Usuario, error) {
	u, err := s.almacen.UsuarioPorNombre(ctx, nombre)
	if err != nil {
		return u, &ErrorPeticion{Mensaje: "usuario desconocido: " + nombre}
	}
	return u, nil
}

// registrarDenegacion deja en bitácora los intentos de acciones denegadas
// (seguridad.feature: "el intento queda registrado en bitácora").
func (s *Registro) registrarDenegacion(ctx context.Context, usuario, accion string) {
	_ = s.almacen.Tx(ctx, func(tx puertos.AlmacenTx) error {
		ult, err := bitacoraPrev(ctx, tx)
		if err != nil {
			return err
		}
		ent := dominio.SellarEntrada(ult, ahora(), usuario, "PermisoDenegado", "seguridad", "",
			`{"accion":"`+accion+`"}`)
		return tx.InsertarBitacora(ctx, &ent)
	})
}

// analizar ejecuta todas las invariantes sin persistir nada.
// Devuelve el comprobante listo (sin correlativo ni sello) y el análisis.
func (s *Registro) analizar(ctx context.Context, e ComprobanteEntrada) (*dominio.Comprobante, *Analisis, error) {
	a := &Analisis{}
	fecha := strings.TrimSpace(e.Fecha)
	if !fechaValida(fecha) {
		return nil, a, &ErrorPeticion{Mensaje: fmt.Sprintf("fecha inválida %s (use AAAA-MM-DD)", fecha)}
	}
	tipo := dominio.TipoComprobante(e.Tipo)
	if tipo == "" {
		tipo = dominio.TOperaciones
	}
	_, ok := map[dominio.TipoComprobante]bool{dominio.TOperaciones: true, dominio.TCierre: true,
		dominio.TContrapartida: true, dominio.TApertura: true, dominio.TAjuste: true}[tipo]
	if !ok {
		return nil, a, &ErrorPeticion{Mensaje: "tipo de comprobante inválido: " + e.Tipo}
	}

	// INV-PERIODO: la fecha cae en un período Abierto (RN-04).
	periodo, ejercicio, err := s.almacen.PeriodoPorFecha(ctx, fecha)
	if err != nil {
		return nil, a, dominio.ErrPeriodo()
	}
	if periodo.Estado != dominio.Abierto {
		a.Errores = append(a.Errores, dominio.ErrPeriodo().Mensaje)
		return nil, a, dominio.ErrPeriodo()
	}

	empresaID, _, err := s.almacen.EmpresaActual(ctx)
	if err != nil {
		return nil, a, err
	}

	cb := &dominio.Comprobante{
		ID: dominio.NuevoUUID(), EmpresaID: empresaID, Tipo: tipo, Fecha: fecha,
		PeriodoID: periodo.ID, EjercicioID: ejercicio.ID,
		Descripcion: e.Descripcion, UsuarioID: e.Usuario,
		ContraparteDe: e.ContraparteDe,
		Moneda:        dominio.Moneda(e.Moneda),
		CreadoEn:      ahora(),
	}
	if cb.Moneda == "" {
		cb.Moneda = dominio.CUP
	}

	monedas := map[string]bool{}
	linea := 0
	for _, me := range e.Movimientos {
		cod := strings.TrimSpace(me.Cuenta)
		if cod == "" {
			continue // línea vacía: se ignora
		}
		debe, err1 := dominio.CentavosDesdeTexto(me.Debito)
		haber, err2 := dominio.CentavosDesdeTexto(me.Credito)
		if err1 != nil || err2 != nil {
			return nil, a, &ErrorPeticion{Mensaje: fmt.Sprintf("importe inválido en la línea %d", linea+1)}
		}
		if debe > 0 && haber > 0 {
			return nil, a, &dominio.ErrorInvariante{Codigo: "INV-CUADRE",
				Mensaje: fmt.Sprintf("INV-CUADRE: la línea %d tiene débito y crédito a la vez", linea+1)}
		}
		if debe == 0 && haber == 0 {
			continue // línea sin importe: se ignora
		}
		linea++
		al := AnalisisLinea{Numero: linea, Cuenta: cod, Moneda: me.Moneda}
		if al.Moneda == "" {
			al.Moneda = string(dominio.CUP)
		}

		// INV-CUENTA: imputable, vigente y del catálogo activo (RN-03).
		cuenta, err := s.almacen.CuentaPorCodigo(ctx, cod)
		if err != nil || !cuenta.Imputable || !cuenta.VigenteA(fecha) {
			a.Errores = append(a.Errores, dominio.ErrCuenta(cod).Mensaje)
			return nil, a, dominio.ErrCuenta(cod)
		}
		al.Nombre = cuenta.Nombre

		// INV-CENTRO: cuenta con centro obligatorio exige centro válido (RF-032).
		if cuenta.ExigeCentro && strings.TrimSpace(me.Centro) == "" {
			a.Errores = append(a.Errores, dominio.ErrCentro(cod).Mensaje)
			return nil, a, dominio.ErrCentro(cod)
		}
		// El análisis de tercero exigido por la cuenta se trata como INV-CUENTA:
		// la cuenta no es imputable sin su análisis de tercero.
		if cuenta.ExigeTercero && strings.TrimSpace(me.Tercero) == "" {
			msg := fmt.Sprintf("INV-CUENTA: la cuenta %s exige tercero (análisis)", cod)
			a.Errores = append(a.Errores, msg)
			return nil, a, &dominio.ErrorInvariante{Codigo: "INV-CUENTA", Mensaje: msg}
		}

		// INV-TASA: moneda distinta de CUP exige tasa vigente congelada (RN-06).
		// Cualquier moneda sin tasa publicada (EUR incluida) se rechaza aquí.
		moneda := al.Moneda
		var tasa = dominio.ConvencionTasaCUP
		if moneda != string(dominio.CUP) {
			t, err := s.almacen.TasaVigente(ctx, moneda, fecha)
			if err != nil {
				a.Errores = append(a.Errores, dominio.ErrTasa(moneda, fecha).Mensaje)
				return nil, a, dominio.ErrTasa(moneda, fecha)
			}
			tasa = t.Tasa
		}
		al.Tasa = tasa

		m := dominio.Movimiento{
			ID: dominio.NuevoUUID(), ComprobanteID: cb.ID, Linea: linea,
			Cuenta: cod, Tercero: me.Tercero, Centro: me.Centro,
			Moneda: dominio.Moneda(moneda), Debito: debe, Credito: haber, Tasa: tasa,
		}
		if moneda == string(dominio.CUP) {
			m.DebitoCUP, m.CreditoCUP = debe, haber
		} else {
			m.DebitoCUP = dominio.ConvertirACUP(debe, tasa)
			m.CreditoCUP = dominio.ConvertirACUP(haber, tasa)
			monedas[moneda] = true
		}
		al.DebitoCUP, al.CreditoCUP = m.DebitoCUP, m.CreditoCUP
		a.Lineas = append(a.Lineas, al)
		cb.Movimientos = append(cb.Movimientos, m)
	}

	// INV-MINIMO: al menos 2 movimientos (RF-001).
	if len(cb.Movimientos) < 2 {
		a.Errores = append(a.Errores, dominio.ErrMinimo().Mensaje)
		return nil, a, dominio.ErrMinimo()
	}

	var totalDebeOrig, totalHaberOrig int64
	for _, m := range cb.Movimientos {
		a.TotalDebe += m.DebitoCUP
		a.TotalHaber += m.CreditoCUP
		totalDebeOrig += m.Debito
		totalHaberOrig += m.Credito
	}

	// Cuadre en la moneda original cuando el comprobante es monomoneda.
	if len(monedas) == 1 && totalDebeOrig != totalHaberOrig {
		a.Errores = append(a.Errores,
			dominio.ErrCuadre(totalDebeOrig, totalHaberOrig).Mensaje+" (moneda original)")
		return nil, a, &dominio.ErrorInvariante{Codigo: "INV-CUADRE",
			Mensaje: dominio.ErrCuadre(totalDebeOrig, totalHaberOrig).Mensaje + " (moneda original)"}
	}

	// Tolerancia de redondeo: diferencia de 0.01 CUP con cuadre en original.
	a.Delta = a.TotalDebe - a.TotalHaber
	if a.Delta == 1 || a.Delta == -1 {
		if len(monedas) <= 1 {
			cod := CuentaRedondeoGasto
			if a.Delta == 1 { // faltan créditos: ingreso por redondeo
				cod = CuentaRedondeoIngreso
			}
			linea++
			m := dominio.Movimiento{
				ID: dominio.NuevoUUID(), ComprobanteID: cb.ID, Linea: linea,
				Cuenta: cod, Moneda: dominio.CUP, Tasa: dominio.ConvencionTasaCUP,
			}
			if a.Delta == 1 {
				m.CreditoCUP = 1
			} else {
				m.DebitoCUP = 1
			}
			cb.Movimientos = append(cb.Movimientos, m)
			a.TotalDebe += m.DebitoCUP
			a.TotalHaber += m.CreditoCUP
			a.Delta = 0
			a.Redondeo = true
		}
	}

	// INV-CUADRE definitivo en CUP (RN-01).
	if a.TotalDebe != a.TotalHaber || a.TotalDebe == 0 {
		a.Errores = append(a.Errores, dominio.ErrCuadre(a.TotalDebe, a.TotalHaber).Mensaje)
		return nil, a, dominio.ErrCuadre(a.TotalDebe, a.TotalHaber)
	}
	a.Cuadrado = true
	return cb, a, nil
}

// Analizar — validación en vivo para la UI (sin persistir, sin permisos).
func (s *Registro) Analizar(ctx context.Context, e ComprobanteEntrada) (*Analisis, error) {
	_, a, err := s.analizar(ctx, e)
	if err != nil {
		return a, err
	}
	return a, nil
}

// Registrar valida todas las invariantes y persiste atómicamente:
// comprobante + movimientos + correlativo + sello + bitácora + outbox.
// INV o nada: nunca queda un comprobante a medias (respaldo.feature).
func (s *Registro) Registrar(ctx context.Context, e ComprobanteEntrada) (*dominio.Comprobante, error) {
	cb, err := s.PrepararParaRegistro(ctx, e)
	if err != nil {
		return nil, err
	}
	if err := s.almacen.Tx(ctx, func(tx puertos.AlmacenTx) error {
		return persistirRegistrado(ctx, tx, cb, anioDeFecha(cb.Fecha))
	}); err != nil {
		return nil, err
	}
	return cb, nil
}

// PrepararParaRegistro valida permisos e invariantes SIN persistir y
// devuelve el comprobante listo para RegistrarEnTx. Lo usan los módulos
// (AFT, inventarios) que deben escribir libro + submayor en una
// sola transacción atómica (AlmacenTx) — nunca a medias.
func (s *Registro) PrepararParaRegistro(ctx context.Context, e ComprobanteEntrada) (*dominio.Comprobante, error) {
	u, err := s.usuario(ctx, e.Usuario)
	if err != nil {
		return nil, err
	}
	if u.SoloLectura() {
		s.registrarDenegacion(ctx, e.Usuario, "registrar comprobante")
		return nil, ErrorPermisoAPI(u.Rol)
	}
	if !u.PuedeRegistrar() {
		return nil, &dominio.ErrorPermiso{Mensaje: "Permiso denegado: el rol " + u.Rol + " no registra comprobantes"}
	}
	cb, _, err := s.analizar(ctx, e)
	return cb, err
}

// PrepararParaServicio — como PrepararParaRegistro pero SIN el RBAC del
// editor de comprobantes: el módulo llamador (Nómina) ya aplicó su propia
// autorización de rol sobre el caso de uso completo. Las invariantes del
// libro (cuadre, cuentas imputables, período abierto, tasas) se aplican
// IGUAL: ningún módulo escribe fuera de la ley del libro.
func (s *Registro) PrepararParaServicio(ctx context.Context, e ComprobanteEntrada) (*dominio.Comprobante, error) {
	if _, err := s.usuario(ctx, e.Usuario); err != nil {
		return nil, err
	}
	cb, _, err := s.analizar(ctx, e)
	return cb, err
}

// RegistrarEnTx persiste un comprobante YA validado (PrepararParaRegistro)
// dentro de una transacción mayor aportada por el llamador. Mismo contrato
// atómico que Registrar: correlativo, sello, bitácora y outbox incluidos.
func (s *Registro) RegistrarEnTx(ctx context.Context, tx puertos.AlmacenTx, cb *dominio.Comprobante) error {
	return persistirRegistrado(ctx, tx, cb, anioDeFecha(cb.Fecha))
}

// persistirRegistrado asigna correlativo y sello, inserta y audita.
// Lo usan Registrar, RegistrarBorrador, la contrapartida y la importación
// de paquetes. IMPORTANTE: solo usa métodos del tx (una única conexión);
// las lecturas de contexto se hacen ANTES de abrir la transacción.
func persistirRegistrado(ctx context.Context, tx puertos.AlmacenTx, cb *dominio.Comprobante, anio int) error {
	// Correlativo sin huecos por tipo y ejercicio (RN-05), dentro de la Tx.
	n, err := tx.UltimoNumero(ctx, cb.EmpresaID, cb.Tipo, cb.EjercicioID)
	if err != nil {
		return err
	}
	cb.NumeroSecuencial = n + 1
	cb.Estado = dominio.ERegistrado
	cb.Sello = cb.CalcularSello()

	if err := tx.InsertarComprobante(ctx, cb); err != nil {
		return err
	}
	// Bitácora encadenada + outbox (ADR-005) en la misma transacción.
	ult, err := bitacoraPrev(ctx, tx)
	if err != nil {
		return err
	}
	entrada := dominio.SellarEntrada(ult, cb.CreadoEn, cb.UsuarioID, "ComprobanteRegistrado",
		"comprobante", cb.ID,
		fmt.Sprintf(`{"etiqueta":"%s","fecha":"%s","importe_cup":"%s","movimientos":%d}`,
			cb.Etiqueta(anio), cb.Fecha, dominio.TextoDesdeCentavos(cbTotalCUP(cb)), len(cb.Movimientos)))
	if err := tx.InsertarBitacora(ctx, &entrada); err != nil {
		return err
	}
	payload, _ := json.Marshal(map[string]any{
		"comprobante_id": cb.ID, "etiqueta": cb.Etiqueta(anio), "fecha": cb.Fecha,
		"usuario": cb.UsuarioID, "sello": cb.Sello,
	})
	return tx.InsertarOutbox(ctx, dominio.EventoDominio{
		ID: dominio.NuevoUUID(), Agregado: "comprobante", Evento: "ComprobanteRegistrado",
		Payload: string(payload),
	})
}

// anioDeFecha: "2026-12-10" -> 2026. El año del ejercicio coincide siempre
// con el de la fecha (INV-PERIODO la resuelve dentro del ejercicio), así la
// etiqueta no exige lecturas dentro de la transacción.
func anioDeFecha(f string) int {
	var a int
	_, _ = fmt.Sscanf(f, "%d", &a) // prefijo del año de la fecha ISO; 0 si no parsea
	return a
}

func cbTotalCUP(cb *dominio.Comprobante) int64 {
	var t int64
	for _, m := range cb.Movimientos {
		t += m.DebitoCUP
	}
	return t
}

// GuardarBorrador — persistencia ligera para trabajo en curso.
// No aplica invariantes de cuadre; sí exige cuentas válidas y período abierto.
func (s *Registro) GuardarBorrador(ctx context.Context, e ComprobanteEntrada) (*dominio.Comprobante, error) {
	u, err := s.usuario(ctx, e.Usuario)
	if err != nil {
		return nil, err
	}
	if u.SoloLectura() {
		return nil, ErrorPermisoAPI(u.Rol)
	}
	fecha := strings.TrimSpace(e.Fecha)
	if !fechaValida(fecha) {
		return nil, &ErrorPeticion{Mensaje: fmt.Sprintf("fecha inválida %s (use AAAA-MM-DD)", fecha)}
	}
	periodo, ejercicio, err := s.almacen.PeriodoPorFecha(ctx, fecha)
	if err != nil || periodo.Estado != dominio.Abierto {
		return nil, dominio.ErrPeriodo()
	}
	empresaID, _, _ := s.almacen.EmpresaActual(ctx)
	tipo := dominio.TipoComprobante(e.Tipo)
	if tipo == "" {
		tipo = dominio.TOperaciones
	}
	cb := &dominio.Comprobante{
		ID: dominio.NuevoUUID(), EmpresaID: empresaID, Tipo: tipo, Fecha: fecha,
		PeriodoID: periodo.ID, EjercicioID: ejercicio.ID, Estado: dominio.EBorrador,
		Descripcion: e.Descripcion, Moneda: dominio.Moneda(e.Moneda),
		UsuarioID: e.Usuario, CreadoEn: ahora(), ContraparteDe: e.ContraparteDe,
	}
	if cb.Moneda == "" {
		cb.Moneda = dominio.CUP
	}
	linea := 0
	for _, me := range e.Movimientos {
		cod := strings.TrimSpace(me.Cuenta)
		if cod == "" {
			continue
		}
		debe, err1 := dominio.CentavosDesdeTexto(me.Debito)
		haber, err2 := dominio.CentavosDesdeTexto(me.Credito)
		if err1 != nil || err2 != nil {
			return nil, &ErrorPeticion{Mensaje: "importe inválido en borrador"}
		}
		if debe == 0 && haber == 0 {
			continue
		}
		if _, err := s.almacen.CuentaPorCodigo(ctx, cod); err != nil {
			return nil, dominio.ErrCuenta(cod)
		}
		moneda := me.Moneda
		if moneda == "" {
			moneda = string(dominio.CUP)
		}
		tasa := dominio.ConvencionTasaCUP
		if moneda != string(dominio.CUP) {
			t, err := s.almacen.TasaVigente(ctx, moneda, fecha)
			if err != nil {
				return nil, dominio.ErrTasa(moneda, fecha)
			}
			tasa = t.Tasa
		}
		linea++
		m := dominio.Movimiento{
			ID: dominio.NuevoUUID(), ComprobanteID: cb.ID, Linea: linea,
			Cuenta: cod, Tercero: me.Tercero, Centro: me.Centro,
			Moneda: dominio.Moneda(moneda), Debito: debe, Credito: haber, Tasa: tasa,
			DebitoCUP: dominio.ConvertirACUP(debe, tasa), CreditoCUP: dominio.ConvertirACUP(haber, tasa),
		}
		if moneda == string(dominio.CUP) {
			m.DebitoCUP, m.CreditoCUP = debe, haber
		}
		cb.Movimientos = append(cb.Movimientos, m)
	}
	if len(cb.Movimientos) == 0 {
		return nil, &ErrorPeticion{Mensaje: "el borrador no tiene movimientos"}
	}
	err = s.almacen.Tx(ctx, func(tx puertos.AlmacenTx) error {
		if err := tx.InsertarComprobante(ctx, cb); err != nil {
			return err
		}
		ult, err := bitacoraPrev(ctx, tx)
		if err != nil {
			return err
		}
		ent := dominio.SellarEntrada(ult, cb.CreadoEn, cb.UsuarioID, "BorradorGuardado",
			"comprobante", cb.ID, `{"fecha":"`+cb.Fecha+`"}`)
		return tx.InsertarBitacora(ctx, &ent)
	})
	if err != nil {
		return nil, err
	}
	return cb, nil
}

// RegistrarBorrador promueve un borrador a registrado: validación completa,
// correlativo y sello (transición Borrador -> Registrado, D4 §3.1).
func (s *Registro) RegistrarBorrador(ctx context.Context, id, usuario string) (*dominio.Comprobante, error) {
	u, err := s.usuario(ctx, usuario)
	if err != nil {
		return nil, err
	}
	if u.SoloLectura() {
		return nil, ErrorPermisoAPI(u.Rol)
	}
	cb, err := s.almacen.ComprobantePorID(ctx, id)
	if err != nil {
		return nil, &ErrorNoEncontrado{Mensaje: "comprobante no encontrado"}
	}
	if cb.Estado != dominio.EBorrador {
		return nil, &dominio.ErrorInvariante{Codigo: "INV-ESTADO",
			Mensaje: "el comprobante no está en estado borrador"}
	}
	// Revalida por la vía canónica: reconstruye la entrada desde el borrador.
	e := ComprobanteEntrada{
		Tipo: string(cb.Tipo), Fecha: cb.Fecha, Descripcion: cb.Descripcion,
		Moneda: string(cb.Moneda), Usuario: usuario, ContraparteDe: cb.ContraparteDe,
	}
	for _, m := range cb.Movimientos {
		e.Movimientos = append(e.Movimientos, dominio.MovimientoEntrada{
			Cuenta: m.Cuenta, Tercero: m.Tercero, Centro: m.Centro, Moneda: string(m.Moneda),
			Debito: dominio.TextoDesdeCentavos(m.Debito), Credito: dominio.TextoDesdeCentavos(m.Credito),
		})
	}
	nuevo, _, err := s.analizar(ctx, e)
	if err != nil {
		return nil, err
	}
	nuevo.ID = cb.ID // conserva identidad del borrador
	nuevo.UsuarioID = cb.UsuarioID
	nuevo.CreadoEn = ahora()
	for i := range nuevo.Movimientos { // remapa las líneas al ID conservado
		nuevo.Movimientos[i].ComprobanteID = cb.ID
	}
	err = s.almacen.Tx(ctx, func(tx puertos.AlmacenTx) error {
		// Elimina los movimientos del borrador y el comprobante; reinserta registrado.
		if err := tx.EliminarComprobanteBorrador(ctx, cb.ID); err != nil {
			return err
		}
		return persistirRegistrado(ctx, tx, nuevo, anioDeFecha(nuevo.Fecha))
	})
	if err != nil {
		return nil, err
	}
	return nuevo, nil
}

// DescartarBorrador — único borrado permitido (el libro registrado es
// de solo anexión; un borrador aún no entró al libro).
func (s *Registro) DescartarBorrador(ctx context.Context, id, usuario string) error {
	u, err := s.usuario(ctx, usuario)
	if err != nil {
		return err
	}
	if u.SoloLectura() {
		return ErrorPermisoAPI(u.Rol)
	}
	cb, err := s.almacen.ComprobantePorID(ctx, id)
	if err != nil {
		return &ErrorNoEncontrado{Mensaje: "comprobante no encontrado"}
	}
	if cb.Estado != dominio.EBorrador {
		return dominio.ErrInmut()
	}
	return s.almacen.Tx(ctx, func(tx puertos.AlmacenTx) error {
		if err := tx.EliminarComprobanteBorrador(ctx, id); err != nil {
			return err
		}
		ult, err := bitacoraPrev(ctx, tx)
		if err != nil {
			return err
		}
		ent := dominio.SellarEntrada(ult, ahora(), usuario, "BorradorDescartado", "comprobante", id, `{}`)
		return tx.InsertarBitacora(ctx, &ent)
	})
}

// EmitirContrapartida (UC-03): invierte débitos y créditos del original,
// que queda marcado "Contrapartido" y enlazado por bitácora (RN-02).
func (s *Registro) EmitirContrapartida(ctx context.Context, id, motivo, usuario string) (*dominio.Comprobante, error) {
	u, err := s.usuario(ctx, usuario)
	if err != nil {
		return nil, err
	}
	if u.SoloLectura() {
		return nil, ErrorPermisoAPI(u.Rol)
	}
	if !u.PuedeRegistrar() {
		return nil, &dominio.ErrorPermiso{Mensaje: "Permiso denegado: el rol " + u.Rol + " no emite contrapartidas"}
	}
	orig, err := s.almacen.ComprobantePorID(ctx, id)
	if err != nil {
		return nil, &ErrorNoEncontrado{Mensaje: "comprobante no encontrado"}
	}
	if orig.Estado != dominio.ERegistrado {
		return nil, &dominio.ErrorInvariante{Codigo: "INV-ESTADO",
			Mensaje: "solo se contrapartide un comprobante registrado"}
	}
	// La contrapartida lleva la fecha del original si su período sigue
	// abierto; si no, la fecha actual en un período abierto.
	fecha := orig.Fecha
	if p, _, err := s.almacen.PeriodoPorFecha(ctx, fecha); err != nil || p.Estado != dominio.Abierto {
		fecha = time.Now().Format("2006-01-02")
	}
	e := ComprobanteEntrada{
		Tipo: string(dominio.TContrapartida), Fecha: fecha,
		Descripcion: "Contrapartida de " + orig.Etiqueta(0) + ": " + motivo,
		Usuario:     usuario, ContraparteDe: orig.ID,
	}
	if orig.Moneda != "" {
		e.Moneda = string(orig.Moneda)
	}
	for _, m := range orig.Movimientos {
		// Inversión exacta: conserva tasa e importes CUP congelados.
		e.Movimientos = append(e.Movimientos, dominio.MovimientoEntrada{
			Cuenta: m.Cuenta, Tercero: m.Tercero, Centro: m.Centro, Moneda: string(m.Moneda),
			Debito: dominio.TextoDesdeCentavos(m.Credito), Credito: dominio.TextoDesdeCentavos(m.Debito),
		})
	}
	cb, _, err := s.analizar(ctx, e)
	if err != nil {
		return nil, err
	}
	err = s.almacen.Tx(ctx, func(tx puertos.AlmacenTx) error {
		if err := persistirRegistrado(ctx, tx, cb, anioDeFecha(cb.Fecha)); err != nil {
			return err
		}
		// El original queda Contrapartido; su contenido no cambia.
		if err := tx.ActualizarEstadoComprobante(ctx, orig.ID, dominio.EContrapartido); err != nil {
			return err
		}
		ult, err := bitacoraPrev(ctx, tx)
		if err != nil {
			return err
		}
		ent := dominio.SellarEntrada(ult, ahora(), usuario, "ContrapartidaEmitida",
			"comprobante", cb.ID,
			fmt.Sprintf(`{"original":"%s","motivo":%q}`, orig.ID, motivo))
		if err := tx.InsertarBitacora(ctx, &ent); err != nil {
			return err
		}
		return tx.InsertarOutbox(ctx, dominio.EventoDominio{
			ID: dominio.NuevoUUID(), Agregado: "comprobante", Evento: "ContrapartidaEmitida",
			Payload: fmt.Sprintf(`{"original":"%s","contrapartida":"%s","motivo":%q}`, orig.ID, cb.ID, motivo),
		})
	})
	if err != nil {
		return nil, err
	}
	return cb, nil
}

// ---------------------------------------------------------------------------
// Mayor y submayor (RF-035) con filtros y saldo acumulado.
// ---------------------------------------------------------------------------

// Mayor — type forma parte del contrato del paquete (ver D4).
type Mayor struct {
	Cuenta       dominio.Cuenta
	Filas        []puertos.FilaMayor
	SaldoInicial int64
	SaldoFinal   int64
	Tercero      string
}

// Mayor es el resultado del submayor con saldos.
func (s *Registro) Mayor(ctx context.Context, cuenta, desde, hasta, tercero string) (*Mayor, error) {
	cuenta = strings.TrimSpace(cuenta)
	if cuenta == "" {
		return nil, &ErrorPeticion{Mensaje: "parámetro requerido: cuenta"}
	}
	if desde != "" && !fechaValida(desde) {
		return nil, &ErrorPeticion{Mensaje: "parámetro desde inválido"}
	}
	if hasta != "" && !fechaValida(hasta) {
		return nil, &ErrorPeticion{Mensaje: "parámetro hasta inválido"}
	}
	c, err := s.almacen.CuentaPorCodigo(ctx, cuenta)
	if err != nil {
		return nil, &ErrorNoEncontrado{Mensaje: "cuenta no encontrada: " + cuenta}
	}
	filas, ini, fin, err := s.almacen.MayorCuenta(ctx, cuenta, desde, hasta, tercero)
	if err != nil {
		return nil, err
	}
	return &Mayor{Cuenta: c, Filas: filas, SaldoInicial: ini, SaldoFinal: fin, Tercero: tercero}, nil
}

func fechaValida(s string) bool {
	if len(s) != 10 || s[4] != '-' || s[7] != '-' {
		return false
	}
	_, err := time.Parse("2006-01-02", s)
	return err == nil
}

var _ = errors.Is
var _ = sql.ErrNoRows
var _ = context.Background
