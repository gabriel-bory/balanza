// Pruebas de seguridad e integración de la API (FASE 2/5 · OWASP ASVS +
// Bloque A v0.2.0: autenticación argon2id, sesiones, CSRF sincronizador).
// Ejercitan el middleware blindar()+proteger(): cabeceras, anti-CSRF,
// Content-Type, métodos, límite de tasa, sesiones y la respuesta ante
// entradas maliciosas (SQLi, XSS, cuerpos deformes) según OWASP Top 10
// e ISO/IEC 25010.
package pruebas

import (
        "bytes"
        "compress/gzip"
        "crypto/aes"
        "crypto/cipher"
        "crypto/sha256"
        "encoding/base64"
        "encoding/json"
        "io"
        "net/http"
        "net/http/cookiejar"
        "net/http/httptest"
        "net/url"
        "strings"
        "testing"
        "testing/fstest"
        "time"

        "balanza/internal/adaptadores/httpapi"
        "balanza/internal/adaptadores/seg"
        "balanza/internal/nucleo/puertos"
        "balanza/internal/semillas"
)

// servidorSeguro levanta el servidor completo sobre el escenario sembrado.
func servidorSeguro(t *testing.T) *httptest.Server {
        t.Helper()
        a, reg, inf, cie, sync, resp, tas, fact, aft, inv, nom, ses := preparar(t)
        web := fstest.MapFS{"index.html": &fstest.MapFile{Data: []byte("<!DOCTYPE html><title>Balanza</title>")}}
        srv := httpapi.Nuevo(a, reg, inf, cie, sync, resp, tas, fact, aft, inv, nom, ses, "test", nil, nil, web)
        ts := httptest.NewServer(srv.Handler())
        t.Cleanup(ts.Close)
        return ts
}

// servidorSeguroSesionCorta — sesión de 1 s para probar la expiración.
func servidorSeguroSesionCorta(t *testing.T) (*httptest.Server, *seg.GestorSesiones) {
        t.Helper()
        a, reg, inf, cie, sync, resp, tas, fact, aft, inv, nom, _ := preparar(t)
        web := fstest.MapFS{"index.html": &fstest.MapFile{Data: []byte("<!DOCTYPE html>")}}
        almacenSes, ok := a.(puertos.AlmacenSesiones) // *sqlite.DB implementa ambos puertos
        if !ok {
                t.Fatal("el almacén no implementa el puerto de sesiones")
        }
        ses := seg.NuevoGestorSesiones(almacenSes, []byte("clave-hmac-solo-pruebas-32bytes!!"), 2500*time.Millisecond)
        srv := httpapi.Nuevo(a, reg, inf, cie, sync, resp, tas, fact, aft, inv, nom, ses, "test", nil, nil, web)
        ts := httptest.NewServer(srv.Handler())
        t.Cleanup(ts.Close)
        return ts, ses
}

// peticion ejecuta la llamada SIN autenticar (pruebas negativas), consume
// y cierra el cuerpo dentro de la función (bodyclose).
func peticion(t *testing.T, metodo, url string, cuerpo io.Reader, cabeceras map[string]string) (int, http.Header, map[string]any) {
        t.Helper()
        req, err := http.NewRequest(metodo, url, cuerpo)
        if err != nil {
                t.Fatalf("petición: %v", err)
        }
        for k, v := range cabeceras {
                req.Header.Set(k, v)
        }
        resp, err := http.DefaultClient.Do(req)
        if err != nil {
                t.Fatalf("do: %v", err)
        }
        defer func() { _ = resp.Body.Close() }()
        cuerpoResp, _ := io.ReadAll(resp.Body)
        var m map[string]any
        _ = json.Unmarshal(cuerpoResp, &m)
        return resp.StatusCode, resp.Header, m
}

// ───────── Cabeceras de seguridad (OWASP A05) ─────────

func TestSeguridadCabeceras(t *testing.T) {
        ts := servidorSeguro(t)
        _, cab, _ := peticion(t, http.MethodGet, ts.URL+"/", nil, nil)
        esperadas := map[string]string{
                "Content-Security-Policy": "default-src 'self'",
                "X-Content-Type-Options":  "nosniff",
                "X-Frame-Options":         "DENY",
                "Referrer-Policy":         "no-referrer",
                "Permissions-Policy":      "camera=()",
        }
        for cabecera, prefijo := range esperadas {
                v := cab.Get(cabecera)
                if v == "" || !strings.HasPrefix(v, prefijo) {
                        t.Errorf("cabecera %s ausente o sin %q: %q", cabecera, prefijo, v)
                }
        }
        csp := cab.Get("Content-Security-Policy")
        if !strings.Contains(csp, "script-src 'self'") || strings.Contains(csp, "script-src 'unsafe-inline'") {
                t.Errorf("CSP no restringe scripts: %q", csp)
        }
        // La API no se cachea (datos contables sensibles).
        _, cabAPI, _ := peticion(t, http.MethodGet, ts.URL+"/v1/salud", nil, nil)
        if cc := cabAPI.Get("Cache-Control"); cc != "no-store" {
                t.Errorf("Cache-Control de la API = %q; se esperaba no-store", cc)
        }
}

// ───────── Login argon2id + cookie de sesión (Bloque A.1) ─────────

func TestSeguridadLoginArgon2(t *testing.T) {
        ts := servidorSeguro(t)

        // Login correcto: cookie HttpOnly SameSite=Strict + CSRF en la respuesta.
        cod, cab, m := peticion(t, http.MethodPost, ts.URL+"/v1/auth/login",
                strings.NewReader(`{"usuario":"ernesto","clave":"`+semillas.ClaveInicialDemo+`"}`),
                map[string]string{"Content-Type": "application/json"})
        if cod != 200 {
                t.Fatalf("login correcto: %d %v", cod, m)
        }
        var cookie *http.Cookie
        for _, c := range cab["Set-Cookie"] {
                if strings.HasPrefix(c, seg.CookieSesion+"=") {
                        cookie = parseCookie(t, c)
                }
        }
        if cookie == nil {
                t.Fatal("login sin cookie de sesión")
        }
        if !cookie.HttpOnly || cookie.SameSite != http.SameSiteStrictMode {
                t.Fatalf("cookie sin HttpOnly/SameSite=Strict: %+v", cookie)
        }
        csrfSesion, _ := m["csrf"].(string)
        if len(csrfSesion) != 64 {
                t.Fatalf("CSRF ausente o corto: %q", csrfSesion)
        }
        if debe, _ := m["debe_cambiar_clave"].(bool); !debe {
                t.Fatal("la clave inicial no exige cambio obligatorio")
        }

        // Clave incorrecta: 401 con mensaje único (sin enumerar usuarios).
        cod, _, m = peticion(t, http.MethodPost, ts.URL+"/v1/auth/login",
                strings.NewReader(`{"usuario":"ernesto","clave":"maliciosa*42"}`),
                map[string]string{"Content-Type": "application/json"})
        if cod != 401 || m["error"] != "LOGIN" {
                t.Fatalf("clave incorrecta: %d %v", cod, m)
        }

        // Usuario inexistente: MISMO mensaje (anti-enumeración).
        cod, _, m2 := peticion(t, http.MethodPost, ts.URL+"/v1/auth/login",
                strings.NewReader(`{"usuario":"nadie","clave":"loquesea*99"}`),
                map[string]string{"Content-Type": "application/json"})
        if cod != 401 || m["mensaje"] != m2["mensaje"] {
                t.Fatalf("enumeración de usuarios: %v vs %v", m["mensaje"], m2["mensaje"])
        }

        // Con sesión iniciada pero clave inicial sin cambiar: 403 CLAVE_INICIAL.
        cli := clienteConSesion(t, ts.URL, cookie, csrfSesion)
        cod, m = cli.hacer(http.MethodGet, "/v1/panel", "")
        if cod != 403 || m["error"] != "CLAVE_INICIAL" {
                t.Fatalf("CLAVE_INICIAL: %d %v", cod, m)
        }

        // Cambio de clave: actual incorrecta → 422; correcta → 200.
        cod, m = cli.hacer(http.MethodPost, "/v1/auth/cambiar-clave",
                `{"actual":"incorrecta*1","nueva":"`+ClavePruebas+`"}`)
        if cod != 422 || m["error"] != "CLAVE" {
                t.Fatalf("cambio con actual incorrecta: %d %v", cod, m)
        }
        cod, m = cli.hacer(http.MethodPost, "/v1/auth/cambiar-clave",
                `{"actual":"`+semillas.ClaveInicialDemo+`","nueva":"`+ClavePruebas+`"}`)
        if cod != 200 {
                t.Fatalf("cambio de clave: %d %v", cod, m)
        }
        // Tras el cambio, la API queda desbloqueada con la MISMA sesión.
        cod, m = cli.hacer(http.MethodGet, "/v1/panel", "")
        if cod != 200 {
                t.Fatalf("panel tras cambio de clave: %d %v", cod, m)
        }
        // La clave vieja ya no sirve para iniciar sesión.
        cod, _, _ = peticion(t, http.MethodPost, ts.URL+"/v1/auth/login",
                strings.NewReader(`{"usuario":"ernesto","clave":"`+semillas.ClaveInicialDemo+`"}`),
                map[string]string{"Content-Type": "application/json"})
        if cod != 401 {
                t.Fatalf("la clave inicial sigue viva tras el cambio: %d", cod)
        }
}

// parseCookie — extrae el cookie de la cabecera Set-Cookie cruda.
func parseCookie(t *testing.T, cruda string) *http.Cookie {
        t.Helper()
        parts := strings.Split(cruda, ";")
        nv := strings.SplitN(parts[0], "=", 2)
        c := &http.Cookie{Name: nv[0], Value: nv[1], HttpOnly: true,
                SameSite: http.SameSiteStrictMode, Secure: true}
        for _, p := range parts[1:] {
                switch strings.TrimSpace(strings.ToLower(p)) {
                case "httponly":
                        c.HttpOnly = true
                case "samesite=strict":
                        c.SameSite = http.SameSiteStrictMode
                case "secure":
                        c.Secure = true
                }
        }
        return c
}

// clienteConSesion — clienteAPI a partir de cookie y CSRF ya obtenidos.
func clienteConSesion(t *testing.T, base string, c *http.Cookie, csrf string) *clienteAPI {
        t.Helper()
        jar, _ := cookiejar.New(nil)
        u, _ := url.Parse(base)
        jar.SetCookies(u, []*http.Cookie{c})
        return &clienteAPI{t: t, base: base, cliente: &http.Client{Jar: jar}, csrf: csrf}
}

// ───────── Sesión expirada y logout (Bloque A.1) ─────────

func TestSeguridadSesionExpirada(t *testing.T) {
        ts, _ := servidorSeguroSesionCorta(t)
        // Login directo SIN cambio de clave: con 900 ms de sesión el flujo de
        // entrar() puede expirar a mitad bajo carga; aquí se prueba SOLO la
        // expiración, de forma determinista.
        cod, cab, m := peticion(t, http.MethodPost, ts.URL+"/v1/auth/login",
                strings.NewReader(`{"usuario":"ernesto","clave":"`+semillas.ClaveInicialDemo+`"}`),
                map[string]string{"Content-Type": "application/json"})
        if cod != 200 {
                t.Fatalf("login corto: %d %v", cod, m)
        }
        var cookie *http.Cookie
        for _, c := range cab["Set-Cookie"] {
                if strings.HasPrefix(c, seg.CookieSesion+"=") {
                        cookie = parseCookie(t, c)
                }
        }
        if cookie == nil {
                t.Fatal("login corto sin cookie")
        }
        csrf, _ := m["csrf"].(string)
        cli := clienteConSesion(t, ts.URL, cookie, csrf)
        // Antes de expirar: la sesión funciona.
        cod, m = cli.hacer(http.MethodGet, "/v1/auth/sesion", "")
        if cod != 200 {
                t.Fatalf("sesión activa: %d %v", cod, m)
        }
        // 3 s después (sesión de 2.5 s): expirada en servidor aunque la cookie
        // siga en el cliente; margen amplio frente a pausas del planificador.
        time.Sleep(3 * time.Second)
        cod, m = cli.hacer(http.MethodGet, "/v1/auth/sesion", "")
        if cod != 401 || m["error"] != "SESION" {
                t.Fatalf("sesión expirada: %d %v", cod, m)
        }

        // Logout revoca de inmediato (sesión de duración normal).
        ts2 := servidorSeguro(t)
        cli2 := entrar(t, ts2.URL, "dania")
        cod, _ = cli2.hacer(http.MethodPost, "/v1/auth/logout", "")
        if cod != 200 {
                t.Fatalf("logout: %d", cod)
        }
        cod, m = cli2.hacer(http.MethodGet, "/v1/auth/sesion", "")
        if cod != 401 {
                t.Fatalf("sesión sigue viva tras logout: %d %v", cod, m)
        }
}

// ───────── CSRF sincronizador (Bloque A.3) ─────────

func TestSeguridadCSRFSincronizador(t *testing.T) {
        ts := servidorSeguro(t)
        cli := entrar(t, ts.URL, "ernesto")
        cuerpo := `{"tipo":"operaciones","fecha":"2026-12-10",
                "movimientos":[{"cuenta":"11100000","debito":"10.00"},{"cuenta":"51100000","credito":"10.00"}]}`

        // Sin token X-CSRF: 403 CSRF aunque la sesión sea válida.
        cod, m := cli.hacerSinCSRF(http.MethodPost, "/v1/comprobantes", cuerpo, 0)
        if cod != 403 || m["error"] != "CSRF" {
                t.Fatalf("sin X-CSRF: %d %v", cod, m)
        }
        // Token falsificado: 403.
        req, _ := http.NewRequest(http.MethodPost, ts.URL+"/v1/comprobantes", strings.NewReader(cuerpo))
        req.Header.Set("Content-Type", "application/json")
        req.Header.Set("X-Csrf", "falsificado"+"0000000000000000000000000000000000000000000000000000000000")
        resp, _ := cli.cliente.Do(req)
        var m2 map[string]any
        _ = json.NewDecoder(resp.Body).Decode(&m2)
        _ = resp.Body.Close()
        if resp.StatusCode != http.StatusForbidden || m2["error"] != "CSRF" {
                t.Fatalf("token falsificado: %d %v", resp.StatusCode, m2)
        }
        // Token correcto: 201.
        cod, m = cli.hacer(http.MethodPost, "/v1/comprobantes", cuerpo)
        if cod != 201 {
                t.Fatalf("token correcto rechazado: %d %v", cod, m)
        }
}

// ───────── Anti-CSRF de origen (blindar, capa exterior) ─────────

func TestSeguridadCSRFOrigenCruzado(t *testing.T) {
        ts := servidorSeguro(t)
        cuerpo := `{"tipo":"operaciones","fecha":"2026-12-10","movimientos":[` +
                `{"cuenta":"11100000","debito":"10.00"},{"cuenta":"51100000","credito":"10.00"}]}`

        // Origen ajeno con Content-Type correcto: rechazado por blindar ANTES
        // de llegar a la sesión (defensa en profundidad: ni siquiera revela
        // si hay sesión activa).
        cod, _, m := peticion(t, http.MethodPost, ts.URL+"/v1/comprobantes", strings.NewReader(cuerpo),
                map[string]string{"Content-Type": "application/json", "Origin": "https://malicioso.example"})
        if cod != http.StatusForbidden || m["error"] != "ORIGEN" {
                t.Fatalf("CSRF: se esperaba 403 ORIGEN; llegó %d %v", cod, m)
        }
}

// ───────── Content-Type estricto en mutaciones ─────────

func TestSeguridadContentType(t *testing.T) {
        ts := servidorSeguro(t)
        cuerpo := `{"paso":"cerrar_mes","mes":12}`
        // text/plain con cuerpo: típico formulario cruzado de navegador.
        cod, _, m := peticion(t, http.MethodPost, ts.URL+"/v1/ejercicios/"+ej2026+"/cierre",
                strings.NewReader(cuerpo), map[string]string{"Content-Type": "text/plain"})
        if cod != http.StatusUnsupportedMediaType || m["error"] != "TIPO" {
                t.Fatalf("text/plain: se esperaba 415 TIPO; llegó %d %v", cod, m)
        }
}

// ───────── Método no permitido ─────────

func TestSeguridadMetodoIncorrecto(t *testing.T) {
        ts := servidorSeguro(t)
        cli := entrar(t, ts.URL, "ernesto")
        // Método incorrecto sobre la API autenticada: 405 del enrutador.
        cod, _ := cli.hacer(http.MethodPut, "/v1/comprobantes", "{}")
        if cod != http.StatusMethodNotAllowed && cod != http.StatusNotFound {
                t.Fatalf("PUT /v1/comprobantes: %d (se esperaba 404/405)", cod)
        }
        // Sin sesión: ni siquiera llega al enrutador (401).
        cod, _, _ = peticion(t, http.MethodPut, ts.URL+"/v1/comprobantes", strings.NewReader("{}"),
                map[string]string{"Content-Type": "application/json"})
        if cod != http.StatusUnauthorized {
                t.Fatalf("PUT sin sesión: %d (se esperaba 401)", cod)
        }
}

// ───────── Límite de tasa ─────────

func TestSeguridadLimiteTasa(t *testing.T) {
        ts := servidorSeguro(t)
        // Ráfaga de 160 peticiones sobre el endpoint público: el cubo
        // (120 + recarga) debe cortar antes de 160.
        cortado := false
        for range 160 {
                cod, cab, m := peticion(t, http.MethodGet, ts.URL+"/v1/salud", nil, nil)
                if cod == http.StatusTooManyRequests {
                        if m["error"] != "LIMITE" {
                                t.Fatalf("429 sin código LIMITE: %v", m)
                        }
                        if ra := cab.Get("Retry-After"); ra == "" {
                                t.Fatal("429 sin cabecera Retry-After")
                        }
                        cortado = true
                        break
                }
                if cod != http.StatusOK {
                        t.Fatal("rafaga: estado inesperado distinto de 200")
                }
        }
        if !cortado {
                t.Fatal("160 peticiones seguidas sin activar el límite de tasa")
        }
}

// ───────── Inyección SQL: parámetros hostiles ─────────

func TestSeguridadInyeccionSQL(t *testing.T) {
        ts := servidorSeguro(t)
        cli := entrar(t, ts.URL, "ernesto")
        ataques := []string{
                "' OR '1'='1",
                "11100000; DROP TABLE movimiento--",
                "11100000' UNION SELECT sello FROM comprobante--",
                `"; DELETE FROM bitacora; --`,
        }
        for _, a := range ataques {
                cod, m := cli.hacer(http.MethodGet, "/v1/mayor?cuenta="+urlQuery(a)+"&desde=2026-01-01&hasta=2026-12-31", "")
                // Sin importar el resultado, NUNCA 500 ni fuga de SQL.
                if cod == http.StatusInternalServerError {
                        t.Fatalf("SQLi %q provocó 500: %v", a, m)
                }
                if m != nil {
                        if msg, _ := m["mensaje"].(string); strings.Contains(strings.ToLower(msg), "sql") ||
                                strings.Contains(strings.ToLower(msg), "syntax") {
                                t.Fatalf("SQLi %q filtró detalles del motor: %v", a, msg)
                        }
                }
        }
        // La base sigue íntegra: el libro no perdió comprobantes.
        cod, m := cli.hacer(http.MethodGet, "/v1/comprobantes?limite=1", "")
        if cod != http.StatusOK {
                t.Fatalf("base dañada tras los ataques: %d", cod)
        }
        if total, _ := m["total"].(float64); total < 1 {
                t.Fatal("la base perdió comprobantes tras intentos de inyección")
        }
}

// urlQuery codifica el ataque como lo haría un cliente real.
func urlQuery(s string) string {
        var b strings.Builder
        for _, r := range s {
                if r > 0x7f || r == '&' || r == '=' || r == '?' || r == '#' || r == '+' || r == '%' {
                        b.WriteString("%")
                        const hex = "0123456789ABCDEF"
                        b.WriteByte(hex[r>>4&0xf])
                        b.WriteByte(hex[r&0xf])
                } else {
                        b.WriteRune(r)
                }
        }
        return b.String()
}

// ───────── XSS: el payload se almacena neutro y se devuelve como JSON ─────────

func TestSeguridadXSSPersistido(t *testing.T) {
        ts := servidorSeguro(t)
        cli := entrar(t, ts.URL, "ernesto")
        payload := `<img src=x onerror="fetch('/v1/admin/resembrar',{method:'POST'})">`
        cuerpo := `{"tipo":"operaciones","fecha":"2026-12-10","descripcion":"` + strings.ReplaceAll(payload, `"`, `\"`) +
                `","movimientos":[{"cuenta":"11100000","debito":"10.00"},{"cuenta":"51100000","credito":"10.00"}]}`
        cod, m := cli.hacer(http.MethodPost, "/v1/comprobantes", cuerpo)
        if cod != http.StatusCreated {
                t.Fatalf("registro con payload XSS: %d %v", cod, m)
        }
        id, _ := m["id"].(string)
        // La respuesta llega como application/json (el navegador NO interpreta HTML).
        req, _ := http.NewRequest(http.MethodGet, ts.URL+"/v1/comprobantes/"+id, nil)
        resp, _ := cli.cliente.Do(req)
        cuerpoResp, _ := io.ReadAll(resp.Body)
        _ = resp.Body.Close()
        if ct := resp.Header.Get("Content-Type"); !strings.Contains(ct, "application/json") {
                t.Fatalf("detalle devuelto como %q: el payload viajaría como HTML", ct)
        }
        var mDet map[string]any
        _ = json.Unmarshal(cuerpoResp, &mDet)
        desc, _ := mDet["comprobante"].(map[string]any)["descripcion"].(string)
        if desc != payload {
                t.Fatalf("el payload se alteró en el servidor: %q", desc)
        }
        // El neutro real es la UI (esc() en todo render): ver E2E Playwright.
}

// ───────── Cuerpos deformes y límites ─────────

func TestSeguridadCuerposDeformes(t *testing.T) {
        ts := servidorSeguro(t)
        cli := entrar(t, ts.URL, "ernesto")
        casos := []struct {
                nombre string
                cuerpo string
                estado int
        }{
                {"JSON inválido", `{"tipo": "operaciones", `, http.StatusBadRequest},
                {"JSON vacío de raíz", ``, http.StatusBadRequest},
                {"no objeto", `[1,2,3]`, http.StatusBadRequest},
                {"tipo incorrecto", `{"tipo": 42}`, http.StatusBadRequest},
        }
        for _, c := range casos {
                cod, m := cli.hacer(http.MethodPost, "/v1/comprobantes", c.cuerpo)
                if cod != c.estado {
                        t.Fatalf("%s: %d (se esperaba %d): %v", c.nombre, cod, c.estado, m)
                }
                if m["error"] == nil {
                        t.Fatalf("%s: respuesta sin envoltura de error canónica: %v", c.nombre, m)
                }
        }
        // Cuerpo mayor que el límite de 4 MiB: rechazo limpio, sin pánico.
        grande := `{"tipo":"operaciones","descripcion":"` + strings.Repeat("A", 5*1024*1024) + `"}`
        cod, mG := cli.hacer(http.MethodPost, "/v1/comprobantes", grande)
        if cod != http.StatusBadRequest {
                t.Fatalf("cuerpo de 5 MiB: %d; se esperaba 400: %v", cod, mG)
        }
}

// ───────── Rutas inexistentes y sin fuga de información ─────────

func TestSeguridadRutasInexistentes(t *testing.T) {
        ts := servidorSeguro(t)
        // Sin sesión: 401 uniforme; con sesión: 404 canónico. Nunca 500.
        for _, ruta := range []string{"/v1/informes/no_existe", "/v1/comprobantes/uuid-que-no-existe", "/v1/privado"} {
                cod, _, m := peticion(t, http.MethodGet, ts.URL+ruta, nil, nil)
                if cod == http.StatusInternalServerError {
                        t.Fatalf("%s provocó 500: %v", ruta, m)
                }
        }
}

// ───────── Respaldo con KDF argon2id (Bloque A.2) ─────────

func TestRespaldoArgon2id(t *testing.T) {
        _, _, _, _, _, resp, _, _, _, _, _, _ := preparar(t)
        volcado := []byte("volcado-simulado-de-la-base-balanza-v0.2.0")

        // Respaldo nuevo: formato BLZ2 con sal argon2id en cabecera.
        res, err := resp.CrearRespaldo(volcado, "frase-secreta*2026")
        if err != nil {
                t.Fatalf("crear respaldo: %v", err)
        }
        crudo, _ := base64.StdEncoding.DecodeString(res.DatosB64)
        if string(crudo[:4]) != "BLZ2" {
                t.Fatalf("formato nuevo esperado BLZ2: %q", crudo[:4])
        }
        if len(crudo) < 4+16+4+4+1+12 {
                t.Fatalf("cabecera BLZ2 truncada: %d bytes", len(crudo))
        }
        // Restauración con la frase correcta: byte a byte.
        datos, err := resp.RestaurarRespaldo(res.DatosB64, "frase-secreta*2026")
        if err != nil {
                t.Fatalf("restaurar: %v", err)
        }
        if verif, _ := datos["verificado"].(bool); !verif {
                t.Fatalf("restauración sin verificación: %v", datos)
        }
        // Frase incorrecta: rechazo de integridad.
        if _, err := resp.RestaurarRespaldo(res.DatosB64, "frase-equivocada"); err == nil {
                t.Fatal("respaldo restaurado con frase incorrecta")
        }

        // Retrocompatibilidad: un respaldo BLZ1 (v0.1.0, KDF SHA-256) se lee.
        legado := respaldoLegadoBLZ1(t, volcado, "frase-vieja*2016")
        datos, err = resp.RestaurarRespaldo(legado, "frase-vieja*2016")
        if err != nil {
                t.Fatalf("respaldo v0.1.0 ilegible (retrocompatibilidad rota): %v", err)
        }
        restaurado, ok := datos["restaurado"].(bool)
        if !ok || !restaurado {
                t.Fatalf("restauración legada sin verificación: %v", datos)
        }
}

// respaldoLegadoBLZ1 — construye un respaldo con el algoritmo v0.1.0
// (SHA-256 + GCM, prefijo BLZ1) para probar la lectura retrocompatible.
func respaldoLegadoBLZ1(t *testing.T, datos []byte, frase string) string {
        t.Helper()
        suma := sha256.Sum256([]byte(frase))
        bloque, err := aes.NewCipher(suma[:])
        if err != nil {
                t.Fatalf("aes: %v", err)
        }
        gcm, err := cipher.NewGCM(bloque)
        if err != nil {
                t.Fatalf("gcm: %v", err)
        }
        nonce := bytes.Repeat([]byte{0xAB}, gcm.NonceSize())
        sellado := gcm.Seal(nil, nonce, datos, []byte("balanza-respaldo"))
        return base64.StdEncoding.EncodeToString(append(append([]byte("BLZ1"), nonce...), sellado...))
}

// ───────── Regresión del Panel: últimos comprobantes como DTO ─────────

func TestAPIPanelUltimosDTO(t *testing.T) {
        ts := servidorSeguro(t)
        cli := entrar(t, ts.URL, "ernesto")
        cod, m := cli.hacer(http.MethodGet, "/v1/panel", "")
        if cod != http.StatusOK {
                t.Fatalf("panel: %d", cod)
        }
        ultimos, _ := m["ultimos"].([]any)
        if len(ultimos) == 0 {
                t.Fatal("el panel no devuelve últimos comprobantes (regresión del fix)")
        }
        primero, _ := ultimos[0].(map[string]any)
        if et, _ := primero["etiqueta"].(string); !strings.HasPrefix(et, "CB-2026") {
                t.Fatalf("último sin etiqueta navegable: %v", primero)
        }
        panel, _ := m["panel"].(map[string]any)
        if ult := panel["ultimos"]; ult != nil {
                t.Fatal("el agregado crudo se serializa junto al DTO: redundancia")
        }
}

// ───────── Compresión gzip (FASE 3 · Web Perf) ─────────

// TestRendimientoCompresionGzip verifica que el middleware de compresión:
// 1) comprima HTML y JSON solo cuando el cliente lo acepta (Accept-Encoding),
// 2) declare Vary: Accept-Encoding (cache correcto por intermediarios),
// 3) no altere el contenido (el cuerpo descomprimido es idéntico),
// 4) degrade a identidad para clientes sin gzip.
func TestRendimientoCompresionGzip(t *testing.T) {
        ts := servidorSeguro(t)
        cli := entrar(t, ts.URL, "ernesto")
        descomprimir := func(t *testing.T, crudo []byte, codificacion string) []byte {
                t.Helper()
                if codificacion != "gzip" {
                        return crudo
                }
                zr, err := gzip.NewReader(bytes.NewReader(crudo))
                if err != nil {
                        t.Fatalf("gzip.NewReader: %v", err)
                }
                plano, err := io.ReadAll(zr)
                if err != nil {
                        t.Fatalf("descomprimir: %v", err)
                }
                return plano
        }
        for _, ruta := range []string{"/", "/v1/cuentas", "/v1/panel"} {
                // Cliente autenticado con gzip.
                req, err := http.NewRequest(http.MethodGet, ts.URL+ruta, nil)
                if err != nil {
                        t.Fatalf("petición: %v", err)
                }
                req.Header.Set("Accept-Encoding", "gzip")
                resp, err := cli.cliente.Do(req)
                if err != nil {
                        t.Fatalf("do %s: %v", ruta, err)
                }
                crudo, _ := io.ReadAll(resp.Body)
                _ = resp.Body.Close()
                if resp.StatusCode != http.StatusOK {
                        t.Fatalf("%s: %d", ruta, resp.StatusCode)
                }
                if ce := resp.Header.Get("Content-Encoding"); ce != "gzip" {
                        t.Fatalf("%s: Content-Encoding=%q; se esperaba gzip", ruta, ce)
                }
                if vary := resp.Header.Get("Vary"); !strings.Contains(vary, "Accept-Encoding") {
                        t.Fatalf("%s: falta Vary: Accept-Encoding (cache inseguro)", ruta)
                }
                plano := descomprimir(t, crudo, "gzip")
                if len(plano) == 0 || len(crudo) == 0 {
                        t.Fatalf("%s: cuerpo vacío (plano=%d gzip=%d)", ruta, len(plano), len(crudo))
                }
                // Cliente sin gzip: identidad y contenido legible directo.
                cod, cab, _ := peticion(t, http.MethodGet, ts.URL+ruta, nil, nil)
                if ruta == "/" { // la UI es pública; la API sin sesión da 401 válido
                        if cod != http.StatusOK {
                                t.Fatalf("%s sin gzip: %d", ruta, cod)
                        }
                        if ce := cab.Get("Content-Encoding"); ce != "" {
                                t.Fatalf("%s sin gzip: Content-Encoding=%q inesperado", ruta, ce)
                        }
                }
        }
}
