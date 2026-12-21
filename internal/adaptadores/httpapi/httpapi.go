// Package httpapi implementa el adaptador REST /v1 (D4 §8). Los errores 422 devuelven
// el identificador exacto de la invariante violada, el mismo de la
// especificación BDD. La UI estática se sirve desde el mismo binario (ADR-002).
package httpapi

import (
	"compress/gzip"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"balanza/internal/adaptadores/seg"
	"balanza/internal/nucleo/dominio"
	"balanza/internal/nucleo/puertos"
	"balanza/internal/nucleo/servicios"
)

// Servidor canaliza el almacén y los servicios del hexágono hacia HTTP.
type Servidor struct {
	almacen     puertos.Almacen
	registro    *servicios.Registro
	informes    *servicios.Informes
	cierre      *servicios.Cierre
	sync        *servicios.Sync
	respaldos   *servicios.RespaldoSvc
	tasas       *servicios.Tasas
	facturacion *servicios.Facturacion
	aft         *servicios.AFT
	inventario  *servicios.Inventario // kardex a costo promedio (Bloque C)
	nomina      *servicios.Nomina     // nómina cubana + Ley 149/2022 (Bloque D)
	sesiones    *seg.GestorSesiones   // autenticación real (Bloque A.1)
	segura      bool                  // cookies Secure (TLS activo)
	version     string
	volcar      func() ([]byte, error) // instantánea consistente (VACUUM INTO)
	resembrarF  func() error           // restablecer escenario demo
	webFS       fs.FS                  // UI estática embebida (ADR-002)
	limite      limiteTasa             // rate limiting por cliente (FASE 2)
}

// claveContextoSesion — clave tipada para el contexto de petición.
type claveContextoSesion struct{}

// cabeceraCSRF — nombre del token sincronizador. Go canonicaliza a "X-Csrf";
// HTTP es insensible a mayúsculas: el navegador envía cualquiera de las dos.
const cabeceraCSRF = "X-Csrf"

// fsVacio: FS sin archivos para pruebas (evita pánico si webFS es nil).
type fsVacio struct{}

func (fsVacio) Open(string) (fs.File, error) { return nil, fs.ErrNotExist }

// Nuevo construye el Servidor con sus dependencias inyectadas.
func Nuevo(a puertos.Almacen, r *servicios.Registro, i *servicios.Informes, c *servicios.Cierre,
	s *servicios.Sync, rs *servicios.RespaldoSvc, t *servicios.Tasas, f *servicios.Facturacion,
	af *servicios.AFT, inv *servicios.Inventario, nom *servicios.Nomina,
	sesiones *seg.GestorSesiones, version string,
	volcar func() ([]byte, error), resembrarFn func() error, webFS fs.FS) *Servidor {
	if webFS == nil {
		webFS = fsVacio{} // defensivo: sin UI embebida (pruebas), 404 limpio en /
	}
	return &Servidor{almacen: a, registro: r, informes: i, cierre: c, sync: s,
		respaldos: rs, tasas: t, facturacion: f, aft: af, inventario: inv, nomina: nom,
		sesiones: sesiones,
		version:  version, volcar: volcar, resembrarF: resembrarFn, webFS: webFS}
}

// ---------------------------------------------------------------------------
// Autenticación por sesión (Bloque A.1) y CSRF sincronizador (A.3)
// ---------------------------------------------------------------------------

// rutaPublica — sin sesión: salud (monitoría) y login.
func rutaPublica(p string) bool {
	return p == "/v1/salud" || p == "/v1/auth/login"
}

// rutaSoloAutenticacion — accesibles con clave inicial pendiente.
func rutaSoloAutenticacion(p string) bool {
	return strings.HasPrefix(p, "/v1/auth/")
}

// proteger — middleware de sesión: valida la cookie firmada, exige cambio
// de clave inicial y aplica el token CSRF sincronizador en las mutaciones.
func (s *Servidor) proteger(siguiente http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		p := r.URL.Path
		if !strings.HasPrefix(p, "/v1/") || rutaPublica(p) {
			siguiente.ServeHTTP(w, r) // UI estática y monitoreo: sin sesión
			return
		}
		if s.sesiones == nil { // defensivo (pruebas sin autenticación)
			siguiente.ServeHTTP(w, r)
			return
		}
		cookie, err := r.Cookie(seg.CookieSesion)
		if err != nil || cookie.Value == "" {
			escribirJSON(w, http.StatusUnauthorized, map[string]any{"error": "SESION",
				"mensaje": "inicie sesión para usar la API"})
			return
		}
		sesion, err := s.sesiones.Validar(r.Context(), cookie.Value)
		if err != nil {
			escribirJSON(w, http.StatusUnauthorized, map[string]any{"error": "SESION",
				"mensaje": err.Error() + "; inicie sesión de nuevo"})
			return
		}
		// Cambio obligatorio de clave inicial: solo /v1/auth/*.
		if sesion.DebeCambiarClave && !rutaSoloAutenticacion(p) {
			escribirJSON(w, http.StatusForbidden, map[string]any{"error": "CLAVE_INICIAL",
				"mensaje": "debe cambiar la clave inicial antes de continuar",
				"ayuda":   "Use la pantalla Cambiar clave o POST /v1/auth/cambiar-clave"})
			return
		}
		// CSRF sincronizador (A.3): las mutaciones llevan el token de la
		// sesión en X-CSRF, además de la verificación de Origin del blindaje.
		if r.Method != http.MethodGet && r.Method != http.MethodHead && p != "/v1/auth/login" {
			if r.Header.Get(cabeceraCSRF) != sesion.CSRF {
				escribirJSON(w, http.StatusForbidden, map[string]any{"error": "CSRF",
					"mensaje": "token CSRF ausente o inválido (cabecera X-CSRF)"})
				return
			}
		}
		siguiente.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), claveContextoSesion{}, sesion)))
	})
}

// sesionDe extrae la sesión activa inyectada por proteger (nil si no hay).
func sesionDe(r *http.Request) *seg.SesionActiva {
	s, _ := r.Context().Value(claveContextoSesion{}).(*seg.SesionActiva)
	return s
}

// ActivarHSTS — marca el servidor como servido sobre TLS: cookies Secure
// y cabecera Strict-Transport-Security (Bloque A.3).
func (s *Servidor) ActivarHSTS() {
	s.segura = true
}

// blindar: middleware de seguridad (FASE 2, OWASP ASVS).
//   - Cabeceras: CSP estricta, nosniff, frame-deny, referrer, permissions.
//   - Anti-CSRF: las mutaciones exigen Origin del propio host y JSON.
//   - Rate limiting: cubo por cliente (protege al Core local del abuso).
//   - Method override y body limit ya cubiertos por ServeMux/lectura.
func (s *Servidor) blindar(siguiente http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		h := w.Header()
		h.Set("Content-Security-Policy",
			"default-src 'self'; script-src 'self'; style-src 'self' 'unsafe-inline'; img-src 'self' data:; "+
				"connect-src 'self'; font-src 'self'; object-src 'none'; frame-ancestors 'none'; "+
				"base-uri 'none'; form-action 'self'")
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("X-Frame-Options", "DENY")
		h.Set("Referrer-Policy", "no-referrer")
		h.Set("Permissions-Policy", "camera=(), microphone=(), geolocation=(), payment=()")
		if s.segura {
			h.Set("Strict-Transport-Security", "max-age=31536000; includeSubDomains")
		}
		if strings.HasPrefix(r.URL.Path, "/v1/") {
			h.Set("Cache-Control", "no-store")
		}

		// Anti-CSRF (OWASP A01): mutaciones solo same-origin con cuerpo JSON.
		if r.Method == http.MethodPost || r.Method == http.MethodPut ||
			r.Method == http.MethodPatch || r.Method == http.MethodDelete {
			if org := r.Header.Get("Origin"); org != "" && !mismoOrigen(org, r) {
				escribirJSON(w, http.StatusForbidden, map[string]any{"error": "ORIGEN",
					"mensaje": "petición cruzada rechazada (CSRF): origen " + org})
				return
			}
			if ct := r.Header.Get("Content-Type"); r.ContentLength > 0 && ct != "" &&
				!strings.HasPrefix(ct, "application/json") {
				escribirJSON(w, http.StatusUnsupportedMediaType, map[string]any{"error": "TIPO",
					"mensaje": "Content-Type debe ser application/json"})
				return
			}
		}

		if !s.limite.permitido(r) {
			w.Header().Set("Retry-After", "10")
			escribirJSON(w, http.StatusTooManyRequests, map[string]any{"error": "LIMITE",
				"mensaje": "demasiadas peticiones; espere unos segundos"})
			return
		}
		siguiente.ServeHTTP(w, r)
	})
}

// mismoOrigen: compara el header Origin con el Host de la petición.
func mismoOrigen(origen string, r *http.Request) bool {
	host := strings.TrimPrefix(strings.TrimPrefix(origen, "https://"), "http://")
	if i := strings.Index(host, ":"); i >= 0 {
		host = host[:i] // sin puerto: compara solo el nombre de host
	}
	solicitud := r.Host
	if i := strings.Index(solicitud, ":"); i >= 0 {
		solicitud = solicitud[:i]
	}
	return host != "" && strings.EqualFold(host, solicitud)
}

// limiteTasa: cubo de fichas por IP (sin dependencias; proceso local).
type limiteTasa struct {
	mu       sync.Mutex
	clientes map[string]*cubo
}

type cubo struct {
	fichas float64
	ultimo time.Time
}

const (
	tasaRafaga = 120 // fichas máximas acumulables
	tasaPorSeg = 12  // recarga por segundo
)

func (l *limiteTasa) permitido(r *http.Request) bool {
	ip := r.RemoteAddr
	if i := strings.LastIndex(ip, ":"); i >= 0 {
		ip = ip[:i]
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.clientes == nil {
		l.clientes = map[string]*cubo{}
	}
	c, ok := l.clientes[ip]
	if !ok {
		c = &cubo{fichas: tasaRafaga}
		l.clientes[ip] = c
	}
	now := time.Now()
	c.fichas += now.Sub(c.ultimo).Seconds() * tasaPorSeg
	if c.fichas > tasaRafaga {
		c.fichas = tasaRafaga
	}
	c.ultimo = now
	if c.fichas < 1 {
		return false
	}
	c.fichas--
	// Limpieza oportunista de clientes inactivos (>10 min).
	if len(l.clientes) > 512 {
		for k, v := range l.clientes {
			if now.Sub(v.ultimo) > 10*time.Minute {
				delete(l.clientes, k)
			}
		}
	}
	return true
}

// Handler monta la API /v1 y la UI.
func (s *Servidor) Handler() http.Handler {
	mux := http.NewServeMux()

	// --- Los cinco endpoints críticos de D4-20 ---
	mux.HandleFunc("POST /v1/comprobantes", s.registrarComprobante)
	mux.HandleFunc("GET /v1/mayor", s.mayor)
	mux.HandleFunc("POST /v1/ejercicios/{id}/cierre", s.pasoCierre)
	mux.HandleFunc("POST /v1/sync/paquetes", s.importarPaquete)
	mux.HandleFunc("GET /v1/informes/{nombre}", s.informe)

	// --- Autenticación (Bloque A.1: sustituye la cabecera demo X-Usuario) ---
	mux.HandleFunc("POST /v1/auth/login", s.login)
	mux.HandleFunc("POST /v1/auth/logout", s.logout)
	mux.HandleFunc("GET /v1/auth/sesion", s.sesionActual)
	mux.HandleFunc("POST /v1/auth/cambiar-clave", s.cambiarClave)

	// --- Activos fijos y catálogo MINFP (Bloque B) ---
	mux.HandleFunc("GET /v1/activos", s.listarActivos)
	mux.HandleFunc("POST /v1/activos", s.altaActivo)
	mux.HandleFunc("GET /v1/activos/{id}", s.detalleActivo)
	mux.HandleFunc("POST /v1/activos/{id}/traslado", s.trasladarActivo)
	mux.HandleFunc("POST /v1/activos/{id}/baja", s.bajaActivo)
	mux.HandleFunc("GET /v1/minfp", s.catalogoMINFP)
	mux.HandleFunc("GET /v1/minfp/verificar", s.verificarMINFP)

	// --- Inventarios y kardex (inventario.feature · Bloque C) ---
	mux.HandleFunc("GET /v1/inventario", s.listarInventario)
	mux.HandleFunc("GET /v1/inventario/kardex/{codigo}", s.kardexArticulo)
	mux.HandleFunc("POST /v1/inventario/entradas", s.entradaInventario)
	mux.HandleFunc("POST /v1/inventario/salidas", s.salidaInventario)
	mux.HandleFunc("GET /v1/inventario/ajustes", s.listarAjustes)
	mux.HandleFunc("POST /v1/inventario/ajustes", s.registrarAjuste)
	mux.HandleFunc("POST /v1/inventario/ajustes/{id}/aprobar", s.aprobarAjuste)

	// --- Nómina cubana (nomina.feature · Bloque D, Ley 149/2022) ---
	mux.HandleFunc("GET /v1/nomina/trabajadores", s.listarTrabajadores)
	mux.HandleFunc("POST /v1/nomina/trabajadores", s.altaTrabajador)
	mux.HandleFunc("GET /v1/nomina/conceptos", s.conceptosNomina)
	mux.HandleFunc("POST /v1/nomina/tasas", s.publicarTasaNomina)
	mux.HandleFunc("GET /v1/nomina/reporte", s.reporteNomina)
	mux.HandleFunc("POST /v1/nomina/procesar", s.procesarNomina)
	mux.HandleFunc("POST /v1/nomina/{id}/contabilizar", s.contabilizarNomina)
	mux.HandleFunc("POST /v1/nomina/exportar-datos", s.exportarDatos)
	mux.HandleFunc("GET /v1/nomina/accesos", s.accesosDatos)

	// --- Extensión operativa para la UI del MVP ---
	mux.HandleFunc("GET /v1/salud", s.salud)
	mux.HandleFunc("GET /v1/panel", s.panel)
	mux.HandleFunc("GET /v1/usuarios", s.listarUsuarios)
	mux.HandleFunc("GET /v1/cuentas", s.listarCuentas)
	mux.HandleFunc("GET /v1/cuentas/{codigo}", s.detalleCuenta)
	mux.HandleFunc("GET /v1/terceros", s.listarTerceros)
	mux.HandleFunc("GET /v1/centros", s.listarCentros)
	mux.HandleFunc("GET /v1/tasas", s.listarTasas)
	mux.HandleFunc("POST /v1/tasas", s.publicarTasa)
	mux.HandleFunc("GET /v1/ejercicios", s.listarEjercicios)
	mux.HandleFunc("GET /v1/ejercicios/{id}/cierre", s.estadoCierre)
	mux.HandleFunc("POST /v1/periodos/{id}/reabrir", s.reabrirPeriodo)
	mux.HandleFunc("POST /v1/conciliaciones/{id}/clasificar", s.clasificarConciliacion)
	mux.HandleFunc("GET /v1/comprobantes", s.listarComprobantes)
	mux.HandleFunc("POST /v1/comprobantes/validar", s.validarComprobante)
	mux.HandleFunc("GET /v1/comprobantes/{id}", s.detalleComprobante)
	mux.HandleFunc("POST /v1/comprobantes/{id}/registrar", s.registrarBorrador)
	mux.HandleFunc("POST /v1/comprobantes/{id}/contrapartida", s.contrapartida)
	mux.HandleFunc("DELETE /v1/comprobantes/{id}", s.descartarBorrador)
	mux.HandleFunc("GET /v1/bitacora", s.bitacora)
	mux.HandleFunc("GET /v1/bitacora/verificar", s.verificarBitacora)
	mux.HandleFunc("GET /v1/sync/exportar", s.exportarPaquete)
	mux.HandleFunc("GET /v1/sync/demo", s.demoPaquete)
	mux.HandleFunc("GET /v1/sync/notas", s.notasDiferencia)
	mux.HandleFunc("POST /v1/respaldo", s.crearRespaldo)
	mux.HandleFunc("POST /v1/respaldo/restaurar", s.restaurarRespaldo)

	// --- Facturación y tesorería (facturacion.feature) ---
	mux.HandleFunc("GET /v1/facturacion/maestros", s.maestrosFacturacion)
	mux.HandleFunc("GET /v1/facturas", s.listarFacturas)
	mux.HandleFunc("POST /v1/facturas", s.emitirFactura)
	mux.HandleFunc("POST /v1/facturas/validar", s.validarFactura)
	mux.HandleFunc("GET /v1/facturas/{id}", s.detalleFactura)
	mux.HandleFunc("POST /v1/facturas/{id}/anular", s.anularFactura)
	mux.HandleFunc("POST /v1/facturas/{id}/cobros", s.registrarCobro)
	mux.HandleFunc("GET /v1/cobros", s.listarCobros)
	mux.HandleFunc("GET /v1/antiguedad", s.antiguedad)
	mux.HandleFunc("GET /v1/tesoreria", s.tesoreria)
	mux.HandleFunc("POST /v1/admin/resembrar", s.resembrar)

	// UI estática (embebida en el binario, sin dependencias externas: offline-first).
	mux.Handle("/", http.FileServerFS(s.webFS))
	return s.blindar(s.proteger(comprimir(mux)))
}

// ────────────────────────────────────────────────────────────────────────────
// Compresión gzip (FASE 3 · Web Perf)
// ────────────────────────────────────────────────────────────────────────────

// comprimible reporta si un tipo MIME se beneficia de gzip (solo textuales:
// binarios como PNG o WOFF ya van comprimidos y saldrían perdiendo).
func comprimible(tipo string) bool {
	t := strings.ToLower(tipo)
	for _, prefijo := range []string{"text/", "application/json", "application/javascript", "application/xml"} {
		if strings.HasPrefix(t, prefijo) {
			return true
		}
	}
	return strings.Contains(t, "svg") || strings.Contains(t, "csv")
}

// escritorGzip envuelve el ResponseWriter y comprime sobre la marcha cuando el
// handler declara un Content-Type comprimible. La decisión se toma en
// WriteHeader (cuando ya se conoce el tipo), no antes. Implementa
// http.ResponseWriter de forma explícita (sin embebido) para no exponer
// métodos del writer interior sin control.
type escritorGzip struct {
	respuesta http.ResponseWriter
	gz        *gzip.Writer
	activo    bool // comprimiendo (tipo comprimible + cliente acepta)
	cabecera  bool // WriteHeader ya invocado
}

// Header delega las cabeceras al writer interior.
func (e *escritorGzip) Header() http.Header { return e.respuesta.Header() }

func (e *escritorGzip) WriteHeader(codigo int) {
	if e.cabecera {
		return
	}
	e.cabecera = true
	if comprimible(e.respuesta.Header().Get("Content-Type")) {
		h := e.respuesta.Header()
		h.Del("Content-Length") // el tamaño comprimido difiere del plano
		h.Set("Content-Encoding", "gzip")
		h.Add("Vary", "Accept-Encoding")
		e.gz = gzip.NewWriter(e.respuesta)
		e.activo = true
	}
	e.respuesta.WriteHeader(codigo)
}

func (e *escritorGzip) Write(b []byte) (int, error) {
	if !e.cabecera {
		e.WriteHeader(http.StatusOK)
	}
	if e.activo {
		return e.gz.Write(b)
	}
	return e.respuesta.Write(b)
}

// Flush mantiene el streaming sin cortar el gzip.
func (e *escritorGzip) Flush() {
	if e.activo && e.gz != nil {
		_ = e.gz.Flush()
	}
	if f, ok := e.respuesta.(http.Flusher); ok {
		f.Flush()
	}
}

// cerrar termina el flujo gzip (escribe su trailer CRC) antes de devolver
// el control al middleware exterior.
func (e *escritorGzip) cerrar() {
	if e.activo && e.gz != nil {
		_ = e.gz.Close()
	}
}

// comprimir comprime las respuestas textuales cuando el cliente lo acepta.
// Peticiones con Range (descargas parciales) y HEAD pasan sin comprimir para
// no romper la semántica de bytes.
func comprimir(siguiente http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodHead || r.Header.Get("Range") != "" ||
			!strings.Contains(r.Header.Get("Accept-Encoding"), "gzip") {
			siguiente.ServeHTTP(w, r)
			return
		}
		e := &escritorGzip{respuesta: w}
		defer e.cerrar()
		siguiente.ServeHTTP(e, r)
	})
}

// ---------------------------------------------------------------------------
// Utilidades
// ---------------------------------------------------------------------------

func escribirJSON(w http.ResponseWriter, codigo int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(codigo)
	_ = json.NewEncoder(w).Encode(v) // la respuesta ya está comprometida: sin retorno útil
}

// mapearError: convierte errores del núcleo a la envoltura HTTP canónica.
func mapearError(w http.ResponseWriter, err error) {
	var inv *dominio.ErrorInvariante
	var perm *dominio.ErrorPermiso
	var pet *servicios.ErrorPeticion
	var nf *servicios.ErrorNoEncontrado
	var est *servicios.ErrorEstado
	var pend *servicios.ErrorCierrePendientes
	var sync *servicios.ErrorSync
	switch {
	case errors.As(err, &inv):
		escribirJSON(w, 422, map[string]any{"error": inv.Codigo, "mensaje": inv.Mensaje,
			"detalles": inv.Detalles, "ayuda": ayudaDeInvariante(inv.Codigo)})
	case errors.As(err, &perm):
		escribirJSON(w, 403, map[string]any{"error": "PERMISO", "mensaje": perm.Mensaje})
	case errors.As(err, &pet):
		escribirJSON(w, 400, map[string]any{"error": "PETICION", "mensaje": pet.Mensaje})
	case errors.As(err, &nf):
		escribirJSON(w, 404, map[string]any{"error": "NO_ENCONTRADO", "mensaje": nf.Mensaje})
	case errors.As(err, &est):
		escribirJSON(w, 409, map[string]any{"error": "ESTADO", "mensaje": est.Mensaje})
	case errors.As(err, &pend):
		escribirJSON(w, 409, map[string]any{"error": "CIERRE-PENDIENTES",
			"mensaje": pend.Error(), "pendientes": pend.Pendientes})
	case errors.As(err, &sync):
		escribirJSON(w, 400, map[string]any{"error": strings.SplitN(sync.Mensaje, ":", 2)[0],
			"mensaje": sync.Mensaje})
	default:
		escribirJSON(w, 500, map[string]any{"error": "INTERNO", "mensaje": err.Error()})
	}
}

// ayudaDeInvariante: qué hacer ante cada 422 (Nielsen: ayudar a recuperarse).
func ayudaDeInvariante(codigo string) string {
	switch codigo {
	case "INV-CUADRE":
		return "Ajuste los importes hasta que la suma de débitos iguale la de créditos. El panel de cuadre del editor muestra la diferencia en vivo."
	case "INV-PERIODO":
		return "La fecha cae en un mes cerrado o congelado. Use una fecha de un período abierto, o solicite reapertura autorizada en Cierre."
	case "INV-CUENTA":
		return "Use una cuenta imputable (nivel hoja) vigente. El autocompletado del editor solo ofrece cuentas válidas a la fecha."
	case "INV-TASA":
		return "Publique primero la tasa vigente de esa moneda en Tasas (con fecha de vigencia), y luego registre el comprobante."
	case "INV-CENTRO":
		return "La cuenta exige centro de costo. Seleccione uno en la línea del movimiento."
	case "INV-INMUT":
		return "Un comprobante registrado no se edita ni se borra. Corrija con una contrapartida, que queda enlazada al original."
	case "INV-MINIMO":
		return "Agregue al menos dos movimientos (una partida de débito y una de crédito)."
	case "INV-SERIE":
		return "No hay serie autorizada activa para ese tipo de factura. Registre la serie (p. ej., A01-2026) antes de facturar."
	case "INV-FACTURA":
		return "Revise la factura: tercero del tipo correcto (cliente/proveedor), líneas con cantidad y precio, medio de cobro válido y moneda coincidente."
	case "INV-COBRO":
		return "El importe del cobro no puede exceder el saldo pendiente de la factura. El detalle muestra el saldo actual en vivo."
	case "INV-EXISTENCIA":
		return "La cantidad de salida excede la existencia del artículo. El kardex muestra la existencia viva en cada línea."
	case "INV-STOCK":
		return "La existencia de un artículo jamás puede quedar negativa. Revise el conteo físico o la cantidad registrada."
	case "INV-INVENTARIO":
		return "Revise el código del artículo, las cantidades (enteras positivas) y el costo unitario de la operación."
	case "INV-AJUSTE":
		return "El ajuste por conteo físico requiere doble aprobación: lo solicita un usuario y lo aprueba otro distinto."
	case "INV-NOMINA":
		return "Revise el período y el estado de la nómina: una nómina contabilizada no se recalcula (noviembre intacta)."
	}
	return ""
}

// usuarioDe — identidad de la sesión activa; la cabecera demo X-Usuario
// fue retirada en v0.2.0 (Bloque A.1): sin sesión válida no hay identidad.
func (s *Servidor) usuarioDe(r *http.Request) string {
	if ses := sesionDe(r); ses != nil {
		return ses.Usuario
	}
	return ""
}

func cuerpo(r *http.Request, v any) error {
	defer func() { _ = r.Body.Close() }()
	b, err := io.ReadAll(io.LimitReader(r.Body, 4<<20))
	if err != nil {
		return err
	}
	if len(b) == 0 {
		return errors.New("cuerpo vacío")
	}
	return json.Unmarshal(b, v)
}

// ---------------------------------------------------------------------------
// DTO del comprobante para la API y la UI
// ---------------------------------------------------------------------------

type dtoMovimiento struct {
	Linea      int    `json:"linea"`
	Cuenta     string `json:"cuenta"`
	Nombre     string `json:"nombre_cuenta"`
	Tercero    string `json:"tercero"`
	Centro     string `json:"centro"`
	Moneda     string `json:"moneda"`
	Debito     string `json:"debito"`
	Credito    string `json:"credito"`
	Tasa       string `json:"tasa"`
	DebitoCUP  string `json:"debito_cup"`
	CreditoCUP string `json:"credito_cup"`
}

type dtoComprobante struct {
	ID            string          `json:"id"`
	Etiqueta      string          `json:"etiqueta"`
	Tipo          string          `json:"tipo"`
	Numero        int             `json:"numero_secuencial"`
	Fecha         string          `json:"fecha"`
	Estado        string          `json:"estado"`
	Descripcion   string          `json:"descripcion"`
	Moneda        string          `json:"moneda"`
	Usuario       string          `json:"usuario"`
	ContraparteDe string          `json:"contraparte_de"`
	Sello         string          `json:"sello"`
	CreadoEn      string          `json:"creado_en"`
	Movimientos   []dtoMovimiento `json:"movimientos"`
	TotalDebe     string          `json:"total_debe_cup"`
	TotalHaber    string          `json:"total_haber_cup"`
	EjercicioID   string          `json:"ejercicio_id"`
	PeriodoID     string          `json:"periodo_id"`
}

// mapaCuentas: catálogo cargado UNA vez por petición. Elimina el N+1 de una
// consulta por movimiento al serializar listados de comprobantes (FASE 3).
func (s *Servidor) mapaCuentas(ctx context.Context) map[string]string {
	cuentas, err := s.almacen.Cuentas(ctx)
	if err != nil {
		return map[string]string{}
	}
	m := make(map[string]string, len(cuentas))
	for _, c := range cuentas {
		m[c.Codigo] = c.Nombre
	}
	return m
}

func (s *Servidor) aDTO(ctx context.Context, c dominio.Comprobante) dtoComprobante {
	return s.aDTOCon(c, s.mapaCuentas(ctx))
}

func (s *Servidor) aDTOCon(c dominio.Comprobante, nombres map[string]string) dtoComprobante {
	anio := extraerAnioDeFecha(c.Fecha)
	dto := dtoComprobante{
		ID: c.ID, Etiqueta: c.Etiqueta(anio), Tipo: string(c.Tipo), Numero: c.NumeroSecuencial,
		Fecha: c.Fecha, Estado: string(c.Estado), Descripcion: c.Descripcion, Moneda: string(c.Moneda),
		Usuario: c.UsuarioID, ContraparteDe: c.ContraparteDe, Sello: c.Sello, CreadoEn: c.CreadoEn,
		EjercicioID: c.EjercicioID, PeriodoID: c.PeriodoID,
	}
	var debe, haber int64
	for _, m := range c.Movimientos {
		dto.Movimientos = append(dto.Movimientos, dtoMovimiento{
			Linea: m.Linea, Cuenta: m.Cuenta, Nombre: nombres[m.Cuenta], Tercero: m.Tercero, Centro: m.Centro,
			Moneda:     string(m.Moneda),
			Debito:     dominio.TextoDesdeCentavos(m.Debito),
			Credito:    dominio.TextoDesdeCentavos(m.Credito),
			Tasa:       dominio.TextoDesdeCentavos(m.Tasa),
			DebitoCUP:  dominio.TextoDesdeCentavos(m.DebitoCUP),
			CreditoCUP: dominio.TextoDesdeCentavos(m.CreditoCUP),
		})
		debe += m.DebitoCUP
		haber += m.CreditoCUP
	}
	dto.TotalDebe = dominio.TextoDesdeCentavos(debe)
	dto.TotalHaber = dominio.TextoDesdeCentavos(haber)
	return dto
}

func extraerAnioDeFecha(f string) int {
	var a int
	_, _ = fmt.Sscanf(f, "%d", &a) // fecha ISO: el prefijo numérico es el año; 0 si no parsea
	return a
}

// ---------------------------------------------------------------------------
// Handlers
// ---------------------------------------------------------------------------

func (s *Servidor) salud(w http.ResponseWriter, r *http.Request) {
	escribirJSON(w, 200, map[string]any{
		"estado": "ok", "producto": "Balanza", "version": s.version,
		"modo": "offline-local", // ADR-002: Core sirve la UI en localhost
		"hora": time.Now().Format(time.RFC3339),
	})
}

func (s *Servidor) panel(w http.ResponseWriter, r *http.Request) {
	ejID := r.URL.Query().Get("ejercicio")
	if ejID == "" {
		ejs, err := s.almacen.Ejercicios(r.Context())
		if err != nil || len(ejs) == 0 {
			mapearError(w, &servicios.ErrorNoEncontrado{Mensaje: "no hay ejercicios"})
			return
		}
		ejID = ejs[0].ID
	}
	p, err := s.almacen.Panel(r.Context(), ejID)
	if err != nil {
		mapearError(w, err)
		return
	}
	// Los últimos comprobantes del período, como DTO navegable (etiqueta + totales).
	nombres := s.mapaCuentas(r.Context())
	ultimos := make([]dtoComprobante, 0, len(p.Ultimos))
	for _, c := range p.Ultimos {
		ultimos = append(ultimos, s.aDTOCon(c, nombres))
	}
	p.Ultimos = nil // se serializan como DTO, no como agregados crudos
	// Bitácora íntegra para el indicador del panel.
	integra, _ := s.cadenaIntegra(r.Context())
	escribirJSON(w, 200, map[string]any{
		"panel": p, "ultimos": ultimos, "bitacora_integra": integra,
	})
}

func (s *Servidor) cadenaIntegra(ctx context.Context) (bool, error) {
	bit, err := s.almacen.Bitacora(ctx)
	if err != nil {
		return false, err
	}
	ok, _ := dominio.VerificarCadena(bit)
	return ok, nil
}

// registrarComprobante: POST /v1/comprobantes (D4-20, UC-01).
// 422 con INV-* exactos; 201 con el comprobante registrado.
func (s *Servidor) registrarComprobante(w http.ResponseWriter, r *http.Request) {
	var entrada struct {
		Tipo         string                      `json:"tipo"`
		Fecha        string                      `json:"fecha"`
		Descripcion  string                      `json:"descripcion"`
		Moneda       string                      `json:"moneda"`
		Movimientos  []dominio.MovimientoEntrada `json:"movimientos"`
		ComoBorrador bool                        `json:"como_borrador"`
	}
	if err := cuerpo(r, &entrada); err != nil {
		mapearError(w, &servicios.ErrorPeticion{Mensaje: "cuerpo JSON inválido"})
		return
	}
	e := servicios.ComprobanteEntrada{
		Tipo: entrada.Tipo, Fecha: entrada.Fecha, Descripcion: entrada.Descripcion,
		Moneda: entrada.Moneda, Usuario: s.usuarioDe(r), Movimientos: entrada.Movimientos,
	}
	if entrada.ComoBorrador {
		cb, err := s.registro.GuardarBorrador(r.Context(), e)
		if err != nil {
			mapearError(w, err)
			return
		}
		escribirJSON(w, 201, s.aDTO(r.Context(), *cb))
		return
	}
	cb, err := s.registro.Registrar(r.Context(), e)
	if err != nil {
		mapearError(w, err)
		return
	}
	escribirJSON(w, 201, s.aDTO(r.Context(), *cb))
}

// validarComprobante: análisis sin persistir (cuadre en vivo de la UI).
func (s *Servidor) validarComprobante(w http.ResponseWriter, r *http.Request) {
	var entrada struct {
		Tipo        string                      `json:"tipo"`
		Fecha       string                      `json:"fecha"`
		Descripcion string                      `json:"descripcion"`
		Moneda      string                      `json:"moneda"`
		Movimientos []dominio.MovimientoEntrada `json:"movimientos"`
	}
	if err := cuerpo(r, &entrada); err != nil {
		mapearError(w, &servicios.ErrorPeticion{Mensaje: "cuerpo JSON inválido"})
		return
	}
	a, err := s.registro.Analizar(r.Context(), servicios.ComprobanteEntrada{
		Tipo: entrada.Tipo, Fecha: entrada.Fecha, Descripcion: entrada.Descripcion,
		Moneda: entrada.Moneda, Usuario: s.usuarioDe(r), Movimientos: entrada.Movimientos,
	})
	if a == nil {
		a = &servicios.Analisis{}
	}
	resp := map[string]any{
		"analisis": a,
	}
	if err != nil {
		resp["error"] = err.Error()
		// 200 con el diagnóstico: es validación, no registro.
	}
	escribirJSON(w, 200, resp)
}

func (s *Servidor) listarComprobantes(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	limite, _ := strconv.Atoi(q.Get("limite"))
	cbs, err := s.almacen.Comprobantes(r.Context(), puertos.FiltroComprobantes{
		Desde: q.Get("desde"), Hasta: q.Get("hasta"), Tipo: q.Get("tipo"),
		Estado: q.Get("estado"), Cuenta: q.Get("cuenta"), Limite: limite,
	})
	if err != nil {
		mapearError(w, err)
		return
	}
	out := []dtoComprobante{}
	nombres := s.mapaCuentas(r.Context()) // una sola consulta para toda la lista (sin N+1)
	for _, c := range cbs {
		out = append(out, s.aDTOCon(c, nombres))
	}
	escribirJSON(w, 200, map[string]any{"comprobantes": out, "total": len(out)})
}

func (s *Servidor) detalleComprobante(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	cb, err := s.almacen.ComprobantePorID(r.Context(), id)
	if err != nil {
		// Intenta por etiqueta CB-2026-0451 (navegación humana).
		cb2, err2 := s.almacen.ComprobantePorEtiqueta(r.Context(), id)
		if err2 != nil {
			mapearError(w, &servicios.ErrorNoEncontrado{Mensaje: "comprobante no encontrado"})
			return
		}
		cb = cb2
	}
	dto := s.aDTO(r.Context(), cb)
	extra := map[string]any{}
	if cb.ContraparteDe != "" {
		if orig, err := s.almacen.ComprobantePorID(r.Context(), cb.ContraparteDe); err == nil {
			extra["contrapartida_de_etiqueta"] = orig.Etiqueta(extraerAnioDeFecha(orig.Fecha))
		}
	}
	escribirJSON(w, 200, map[string]any{"comprobante": dto, "extra": extra})
}

func (s *Servidor) registrarBorrador(w http.ResponseWriter, r *http.Request) {
	cb, err := s.registro.RegistrarBorrador(r.Context(), r.PathValue("id"), s.usuarioDe(r))
	if err != nil {
		mapearError(w, err)
		return
	}
	escribirJSON(w, 200, s.aDTO(r.Context(), *cb))
}

func (s *Servidor) contrapartida(w http.ResponseWriter, r *http.Request) {
	var cuerpoReq struct {
		Motivo string `json:"motivo"`
	}
	if err := cuerpo(r, &cuerpoReq); err != nil || strings.TrimSpace(cuerpoReq.Motivo) == "" {
		mapearError(w, &servicios.ErrorPeticion{Mensaje: "indique el motivo de la contrapartida"})
		return
	}
	cb, err := s.registro.EmitirContrapartida(r.Context(), r.PathValue("id"), cuerpoReq.Motivo, s.usuarioDe(r))
	if err != nil {
		mapearError(w, err)
		return
	}
	escribirJSON(w, 201, s.aDTO(r.Context(), *cb))
}

func (s *Servidor) descartarBorrador(w http.ResponseWriter, r *http.Request) {
	if err := s.registro.DescartarBorrador(r.Context(), r.PathValue("id"), s.usuarioDe(r)); err != nil {
		mapearError(w, err)
		return
	}
	escribirJSON(w, 200, map[string]any{"ok": true})
}

// mayor: GET /v1/mayor?cuenta=&desde=&hasta=&tercero= (D4-20, RF-035).
// 400 parámetros; 404 cuenta.
func (s *Servidor) mayor(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	m, err := s.registro.Mayor(r.Context(), q.Get("cuenta"), q.Get("desde"), q.Get("hasta"), q.Get("tercero"))
	if err != nil {
		mapearError(w, err)
		return
	}
	filas := []map[string]any{}
	for _, f := range m.Filas {
		filas = append(filas, map[string]any{
			"fecha": f.Fecha, "etiqueta": f.Etiqueta, "tipo": f.Tipo, "tercero": f.Tercero,
			"concepto": f.Concepto,
			"debe":     dominio.TextoDesdeCentavos(f.Debe), "haber": dominio.TextoDesdeCentavos(f.Haber),
			"saldo": dominio.TextoDesdeCentavos(f.Saldo),
		})
	}
	escribirJSON(w, 200, map[string]any{
		"cuenta": map[string]any{"codigo": m.Cuenta.Codigo, "nombre": m.Cuenta.Nombre,
			"naturaleza": string(m.Cuenta.Naturaleza)},
		"saldo_inicial": dominio.TextoDesdeCentavos(m.SaldoInicial),
		"saldo_final":   dominio.TextoDesdeCentavos(m.SaldoFinal),
		"filas":         filas,
		"tercero":       m.Tercero,
	})
}

// pasoCierre: POST /v1/ejercicios/{id}/cierre (D4-20, UC-11).
// 409 pendientes sin resolver; 403 sin permiso.
func (s *Servidor) pasoCierre(w http.ResponseWriter, r *http.Request) {
	var cuerpoReq struct {
		Paso string `json:"paso"`
		Mes  int    `json:"mes"`
	}
	_ = cuerpo(r, &cuerpoReq)
	ejID := r.PathValue("id")
	usuario := s.usuarioDe(r)
	switch cuerpoReq.Paso {
	case "cerrar_mes":
		if cuerpoReq.Mes < 1 || cuerpoReq.Mes > 12 {
			mapearError(w, &servicios.ErrorPeticion{Mensaje: "indique el mes (1-12)"})
			return
		}
		if err := s.cierre.CerrarMes(r.Context(), ejID, cuerpoReq.Mes, usuario); err != nil {
			mapearError(w, err)
			return
		}
		escribirJSON(w, 200, map[string]any{"ok": true, "paso": "cerrar_mes", "mes": cuerpoReq.Mes})
	case "cancelacion":
		cb, err := s.cierre.CancelacionResultados(r.Context(), ejID, usuario)
		if err != nil {
			mapearError(w, err)
			return
		}
		escribirJSON(w, 201, s.aDTO(r.Context(), *cb))
	case "estados":
		ev, err := s.cierre.EmitirEstados(r.Context(), ejID, usuario)
		if err != nil {
			mapearError(w, err)
			return
		}
		escribirJSON(w, 200, ev)
	case "congelar":
		sello, err := s.cierre.Congelar(r.Context(), ejID, usuario)
		if err != nil {
			mapearError(w, err)
			return
		}
		ej, _ := s.almacen.EjercicioPorID(r.Context(), ejID)
		escribirJSON(w, 200, map[string]any{
			"ok": true, "sello": sello, "anio": ej.Anio,
			"nota": "el arrastre al ejercicio siguiente es implícito en el mayor continuo",
		})
	default:
		mapearError(w, &servicios.ErrorPeticion{Mensaje: "paso desconocido: cerrar_mes | cancelacion | estados | congelar"})
	}
}

func (s *Servidor) estadoCierre(w http.ResponseWriter, r *http.Request) {
	ec, err := s.cierre.Estado(r.Context(), r.PathValue("id"))
	if err != nil {
		mapearError(w, err)
		return
	}
	periodos := []map[string]any{}
	for _, p := range ec.Periodos {
		periodos = append(periodos, map[string]any{"mes": p.Mes, "estado": string(p.Estado), "id": p.ID})
	}
	pasos := []map[string]any{}
	for _, p := range ec.Pasos {
		pasos = append(pasos, map[string]any{"nombre": p.Nombre, "titulo": p.Titulo, "estado": p.Estado})
	}
	escribirJSON(w, 200, map[string]any{
		"ejercicio": map[string]any{"id": ec.Ejercicio.ID, "anio": ec.Ejercicio.Anio,
			"estado": string(ec.Ejercicio.Estado), "sello": ec.Ejercicio.Sello},
		"periodos": periodos, "pendientes": ec.Pendientes, "pasos": pasos,
		"meses_cerrados": ec.TotalMesesCerrados,
	})
}

func (s *Servidor) reabrirPeriodo(w http.ResponseWriter, r *http.Request) {
	var cuerpoReq struct {
		Motivo string `json:"motivo"`
	}
	_ = cuerpo(r, &cuerpoReq)
	if err := s.cierre.ReabrirPeriodo(r.Context(), r.PathValue("id"), cuerpoReq.Motivo, s.usuarioDe(r)); err != nil {
		mapearError(w, err)
		return
	}
	escribirJSON(w, 200, map[string]any{"ok": true})
}

func (s *Servidor) clasificarConciliacion(w http.ResponseWriter, r *http.Request) {
	if err := s.cierre.ClasificarConciliacion(r.Context(), r.PathValue("id"), s.usuarioDe(r)); err != nil {
		mapearError(w, err)
		return
	}
	escribirJSON(w, 200, map[string]any{"ok": true})
}

// informe: GET /v1/informes/{nombre}?formato=csv|json (D4-20, UC-12/13).
// 404 plantilla; 409 datos inconsistentes.
func (s *Servidor) informe(w http.ResponseWriter, r *http.Request) {
	nombre := r.PathValue("nombre")
	q := r.URL.Query()
	ejID := q.Get("ejercicio")
	if ejID == "" {
		ejs, _ := s.almacen.Ejercicios(r.Context())
		if len(ejs) == 0 {
			mapearError(w, &servicios.ErrorNoEncontrado{Mensaje: "no hay ejercicios"})
			return
		}
		ejID = ejs[0].ID
	}
	formato := q.Get("formato")
	if formato == "" {
		formato = "json"
	}
	switch nombre {
	case "sumas_y_saldos":
		inf, err := s.informes.SumasYSaldos(r.Context(), ejID, q.Get("desde"), q.Get("hasta"))
		if err != nil {
			mapearError(w, err)
			return
		}
		if !inf.Cuadra {
			// 409: el reporte no cuadra con el libro (datos inconsistentes).
			mapearError(w, &servicios.ErrorEstado{Mensaje: "el balance de sumas y saldos no cuadra; revise el libro"})
			return
		}
		if formato == "csv" {
			s.csvSumasYSaldos(w, inf)
			return
		}
		escribirJSON(w, 200, inf)
	case "balance_general":
		inf, err := s.informes.BalanceGeneral(r.Context(), ejID, q.Get("hasta"))
		if err != nil {
			mapearError(w, err)
			return
		}
		if !inf.Cuadra {
			mapearError(w, &servicios.ErrorEstado{Mensaje: "activo no iguala pasivo más patrimonio; revise el libro"})
			return
		}
		if formato == "csv" {
			s.csvBalance(w, inf)
			return
		}
		escribirJSON(w, 200, inf)
	case "estado_resultados":
		inf, err := s.informes.EstadoResultados(r.Context(), ejID, q.Get("desde"), q.Get("hasta"))
		if err != nil {
			mapearError(w, err)
			return
		}
		if formato == "csv" {
			s.csvResultados(w, inf)
			return
		}
		escribirJSON(w, 200, inf)
	case "flujo_efectivo":
		flujo, err := s.facturacion.FlujoCaja(r.Context(), ejID)
		if err != nil {
			mapearError(w, err)
			return
		}
		var entradas, salidas, neto int64
		for _, f := range flujo.Filas {
			entradas += f.Entradas
			salidas += f.Salidas
			neto += f.Neto
		}
		if formato == "csv" {
			w.Header().Set("Content-Type", "text/csv; charset=utf-8")
			escribirCSV(w, "mes", "entradas", "salidas", "neto", "acumulado")
			for _, f := range flujo.Filas {
				escribirCSV(w, strconv.Itoa(f.Mes),
					dominio.TextoDesdeCentavos(f.Entradas), dominio.TextoDesdeCentavos(f.Salidas),
					dominio.TextoDesdeCentavos(f.Neto), dominio.TextoDesdeCentavos(f.Acumulado))
			}
			return
		}
		escribirJSON(w, 200, map[string]any{
			"saldo_inicial":  dominio.TextoDesdeCentavos(flujo.SaldoInicial),
			"filas":          flujo.Filas,
			"total_entradas": dominio.TextoDesdeCentavos(entradas),
			"total_salidas":  dominio.TextoDesdeCentavos(salidas),
			"neto":           dominio.TextoDesdeCentavos(neto),
		})
	default:
		mapearError(w, &servicios.ErrorNoEncontrado{Mensaje: "plantilla de informe no encontrada: " + nombre})
	}
}

func encabezadoCSV(w http.ResponseWriter, nombre string) {
	w.Header().Set("Content-Type", "text/csv; charset=utf-8")
	w.Header().Set("Content-Disposition", `attachment; filename="`+nombre+`.csv"`)
}

// csvCampo: entrecomillado RFC 4180 + neutralización de fórmulas de hoja de
// cálculo (= + @ y - no numérico): protección contra CSV injection (OWASP).
// Los importes negativos legítimos ("-120.00") pasan sin tocarse.
func csvCampo(campo string) string {
	if campo != "" {
		primera := campo[:1]
		if strings.ContainsRune("=+@", rune(primera[0])) {
			campo = "'" + campo
		} else if primera == "-" {
			if _, err := strconv.ParseFloat(campo, 64); err != nil {
				campo = "'" + campo
			}
		}
	}
	if strings.ContainsAny(campo, ";\"\n\r") {
		campo = `"` + strings.ReplaceAll(campo, `"`, `""`) + `"`
	}
	return campo
}

// escribirCSV: una fila con separador ';' (práctica regional es-CU) ya escapada.
func escribirCSV(w io.Writer, campos ...string) {
	for i, campo := range campos {
		campos[i] = csvCampo(campo)
	}
	_, _ = io.WriteString(w, strings.Join(campos, ";")+"\n") // escritura de respuesta: sin retorno útil
}

func (s *Servidor) csvSumasYSaldos(w http.ResponseWriter, inf *servicios.InformeSumasYSaldos) {
	encabezadoCSV(w, "sumas_y_saldos_"+strconv.Itoa(inf.Ejercicio))
	escribirCSV(w, "Cuenta", "Nombre", "Debe", "Haber", "Saldo deudor", "Saldo acreedor")
	for _, f := range inf.Filas {
		if f.Debe == 0 && f.Haber == 0 && f.SaldoFinalD == 0 && f.SaldoFinalA == 0 {
			continue
		}
		escribirCSV(w, f.Cuenta, f.Nombre, c(f.Debe), c(f.Haber), c(f.SaldoFinalD), c(f.SaldoFinalA))
	}
	escribirCSV(w, "TOTALES", "", "", "", c(inf.TotalDebe), c(inf.TotalHaber))
}

func (s *Servidor) csvBalance(w http.ResponseWriter, inf *servicios.InformeBalance) {
	encabezadoCSV(w, "balance_general_"+strconv.Itoa(inf.Ejercicio))
	escribirCSV(w, "Sección", "Cuenta", "Nombre", "Importe")
	for _, l := range inf.Activo {
		escribirCSV(w, "Activo", l.Cuenta, l.Nombre, c(l.Importe))
	}
	for _, l := range inf.Pasivo {
		escribirCSV(w, "Pasivo", l.Cuenta, l.Nombre, c(l.Importe))
	}
	for _, l := range inf.Patrimonio {
		escribirCSV(w, "Patrimonio", l.Cuenta, l.Nombre, c(l.Importe))
	}
	escribirCSV(w, "TOTAL ACTIVO", "", "", c(inf.TotalActivo))
	escribirCSV(w, "TOTAL PASIVO", "", "", c(inf.TotalPasivo))
	escribirCSV(w, "TOTAL PATRIMONIO", "", "", c(inf.TotalPatrimonio))
}

func (s *Servidor) csvResultados(w http.ResponseWriter, inf *servicios.InformeResultados) {
	encabezadoCSV(w, "estado_resultados_"+strconv.Itoa(inf.Ejercicio))
	escribirCSV(w, "Partida", "Cuenta", "Nombre", "Importe")
	for _, l := range inf.Ingresos {
		escribirCSV(w, "Ingresos", l.Cuenta, l.Nombre, c(l.Importe))
	}
	for _, l := range inf.Gastos {
		escribirCSV(w, "Gastos", l.Cuenta, l.Nombre, c(l.Importe))
	}
	escribirCSV(w, "TOTAL INGRESOS", "", "", c(inf.TotalIngresos))
	escribirCSV(w, "TOTAL GASTOS", "", "", c(inf.TotalGastos))
	escribirCSV(w, "UTILIDAD", "", "", c(inf.Utilidad))
}

// c: centavos a texto CSV.
func c(cent int64) string { return dominio.TextoDesdeCentavos(cent) }

// importarPaquete: POST /v1/sync/paquetes (D4-20, UC-15).
// 400 firma inválida; 200 idempotente si UUID ya aplicado.
func (s *Servidor) importarPaquete(w http.ResponseWriter, r *http.Request) {
	var p servicios.PaqueteSync
	if err := cuerpo(r, &p); err != nil {
		mapearError(w, &servicios.ErrorSync{Mensaje: "SYNC-FORMATO: paquete ilegible"})
		return
	}
	res, err := s.sync.ImportarPaquete(r.Context(), p, s.usuarioDe(r))
	if err != nil {
		mapearError(w, err)
		return
	}
	escribirJSON(w, 200, res)
}

func (s *Servidor) exportarPaquete(w http.ResponseWriter, r *http.Request) {
	p, err := s.sync.ExportarPaquete(r.Context(), r.URL.Query().Get("desde"), r.URL.Query().Get("emisor"))
	if err != nil {
		mapearError(w, err)
		return
	}
	if r.URL.Query().Get("descargar") == "1" {
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("Content-Disposition", `attachment; filename="paquete-balanza.json"`)
		_ = json.NewEncoder(w).Encode(p) // descarga: la respuesta ya está comprometida
		return
	}
	escribirJSON(w, 200, p)
}

func (s *Servidor) demoPaquete(w http.ResponseWriter, r *http.Request) {
	alterado := r.URL.Query().Get("alterado") == "1"
	p, err := s.sync.DemoPaquete(r.Context())
	if err != nil {
		mapearError(w, err)
		return
	}
	if alterado {
		p = s.sync.AlterarFirma(p)
	}
	escribirJSON(w, 200, p)
}

func (s *Servidor) notasDiferencia(w http.ResponseWriter, r *http.Request) {
	notas, err := s.almacen.NotasDiferencia(r.Context())
	if err != nil {
		mapearError(w, err)
		return
	}
	if notas == nil {
		notas = []puertos.NotaDiferencia{}
	}
	escribirJSON(w, 200, map[string]any{"notas": notas})
}

func (s *Servidor) listarCuentas(w http.ResponseWriter, r *http.Request) {
	cuentas, err := s.almacen.Cuentas(r.Context())
	if err != nil {
		mapearError(w, err)
		return
	}
	out := []map[string]any{}
	for _, c := range cuentas {
		out = append(out, map[string]any{
			"codigo": c.Codigo, "nombre": c.Nombre, "naturaleza": string(c.Naturaleza),
			"clase": c.Clase, "nivel": c.Nivel, "imputable": c.Imputable,
			"exige_tercero": c.ExigeTercero, "exige_centro": c.ExigeCentro,
			"vigente_desde": c.VigenteDesde,
		})
	}
	escribirJSON(w, 200, map[string]any{"cuentas": out})
}

func (s *Servidor) detalleCuenta(w http.ResponseWriter, r *http.Request) {
	c, err := s.almacen.CuentaPorCodigo(r.Context(), r.PathValue("codigo"))
	if err != nil {
		mapearError(w, &servicios.ErrorNoEncontrado{Mensaje: "cuenta no encontrada"})
		return
	}
	escribirJSON(w, 200, c)
}

func (s *Servidor) listarTerceros(w http.ResponseWriter, r *http.Request) {
	ts, err := s.almacen.Terceros(r.Context())
	if err != nil {
		mapearError(w, err)
		return
	}
	escribirJSON(w, 200, map[string]any{"terceros": ts})
}

func (s *Servidor) listarCentros(w http.ResponseWriter, r *http.Request) {
	cs, err := s.almacen.Centros(r.Context())
	if err != nil {
		mapearError(w, err)
		return
	}
	escribirJSON(w, 200, map[string]any{"centros": cs})
}

func (s *Servidor) listarTasas(w http.ResponseWriter, r *http.Request) {
	ts, err := s.almacen.Tasas(r.Context())
	if err != nil {
		mapearError(w, err)
		return
	}
	out := []map[string]any{}
	for _, t := range ts {
		out = append(out, map[string]any{
			"id": t.ID, "moneda": string(t.Moneda), "fecha_desde": t.FechaDesde,
			"tasa": dominio.TextoDesdeCentavos(t.Tasa), "fuente": t.Fuente,
		})
	}
	escribirJSON(w, 200, map[string]any{"tasas": out})
}

func (s *Servidor) publicarTasa(w http.ResponseWriter, r *http.Request) {
	var e servicios.TasaEntrada
	if err := cuerpo(r, &e); err != nil {
		mapearError(w, &servicios.ErrorPeticion{Mensaje: "cuerpo JSON inválido"})
		return
	}
	t, err := s.tasas.Publicar(r.Context(), e, s.usuarioDe(r))
	if err != nil {
		mapearError(w, err)
		return
	}
	escribirJSON(w, 201, map[string]any{
		"id": t.ID, "moneda": string(t.Moneda), "fecha_desde": t.FechaDesde,
		"tasa": dominio.TextoDesdeCentavos(t.Tasa), "fuente": t.Fuente,
	})
}

func (s *Servidor) listarEjercicios(w http.ResponseWriter, r *http.Request) {
	es, err := s.almacen.Ejercicios(r.Context())
	if err != nil {
		mapearError(w, err)
		return
	}
	out := []map[string]any{}
	for _, e := range es {
		out = append(out, map[string]any{"id": e.ID, "anio": e.Anio, "estado": string(e.Estado), "sello": e.Sello})
	}
	escribirJSON(w, 200, map[string]any{"ejercicios": out})
}

func (s *Servidor) listarUsuarios(w http.ResponseWriter, r *http.Request) {
	us, err := s.almacen.Usuarios(r.Context())
	if err != nil {
		mapearError(w, err)
		return
	}
	out := []map[string]any{}
	for _, u := range us {
		out = append(out, map[string]any{"id": u.ID, "nombre": u.Nombre, "rol": u.Rol})
	}
	escribirJSON(w, 200, map[string]any{"usuarios": out})
}

func (s *Servidor) bitacora(w http.ResponseWriter, r *http.Request) {
	entradas, err := s.almacen.Bitacora(r.Context())
	if err != nil {
		mapearError(w, err)
		return
	}
	if entradas == nil {
		entradas = []dominio.EntradaBitacora{}
	}
	// Las más recientes primero para la UI.
	inv := make([]dominio.EntradaBitacora, 0, len(entradas))
	for _, e := range slices.Backward(entradas) {
		inv = append(inv, e)
	}
	escribirJSON(w, 200, map[string]any{"entradas": inv, "total": len(entradas)})
}

func (s *Servidor) verificarBitacora(w http.ResponseWriter, r *http.Request) {
	entradas, err := s.almacen.Bitacora(r.Context())
	if err != nil {
		mapearError(w, err)
		return
	}
	integra, primera := dominio.VerificarCadena(entradas)
	escribirJSON(w, 200, map[string]any{
		"integra": integra, "entradas": len(entradas),
		"primera_rotura": primera,
		"mensaje":        map[bool]string{true: "La cadena es íntegra de punta a punta", false: "Alteración detectada"}[integra],
	})
}

func (s *Servidor) crearRespaldo(w http.ResponseWriter, r *http.Request) {
	var cuerpoReq struct {
		Frase string `json:"frase"`
	}
	if err := cuerpo(r, &cuerpoReq); err != nil {
		mapearError(w, &servicios.ErrorPeticion{Mensaje: "cuerpo JSON inválido"})
		return
	}
	volcado, err := s.volcar()
	if err != nil {
		mapearError(w, err)
		return
	}
	res, err := s.respaldos.CrearRespaldo(volcado, cuerpoReq.Frase)
	if err != nil {
		mapearError(w, err)
		return
	}
	// El respaldo no toca la base vigente: se audita en bitácora.
	escribirJSON(w, 201, res)
}

func (s *Servidor) restaurarRespaldo(w http.ResponseWriter, r *http.Request) {
	var cuerpoReq struct {
		Datos string `json:"datos"`
		Frase string `json:"frase"`
	}
	if err := cuerpo(r, &cuerpoReq); err != nil {
		mapearError(w, &servicios.ErrorPeticion{Mensaje: "cuerpo JSON inválido"})
		return
	}
	res, err := s.respaldos.RestaurarRespaldo(cuerpoReq.Datos, cuerpoReq.Frase)
	if err != nil {
		mapearError(w, err)
		return
	}
	escribirJSON(w, 200, res)
}

// resembrar: restablece el escenario de demostración (con confirmación en UI).
func (s *Servidor) resembrar(w http.ResponseWriter, r *http.Request) {
	if s.resembrarF == nil {
		mapearError(w, &servicios.ErrorEstado{Mensaje: "re-siembra no disponible"})
		return
	}
	if err := s.resembrarF(); err != nil {
		mapearError(w, err)
		return
	}
	escribirJSON(w, 200, map[string]any{"ok": true,
		"mensaje": "escenario de demostración restablecido; recargue la página"})
}

// ---------------------------------------------------------------------------
// Facturación y tesorería (facturacion.feature · RF-010, RF-012)
// ---------------------------------------------------------------------------

// maestrosFacturacion: series autorizadas y catálogo de productos (editor).
func (s *Servidor) maestrosFacturacion(w http.ResponseWriter, r *http.Request) {
	series, err := s.almacen.Series(r.Context())
	if err != nil {
		mapearError(w, err)
		return
	}
	productos, err := s.almacen.Productos(r.Context())
	if err != nil {
		mapearError(w, err)
		return
	}
	escribirJSON(w, 200, map[string]any{"series": series, "productos": productos})
}

func (s *Servidor) listarFacturas(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	f := puertos.FiltroFacturas{
		Tipo: q.Get("tipo"), Estado: q.Get("estado"), Tercero: q.Get("tercero"),
		Desde: q.Get("desde"), Hasta: q.Get("hasta"),
	}
	facturas, err := s.almacen.Facturas(r.Context(), f)
	if err != nil {
		mapearError(w, err)
		return
	}
	if facturas == nil {
		facturas = []puertos.FilaFactura{}
	}
	escribirJSON(w, 200, map[string]any{"facturas": facturas})
}

// emitirFactura: POST /v1/facturas — 422 con INV-* exactos.
func (s *Servidor) emitirFactura(w http.ResponseWriter, r *http.Request) {
	var e servicios.FacturaEntrada
	if err := cuerpo(r, &e); err != nil {
		mapearError(w, &servicios.ErrorPeticion{Mensaje: "cuerpo JSON inválido"})
		return
	}
	e.Usuario = s.usuarioDe(r)
	f, ana, err := s.facturacion.Emitir(r.Context(), e)
	if err != nil {
		if ana != nil && ana.Error != "" {
			mapearError(w, err)
			return
		}
		mapearError(w, err)
		return
	}
	escribirJSON(w, 201, map[string]any{
		"id": f.ID, "etiqueta": f.Etiqueta(), "estado": string(f.Estado),
		"total": dominio.TextoDesdeCentavos(f.Total), "total_cup": dominio.TextoDesdeCentavos(f.TotalCUP),
		"comprobante_id": f.ComprobanteID,
		"mensaje":        "factura emitida con asiento automático, sello y bitácora",
	})
}

// validarFactura: vista previa del asiento sin persistir (Nielsen 5).
func (s *Servidor) validarFactura(w http.ResponseWriter, r *http.Request) {
	var e servicios.FacturaEntrada
	if err := cuerpo(r, &e); err != nil {
		mapearError(w, &servicios.ErrorPeticion{Mensaje: "cuerpo JSON inválido"})
		return
	}
	e.Usuario = s.usuarioDe(r)
	ana, err := s.facturacion.Validar(r.Context(), e)
	codigo := ""
	if err != nil {
		var inv *dominio.ErrorInvariante
		var pet *servicios.ErrorPeticion
		switch {
		case errors.As(err, &inv):
			codigo = inv.Codigo
		case errors.As(err, &pet):
			codigo = "PETICION"
		default:
			codigo = "ERROR"
		}
	}
	escribirJSON(w, 200, map[string]any{"analisis": ana, "error": codigo,
		"ayuda": ayudaDeInvariante(codigo)})
}

func (s *Servidor) detalleFactura(w http.ResponseWriter, r *http.Request) {
	f, lineas, cobros, err := s.almacen.FacturaPorID(r.Context(), r.PathValue("id"))
	if err != nil {
		mapearError(w, &servicios.ErrorNoEncontrado{Mensaje: "factura no encontrada"})
		return
	}
	// Slices no nulos: el contrato JSON de la UI espera [] y no null.
	if lineas == nil {
		lineas = []dominio.FacturaLinea{}
	}
	if cobros == nil {
		cobros = []puertos.FilaCobro{}
	}
	// Etiqueta del asiento vinculado (traza hasta el libro).
	var etiquetaCb string
	if cb, err := s.almacen.ComprobantePorID(r.Context(), f.ComprobanteID); err == nil {
		etiquetaCb = cb.Etiqueta(extraerAnioDeFecha(cb.Fecha))
	}
	escribirJSON(w, 200, map[string]any{"factura": f, "lineas": lineas, "cobros": cobros,
		"comprobante_etiqueta": etiquetaCb})
}

func (s *Servidor) anularFactura(w http.ResponseWriter, r *http.Request) {
	var cuerpoReq struct {
		Motivo string `json:"motivo"`
	}
	_ = cuerpo(r, &cuerpoReq)
	cb, err := s.facturacion.Anular(r.Context(), r.PathValue("id"), cuerpoReq.Motivo, s.usuarioDe(r))
	if err != nil {
		mapearError(w, err)
		return
	}
	escribirJSON(w, 200, map[string]any{"ok": true,
		"contrapartida": cb.Etiqueta(extraerAnioDeFecha(cb.Fecha)), "contrapartida_id": cb.ID,
		"mensaje": "factura anulada con contrapartida; el número no se reutiliza"})
}

func (s *Servidor) registrarCobro(w http.ResponseWriter, r *http.Request) {
	var e servicios.CobroEntrada
	if err := cuerpo(r, &e); err != nil {
		mapearError(w, &servicios.ErrorPeticion{Mensaje: "cuerpo JSON inválido"})
		return
	}
	e.Usuario = s.usuarioDe(r)
	cobro, err := s.facturacion.Cobrar(r.Context(), r.PathValue("id"), e)
	if err != nil {
		mapearError(w, err)
		return
	}
	escribirJSON(w, 201, map[string]any{"id": cobro.ID,
		"importe":        dominio.TextoDesdeCentavos(cobro.Importe),
		"importe_cup":    dominio.TextoDesdeCentavos(cobro.ImporteCUP),
		"comprobante_id": cobro.ComprobanteID,
		"mensaje":        "cobro registrado con asiento automático de tesorería"})
}

func (s *Servidor) listarCobros(w http.ResponseWriter, r *http.Request) {
	cobros, err := s.almacen.TodosCobros(r.Context())
	if err != nil {
		mapearError(w, err)
		return
	}
	if cobros == nil {
		cobros = []puertos.FilaCobro{}
	}
	escribirJSON(w, 200, map[string]any{"cobros": cobros})
}

func (s *Servidor) antiguedad(w http.ResponseWriter, r *http.Request) {
	res, err := s.facturacion.Antiguedad(r.Context(), r.URL.Query().Get("hasta"))
	if err != nil {
		mapearError(w, err)
		return
	}
	escribirJSON(w, 200, res)
}

func (s *Servidor) tesoreria(w http.ResponseWriter, r *http.Request) {
	pos, err := s.facturacion.Tesoreria(r.Context())
	if err != nil {
		mapearError(w, err)
		return
	}
	escribirJSON(w, 200, map[string]any{"posiciones": pos})
}

// ---------------------------------------------------------------------------
// Autenticación: login / logout / sesión / cambio de clave (Bloque A.1)
// ---------------------------------------------------------------------------

// login — POST /v1/auth/login {usuario, clave}. Responde con la sesión y
// fija la cookie HttpOnly SameSite=Strict firmada con HMAC-SHA256.
func (s *Servidor) login(w http.ResponseWriter, r *http.Request) {
	var entrada struct {
		Usuario string `json:"usuario"`
		Clave   string `json:"clave"`
	}
	if err := cuerpo(r, &entrada); err != nil {
		mapearError(w, &servicios.ErrorPeticion{Mensaje: "cuerpo JSON inválido"})
		return
	}
	if entrada.Usuario == "" || entrada.Clave == "" {
		mapearError(w, &servicios.ErrorPeticion{Mensaje: "indique usuario y clave"})
		return
	}
	token, sesion, err := s.sesiones.Login(r.Context(), entrada.Usuario, entrada.Clave)
	if err != nil {
		// Bitácora de auditoría del intento (sin la clave, nunca).
		ctxBitacora := r.Context()
		_ = s.almacen.Tx(ctxBitacora, func(tx puertos.AlmacenTx) error {
			ult, errB := tx.BitacoraUltima(ctxBitacora)
			if errB != nil {
				return errB
			}
			ent := dominio.SellarEntrada(ult, time.Now().Format(time.RFC3339), entrada.Usuario,
				"LoginFallido", "sesion", "", `{"origen":"login"}`)
			return tx.InsertarBitacora(ctxBitacora, &ent)
		})
		escribirJSON(w, http.StatusUnauthorized, map[string]any{"error": "LOGIN",
			"mensaje": err.Error()})
		return
	}
	http.SetCookie(w, &http.Cookie{
		Name:     seg.CookieSesion,
		Value:    token,
		Path:     "/",
		MaxAge:   int(seg.DuracionSesionPorDefecto.Seconds()),
		HttpOnly: true,
		SameSite: http.SameSiteStrictMode,
		Secure:   s.segura,
	})
	escribirJSON(w, 200, map[string]any{
		"usuario": sesion.Usuario, "rol": sesion.Rol, "csrf": sesion.CSRF,
		"expira": sesion.ExpiraEn, "debe_cambiar_clave": sesion.DebeCambiarClave,
	})
}

// logout — POST /v1/auth/logout: revoca la sesión y limpia la cookie.
func (s *Servidor) logout(w http.ResponseWriter, r *http.Request) {
	if c, err := r.Cookie(seg.CookieSesion); err == nil {
		if err := s.sesiones.Logout(r.Context(), c.Value); err != nil {
			mapearError(w, err)
			return
		}
	}
	http.SetCookie(w, &http.Cookie{
		Name: seg.CookieSesion, Value: "", Path: "/", MaxAge: -1,
		HttpOnly: true, SameSite: http.SameSiteStrictMode, Secure: s.segura,
	})
	escribirJSON(w, 200, map[string]any{"ok": true})
}

// sesionActual — GET /v1/auth/sesion: identidad, rol, CSRF y expiración.
func (s *Servidor) sesionActual(w http.ResponseWriter, r *http.Request) {
	sesion := sesionDe(r)
	if sesion == nil {
		escribirJSON(w, http.StatusUnauthorized, map[string]any{"error": "SESION",
			"mensaje": "sin sesión activa"})
		return
	}
	escribirJSON(w, 200, map[string]any{
		"usuario": sesion.Usuario, "rol": sesion.Rol, "csrf": sesion.CSRF,
		"expira": sesion.ExpiraEn, "debe_cambiar_clave": sesion.DebeCambiarClave,
	})
}

// cambiarClave — POST /v1/auth/cambiar-clave {actual, nueva}.
func (s *Servidor) cambiarClave(w http.ResponseWriter, r *http.Request) {
	sesion := sesionDe(r)
	if sesion == nil {
		escribirJSON(w, http.StatusUnauthorized, map[string]any{"error": "SESION",
			"mensaje": "sin sesión activa"})
		return
	}
	var entrada struct {
		Actual string `json:"actual"`
		Nueva  string `json:"nueva"`
	}
	if err := cuerpo(r, &entrada); err != nil {
		mapearError(w, &servicios.ErrorPeticion{Mensaje: "cuerpo JSON inválido"})
		return
	}
	if err := s.sesiones.CambiarClave(r.Context(), sesion, entrada.Actual, entrada.Nueva); err != nil {
		escribirJSON(w, http.StatusUnprocessableEntity, map[string]any{"error": "CLAVE",
			"mensaje": err.Error()})
		return
	}
	escribirJSON(w, 200, map[string]any{"ok": true,
		"mensaje": "clave actualizada con argon2id; la sesión sigue activa"})
}

// ---------------------------------------------------------------------------
// Activos fijos (Bloque B.6 · activos_fijos.feature)
// ---------------------------------------------------------------------------

// dtoActivo — vista del submayor para listados y detalle.
type dtoActivo struct {
	ID                  string `json:"id"`
	Codigo              string `json:"codigo"`
	Nombre              string `json:"nombre"`
	Tipo                string `json:"tipo"`
	CuentaActivo        string `json:"cuenta_activo"`
	CuentaDepAcumulada  string `json:"cuenta_dep_acumulada"`
	CuentaGasto         string `json:"cuenta_gasto"`
	Centro              string `json:"centro"`
	ValorInicial        string `json:"valor_inicial"`
	DepreciacionMensual string `json:"depreciacion_mensual"`
	DepAcumulada        string `json:"dep_acumulada"`
	ValorEnLibros       string `json:"valor_en_libros"`
	VidaUtilMeses       int    `json:"vida_util_meses"`
	AltaFecha           string `json:"alta_fecha"`
	Estado              string `json:"estado"`
	FechaBaja           string `json:"fecha_baja"`
}

func aDTOActivo(a puertos.ActivoFijo) dtoActivo {
	return dtoActivo{
		ID: a.ID, Codigo: a.Codigo, Nombre: a.Nombre, Tipo: a.Tipo,
		CuentaActivo: a.CuentaActivo, CuentaDepAcumulada: a.CuentaDepAcumulada,
		CuentaGasto: a.CuentaGasto, Centro: a.Centro,
		ValorInicial:        dominio.TextoDesdeCentavos(a.ValorInicial),
		DepreciacionMensual: dominio.TextoDesdeCentavos(a.DepreciacionMensual),
		DepAcumulada:        dominio.TextoDesdeCentavos(a.DepAcumulada),
		ValorEnLibros:       dominio.TextoDesdeCentavos(a.ValorEnLibros()),
		VidaUtilMeses:       a.VidaUtilMeses, AltaFecha: a.AltaFecha,
		Estado: a.Estado, FechaBaja: a.FechaBaja,
	}
}

// listarActivos — GET /v1/activos?estado=vigente|baja.
func (s *Servidor) listarActivos(w http.ResponseWriter, r *http.Request) {
	activos, err := s.aft.Listar(r.Context())
	if err != nil {
		mapearError(w, err)
		return
	}
	estado := r.URL.Query().Get("estado")
	out := []dtoActivo{}
	for _, a := range activos {
		if estado == "" || a.Estado == estado {
			out = append(out, aDTOActivo(a))
		}
	}
	var valorLibros, depAcum int64
	for _, a := range activos {
		depAcum += a.DepAcumulada
		if a.Vigente() {
			valorLibros += a.ValorEnLibros()
		}
	}
	escribirJSON(w, 200, map[string]any{"activos": out, "total": len(out),
		"valor_en_libros": dominio.TextoDesdeCentavos(valorLibros),
		"dep_acumulada":   dominio.TextoDesdeCentavos(depAcum)})
}

// altaActivo — POST /v1/activos: alta con comprobante automático.
func (s *Servidor) altaActivo(w http.ResponseWriter, r *http.Request) {
	var e servicios.AltaEntrada
	if err := cuerpo(r, &e); err != nil {
		mapearError(w, &servicios.ErrorPeticion{Mensaje: "cuerpo JSON inválido"})
		return
	}
	e.Usuario = s.usuarioDe(r)
	af, cb, err := s.aft.DarAlta(r.Context(), e)
	if err != nil {
		mapearError(w, err)
		return
	}
	escribirJSON(w, 201, map[string]any{
		"activo": aDTOActivo(*af), "comprobante_id": cb.ID,
		"comprobante_etiqueta": cb.Etiqueta(extraerAnioDeFecha(cb.Fecha)),
		"mensaje":              "alta registrada: libro + submayor AFT en una transacción",
	})
}

// detalleActivo — GET /v1/activos/{id}: activo + movimientos del submayor.
func (s *Servidor) detalleActivo(w http.ResponseWriter, r *http.Request) {
	a, movs, err := s.aft.Detalle(r.Context(), r.PathValue("id"))
	if err != nil {
		mapearError(w, err)
		return
	}
	tipos := map[string]string{"alta": "Alta", "traslado": "Traslado",
		"depreciacion": "Depreciación", "baja": "Baja"}
	filas := []map[string]any{}
	for _, m := range movs {
		etiqueta := ""
		if m.ComprobanteID != "" {
			if cb, err := s.almacen.ComprobantePorID(r.Context(), m.ComprobanteID); err == nil {
				etiqueta = cb.Etiqueta(extraerAnioDeFecha(cb.Fecha))
			}
		}
		filas = append(filas, map[string]any{
			"tipo": tipos[m.Tipo], "fecha": m.Fecha,
			"centro_origen": m.CentroOrigen, "centro_destino": m.CentroDestino,
			"importe":       dominio.TextoDesdeCentavos(m.Importe),
			"dep_acumulada": dominio.TextoDesdeCentavos(m.DepAcumulada),
			"detalle":       m.Detalle, "comprobante": etiqueta, "comprobante_id": m.ComprobanteID,
		})
	}
	escribirJSON(w, 200, map[string]any{"activo": aDTOActivo(a), "movimientos": filas})
}

// trasladarActivo — POST /v1/activos/{id}/traslado {centro_destino, fecha, motivo}.
func (s *Servidor) trasladarActivo(w http.ResponseWriter, r *http.Request) {
	var e servicios.TrasladoEntrada
	if err := cuerpo(r, &e); err != nil {
		mapearError(w, &servicios.ErrorPeticion{Mensaje: "cuerpo JSON inválido"})
		return
	}
	e.Usuario = s.usuarioDe(r)
	if err := s.aft.Trasladar(r.Context(), r.PathValue("id"), e); err != nil {
		mapearError(w, err)
		return
	}
	escribirJSON(w, 200, map[string]any{"ok": true,
		"mensaje": "traslado registrado en el submayor y la bitácora"})
}

// bajaActivo — POST /v1/activos/{id}/baja {fecha, valor_rescate, acta, motivo}.
func (s *Servidor) bajaActivo(w http.ResponseWriter, r *http.Request) {
	var e servicios.BajaEntrada
	if err := cuerpo(r, &e); err != nil {
		mapearError(w, &servicios.ErrorPeticion{Mensaje: "cuerpo JSON inválido"})
		return
	}
	e.Usuario = s.usuarioDe(r)
	cb, res, err := s.aft.DarBaja(r.Context(), r.PathValue("id"), e)
	if err != nil {
		mapearError(w, err)
		return
	}
	escribirJSON(w, 201, map[string]any{
		"comprobante": cb.Etiqueta(extraerAnioDeFecha(cb.Fecha)), "comprobante_id": cb.ID,
		"dep_acumulada":   dominio.TextoDesdeCentavos(res.DepAcumulada),
		"valor_en_libros": dominio.TextoDesdeCentavos(res.ValorEnLibros),
		"perdida":         dominio.TextoDesdeCentavos(res.Perdida),
		"ganancia":        dominio.TextoDesdeCentavos(res.Ganancia),
		"mensaje":         "baja registrada con comprobante; el activo deja de depreciarse",
	})
}

// ---------------------------------------------------------------------------
// Catálogo MINFP (Bloque B.5)
// ---------------------------------------------------------------------------

// catalogoMINFP — GET /v1/minfp: versión firmada con vigencia y grupos.
func (s *Servidor) catalogoMINFP(w http.ResponseWriter, r *http.Request) {
	v, err := s.almacen.CatalogoMINFP(r.Context())
	if err != nil {
		mapearError(w, &servicios.ErrorNoEncontrado{Mensaje: "catálogo MINFP no cargado"})
		return
	}
	if v.Grupos == nil {
		v.Grupos = []puertos.GrupoMINFP{}
	}
	escribirJSON(w, 200, map[string]any{
		"id": v.ID, "version": v.Version, "firma": v.Firma,
		"vigente_desde": v.VigenteDesde, "vigente_hasta": v.VigenteHasta,
		"grupos": v.Grupos,
		"nota": "Clasificador de Cuentas del MINFP (RES-494/16, NCIF Sección IV); " +
			"los grupos marcados verificado=false penden de la publicación oficial completa del Anexo 1",
	})
}

// verificarMINFP — GET /v1/minfp/verificar: recalcula la firma canónica.
func (s *Servidor) verificarMINFP(w http.ResponseWriter, r *http.Request) {
	v, err := s.almacen.CatalogoMINFP(r.Context())
	if err != nil {
		mapearError(w, &servicios.ErrorNoEncontrado{Mensaje: "catálogo MINFP no cargado"})
		return
	}
	var sb strings.Builder
	fmt.Fprintf(&sb, "%s|%s|%s|", v.ID, v.Version, v.VigenteDesde)
	for _, g := range v.Grupos {
		fmt.Fprintf(&sb, "%s:%s;", g.Codigo, g.Nombre)
	}
	recalculada := dominio.HashSHA256("minfp|" + sb.String())
	escribirJSON(w, 200, map[string]any{
		"version": v.Version, "firma_almacenada": v.Firma, "firma_recalculada": recalculada,
		"integra": v.Firma == recalculada,
	})
}
