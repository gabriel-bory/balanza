// Adaptador HTTP · módulos de Inventarios y Nómina (Bloques C y D, v0.2.0).
// Mismo paquete que httpapi.go: los errores del núcleo se mapean con
// mapearError (422 INV-*, 403 PERMISO, 400 PETICION…), la identidad sale de
// la sesión activa y las mutaciones exigen el token CSRF del middleware.

package httpapi

import (
	"net/http"
	"strconv"

	"balanza/internal/nucleo/dominio"
	"balanza/internal/nucleo/puertos"
	"balanza/internal/nucleo/servicios"
)

// ---------------------------------------------------------------------------
// Inventarios y kardex (inventario.feature)
// ---------------------------------------------------------------------------

// dtoArticulo — ficha del inventario para la API/UI.
type dtoArticulo struct {
	Codigo           string `json:"codigo"`
	Nombre           string `json:"nombre"`
	Unidad           string `json:"unidad"`
	Almacen          string `json:"almacen"`
	CuentaInventario string `json:"cuenta_inventario"`
	CuentaGasto      string `json:"cuenta_gasto"`
	Centro           string `json:"centro"`
	Existencia       int64  `json:"existencia"`
	CostoPromedio    string `json:"costo_promedio"`
	Valor            string `json:"valor_inventario"`
}

func aDTOArticulo(a puertos.Articulo) dtoArticulo {
	return dtoArticulo{Codigo: a.Codigo, Nombre: a.Nombre, Unidad: a.Unidad, Almacen: a.Almacen,
		CuentaInventario: a.CuentaInventario, CuentaGasto: a.CuentaGasto, Centro: a.Centro,
		Existencia:    a.Existencia,
		CostoPromedio: dominio.TextoDesdeCentavos(a.CostoPromedio),
		Valor:         dominio.TextoDesdeCentavos(a.ValorInventario())}
}

// listarInventario — almacenes, artículos valorizados y ajustes pendientes.
func (s *Servidor) listarInventario(w http.ResponseWriter, r *http.Request) {
	almacenes, articulos, ajustes, err := s.inventario.Listar(r.Context())
	if err != nil {
		mapearError(w, err)
		return
	}
	out := make([]dtoArticulo, 0, len(articulos))
	var valorTotal int64
	for _, a := range articulos {
		out = append(out, aDTOArticulo(a))
		valorTotal += a.ValorInventario()
	}
	ajustesOut := make([]map[string]any, 0, len(ajustes))
	for _, a := range ajustes {
		ajustesOut = append(ajustesOut, map[string]any{
			"id": a.ID, "articulo": a.Articulo, "fecha": a.Fecha,
			"existencia_libro": a.ExistenciaLibro, "existencia_fisica": a.ExistenciaFisica,
			"diferencia": a.Diferencia, "estado": a.Estado,
			"solicitado_por": a.SolicitadoPor, "motivo": a.Motivo})
	}
	escribirJSON(w, http.StatusOK, map[string]any{
		"almacenes": almacenes, "articulos": out,
		"valor_total":        dominio.TextoDesdeCentavos(valorTotal),
		"ajustes_pendientes": ajustesOut, "total_articulos": len(out)})
}

// kardexArticulo — ficha del kardex: entradas, salidas y saldos valorizados.
func (s *Servidor) kardexArticulo(w http.ResponseWriter, r *http.Request) {
	art, movs, err := s.inventario.Kardex(r.Context(), r.PathValue("codigo"))
	if err != nil {
		mapearError(w, err)
		return
	}
	filas := make([]map[string]any, 0, len(movs))
	for _, m := range movs {
		filas = append(filas, map[string]any{
			"id": m.ID, "tipo": m.Tipo, "fecha": m.Fecha,
			"cantidad": m.Cantidad, "costo_unitario": dominio.TextoDesdeCentavos(m.CostoUnitario),
			"importe":            dominio.TextoDesdeCentavos(m.Importe),
			"existencia_despues": m.ExistenciaDespues,
			"costo_prom_despues": dominio.TextoDesdeCentavos(m.CostoPromDespues),
			"comprobante_id":     m.ComprobanteID, "detalle": m.Detalle,
			"usuario": m.UsuarioID, "aprobado_por": m.AprobadoPor})
	}
	escribirJSON(w, http.StatusOK, map[string]any{
		"articulo": aDTOArticulo(art), "movimientos": filas})
}

// entradaInventario — compra que recalcula el costo promedio (escenario 1).
func (s *Servidor) entradaInventario(w http.ResponseWriter, r *http.Request) {
	var e servicios.EntradaInventarioEntrada
	if err := cuerpo(r, &e); err != nil {
		mapearError(w, &servicios.ErrorPeticion{Mensaje: "cuerpo JSON inválido"})
		return
	}
	e.Usuario = s.usuarioDe(r)
	art, cb, err := s.inventario.RegistrarEntrada(r.Context(), e)
	if err != nil {
		mapearError(w, err)
		return
	}
	escribirJSON(w, http.StatusCreated, map[string]any{
		"articulo": aDTOArticulo(*art), "comprobante_id": cb.ID,
		"comprobante_etiqueta": cb.Etiqueta(extraerAnioDeFecha(cb.Fecha)),
		"mensaje":              "entrada registrada: libro + kardex en una transacción",
	})
}

// salidaInventario — consumo valorizado al costo promedio vigente.
func (s *Servidor) salidaInventario(w http.ResponseWriter, r *http.Request) {
	var e servicios.SalidaInventarioEntrada
	if err := cuerpo(r, &e); err != nil {
		mapearError(w, &servicios.ErrorPeticion{Mensaje: "cuerpo JSON inválido"})
		return
	}
	e.Usuario = s.usuarioDe(r)
	art, cb, err := s.inventario.RegistrarSalida(r.Context(), e)
	if err != nil {
		mapearError(w, err)
		return
	}
	escribirJSON(w, http.StatusCreated, map[string]any{
		"articulo": aDTOArticulo(*art), "comprobante_id": cb.ID,
		"comprobante_etiqueta": cb.Etiqueta(extraerAnioDeFecha(cb.Fecha)),
		"mensaje":              "salida valorizada al costo promedio vigente",
	})
}

// registrarAjuste — conteo físico: queda "Pendiente de aprobación".
func (s *Servidor) registrarAjuste(w http.ResponseWriter, r *http.Request) {
	var e servicios.AjusteEntrada
	if err := cuerpo(r, &e); err != nil {
		mapearError(w, &servicios.ErrorPeticion{Mensaje: "cuerpo JSON inválido"})
		return
	}
	e.Usuario = s.usuarioDe(r)
	aj, err := s.inventario.RegistrarAjuste(r.Context(), e)
	if err != nil {
		mapearError(w, err)
		return
	}
	escribirJSON(w, http.StatusCreated, map[string]any{
		"ajuste": aj, "estado": "Pendiente de aprobación",
		"mensaje": "ajuste por conteo físico registrado: requiere la aprobación de un segundo usuario"})
}

// aprobarAjuste — segunda persona: comprobante de la diferencia + kardex.
func (s *Servidor) aprobarAjuste(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Motivo string `json:"motivo"`
	}
	_ = cuerpo(r, &req) // cuerpo opcional
	aj, cb, err := s.inventario.AprobarAjuste(r.Context(), r.PathValue("id"), s.usuarioDe(r))
	if err != nil {
		mapearError(w, err)
		return
	}
	resp := map[string]any{
		"ajuste": aj, "estado": "Aprobado",
		"mensaje": "ajuste aprobado: comprobante de la diferencia emitido y kardex actualizado",
	}
	if cb != nil {
		resp["comprobante_id"] = cb.ID
		resp["comprobante_etiqueta"] = cb.Etiqueta(extraerAnioDeFecha(cb.Fecha))
	}
	escribirJSON(w, http.StatusOK, resp)
}

// listarAjustes — ajustes por estado (vacío = todos).
func (s *Servidor) listarAjustes(w http.ResponseWriter, r *http.Request) {
	ajustes, err := s.inventario.Ajustes(r.Context(), r.URL.Query().Get("estado"))
	if err != nil {
		mapearError(w, err)
		return
	}
	escribirJSON(w, http.StatusOK, map[string]any{"ajustes": ajustes, "total": len(ajustes)})
}

// ---------------------------------------------------------------------------
// Nómina cubana (nomina.feature · Ley 149/2022)
// ---------------------------------------------------------------------------

// listarTrabajadores — solo rol Nómina: identidad descifrada (los demás
// roles reciben 403 PERMISO; el reporte agregado está en /v1/nomina/reporte).
func (s *Servidor) listarTrabajadores(w http.ResponseWriter, r *http.Request) {
	trs, err := s.nomina.Trabajadores(r.Context(), s.usuarioDe(r))
	if err != nil {
		mapearError(w, err)
		return
	}
	escribirJSON(w, http.StatusOK, map[string]any{"trabajadores": trs, "total": len(trs)})
}

// altaTrabajador — rol Nómina: la identidad se cifra antes de persistir.
func (s *Servidor) altaTrabajador(w http.ResponseWriter, r *http.Request) {
	var e servicios.TrabajadorEntrada
	if err := cuerpo(r, &e); err != nil {
		mapearError(w, &servicios.ErrorPeticion{Mensaje: "cuerpo JSON inválido"})
		return
	}
	e.Usuario = s.usuarioDe(r)
	tr, err := s.nomina.AltaTrabajador(r.Context(), e)
	if err != nil {
		mapearError(w, err)
		return
	}
	escribirJSON(w, http.StatusCreated, map[string]any{
		"trabajador": tr,
		"mensaje":    "trabajador registrado: identidad cifrada en reposo (AES-256-GCM, Ley 149/2022)"})
}

// conceptosNomina — catálogo firmado con la tasa vigente a la fecha.
func (s *Servidor) conceptosNomina(w http.ResponseWriter, r *http.Request) {
	fecha := r.URL.Query().Get("fecha")
	if fecha == "" {
		fecha = "2026-12-31"
	}
	conceptos, err := s.nomina.Conceptos(r.Context(), fecha)
	if err != nil {
		mapearError(w, err)
		return
	}
	escribirJSON(w, http.StatusOK, map[string]any{"conceptos": conceptos, "total": len(conceptos)})
}

// publicarTasaNomina — cambio de tasa con vigencia (escenario 2).
func (s *Servidor) publicarTasaNomina(w http.ResponseWriter, r *http.Request) {
	var e servicios.TasaConceptoEntrada
	if err := cuerpo(r, &e); err != nil {
		mapearError(w, &servicios.ErrorPeticion{Mensaje: "cuerpo JSON inválido"})
		return
	}
	e.Usuario = s.usuarioDe(r)
	tc, err := s.nomina.PublicarTasa(r.Context(), e)
	if err != nil {
		mapearError(w, err)
		return
	}
	escribirJSON(w, http.StatusCreated, map[string]any{
		"tasa": tc, "mensaje": "tasa publicada: rige desde su fecha de vigencia; la historia no se edita"})
}

// procesarNomina — rol Nómina: calcula el período con las tasas vigentes.
func (s *Servidor) procesarNomina(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Anio int `json:"anio"`
		Mes  int `json:"mes"`
	}
	if err := cuerpo(r, &req); err != nil {
		mapearError(w, &servicios.ErrorPeticion{Mensaje: "cuerpo JSON inválido"})
		return
	}
	n, err := s.nomina.Procesar(r.Context(), req.Anio, req.Mes, s.usuarioDe(r))
	if err != nil {
		mapearError(w, err)
		return
	}
	escribirJSON(w, http.StatusCreated, map[string]any{"nomina": n,
		"mensaje": "nómina procesada con las tasas vigentes al período; contabilícela para emitir el asiento"})
}

// contabilizarNomina — aprueba y emite el comprobante de la nómina.
func (s *Servidor) contabilizarNomina(w http.ResponseWriter, r *http.Request) {
	n, cb, err := s.nomina.Contabilizar(r.Context(), r.PathValue("id"), s.usuarioDe(r))
	if err != nil {
		mapearError(w, err)
		return
	}
	escribirJSON(w, http.StatusOK, map[string]any{
		"nomina": n, "estado": "Contabilizada",
		"comprobante_id": cb.ID, "comprobante_etiqueta": cb.Etiqueta(extraerAnioDeFecha(cb.Fecha)),
		"mensaje": "nómina contabilizada: gastos por centro de costo y pasivos por pagar"})
}

// reporteNomina — totales por concepto y centro; líneas individuales solo
// para el rol Nómina (enmascaramiento por rol, escenario 3 del feature).
func (s *Servidor) reporteNomina(w http.ResponseWriter, r *http.Request) {
	anio, _ := strconv.Atoi(r.URL.Query().Get("anio"))
	mes, _ := strconv.Atoi(r.URL.Query().Get("mes"))
	if anio == 0 {
		anio = 2026
	}
	if mes == 0 {
		mes = 12
	}
	rep, err := s.nomina.Reporte(r.Context(), anio, mes, s.usuarioDe(r))
	if err != nil {
		mapearError(w, err)
		return
	}
	if !rep.DetalleIndividual {
		rep.Lineas = []servicios.LineaReporte{}
	}
	escribirJSON(w, http.StatusOK, rep)
}

// exportarDatos — Ley 149/2022: finalidad obligatoria + mínimo necesario.
func (s *Servidor) exportarDatos(w http.ResponseWriter, r *http.Request) {
	var e servicios.ExportacionEntrada
	if err := cuerpo(r, &e); err != nil {
		mapearError(w, &servicios.ErrorPeticion{Mensaje: "cuerpo JSON inválido"})
		return
	}
	e.Usuario = s.usuarioDe(r)
	res, err := s.nomina.ExportarDatos(r.Context(), e)
	if err != nil {
		mapearError(w, err)
		return
	}
	escribirJSON(w, http.StatusOK, res)
}

// accesosDatos — trazabilidad de exportaciones (Ley 149/2022).
func (s *Servidor) accesosDatos(w http.ResponseWriter, r *http.Request) {
	accesos, err := s.nomina.AccesosRegistrados(r.Context())
	if err != nil {
		mapearError(w, err)
		return
	}
	escribirJSON(w, http.StatusOK, map[string]any{"accesos": accesos, "total": len(accesos)})
}
