// Gestor de sesiones firmadas (Bloque A.1).
//
// Token de cookie con el formato id.hmac: id es aleatorio de 32 bytes y hmac
// es HMAC-SHA256(clave, id) con la clave persistente de la unidad. El
// almacén persiste SHA-256(token) — un volcado de la base no permite
// secuestrar sesiones. La identidad (rol y bloqueo) se RELEE de la base en
// cada petición: un cambio de rol aplica de inmediato.
package seg

import (
        "context"
        "crypto/hmac"
        "crypto/rand"
        "crypto/sha256"
        "encoding/hex"
        "errors"
        "fmt"
        "time"

        "balanza/internal/nucleo/puertos"
)

// CookieSesion — nombre de la cookie de sesión (HttpOnly; SameSite=Strict).
const CookieSesion = "balanza_sesion"

// DuracionSesionPorDefecto — jornada de trabajo (el flag -sesion-horas la
// ajusta 1-24 en el arranque; la cookie vive lo suficiente y el servidor
// impone la expiración real).
const DuracionSesionPorDefecto = 8 * time.Hour

// Política de bloqueo por intentos fallidos (Bloque A.1).
const (
        intentosBloqueo = 5
        duracionBloqueo = 15 * time.Minute
)

// errLogin — mensaje único anti-enumeración: no distingue usuario inexistente
// de clave incorrecta (OWASP A07).
var errLogin = errors.New("usuario o clave inválidas")

// SesionActiva — identidad inyectada en el contexto de cada petición.
type SesionActiva struct {
        UsuarioID        string
        Usuario          string
        Rol              string
        CSRF             string
        ExpiraEn         time.Time
        DebeCambiarClave bool
}

// GestorSesiones — emite, valida y revoca sesiones sobre el puerto de
// persistencia (el mismo adaptador SQLite del hexágono).
type GestorSesiones struct {
        almacen   puertos.AlmacenSesiones
        claveHMAC []byte
        duracion  time.Duration
}

// NuevoGestorSesiones — construye el gestor con la clave HMAC persistente y
// la duración de la sesión de esta unidad.
func NuevoGestorSesiones(a puertos.AlmacenSesiones, claveHMAC []byte, duracion time.Duration) *GestorSesiones {
        if duracion <= 0 {
                duracion = DuracionSesionPorDefecto
        }
        return &GestorSesiones{almacen: a, claveHMAC: claveHMAC, duracion: duracion}
}

// firmar — HMAC-SHA256 de un mensaje con la clave de la unidad.
func (g *GestorSesiones) firmar(mensaje string) string {
        mac := hmac.New(sha256.New, g.claveHMAC)
        mac.Write([]byte(mensaje))
        return hex.EncodeToString(mac.Sum(nil))
}

// nuevoToken — id aleatorio de 32 bytes + firma: "id.hmac".
func (g *GestorSesiones) nuevoToken() (string, error) {
        id := make([]byte, 32)
        if _, err := rand.Read(id); err != nil {
                return "", fmt.Errorf("generar token: %w", err)
        }
        idHex := hex.EncodeToString(id)
        return idHex + "." + g.firmar(idHex), nil
}

// tokenValido — verifica la forma y la firma HMAC del token de la cookie.
func (g *GestorSesiones) tokenValido(token string) bool {
        for i := len(token) - 1; i >= 0; i-- {
                if token[i] == '.' {
                        return hmac.Equal([]byte(g.firmar(token[:i])), []byte(token[i+1:]))
                }
        }
        return false
}

// hashToken — SHA-256 del token completo: lo que persiste el almacén.
func hashToken(token string) string {
        suma := sha256.Sum256([]byte(token))
        return hex.EncodeToString(suma[:])
}

// Login — verifica credenciales argon2id, aplica el bloqueo por intentos
// fallidos y crea la sesión (token + CSRF sincronizador).
func (g *GestorSesiones) Login(ctx context.Context, usuario, clave string) (string, *SesionActiva, error) {
        cred, err := g.almacen.CredencialesPorNombre(ctx, usuario)
        if err != nil {
                return "", nil, errLogin // usuario inexistente: mismo mensaje (anti-enumeración)
        }
        // Bloqueo temporal activo: ni siquiera evalúa la clave.
        if cred.BloqueadoHasta != "" {
                if hasta, err := time.Parse(time.RFC3339, cred.BloqueadoHasta); err == nil && time.Now().Before(hasta) {
                        return "", nil, fmt.Errorf("la cuenta está bloqueada temporalmente por intentos fallidos; reintente después de %s",
                                hasta.Format("15:04"))
                }
        }
        if !VerificarClave(cred.HashClave, clave) {
                bloqueo := ""
                if cred.IntentosFallidos+1 >= intentosBloqueo {
                        bloqueo = time.Now().Add(duracionBloqueo).Format(time.RFC3339)
                }
                _ = g.almacen.RegistrarIntentoFallido(ctx, cred.ID, bloqueo)
                return "", nil, errLogin
        }
        if err := g.almacen.ReiniciarIntentos(ctx, cred.ID); err != nil {
                return "", nil, err
        }

        token, err := g.nuevoToken()
        if err != nil {
                return "", nil, err
        }
        csrf := make([]byte, 32)
        if _, err := rand.Read(csrf); err != nil {
                return "", nil, fmt.Errorf("generar CSRF: %w", err)
        }
        expira := time.Now().Add(g.duracion)
        s := puertos.Sesion{
                HashToken: hashToken(token), UsuarioID: cred.ID,
                CSRF: hex.EncodeToString(csrf), CreadoEn: time.Now().Format(time.RFC3339),
                ExpiraEn: expira.Format(time.RFC3339),
        }
        if err := g.almacen.CrearSesion(ctx, s); err != nil {
                return "", nil, err
        }
        return token, &SesionActiva{
                UsuarioID: cred.ID, Usuario: cred.Nombre, Rol: cred.Rol,
                CSRF: s.CSRF, ExpiraEn: expira, DebeCambiarClave: cred.DebeCambiarClave,
        }, nil
}

// Validar — resuelve la sesión del token: firma del token, revocación,
// expiración y releo de la identidad vigente (rol y bloqueo) en cada petición.
func (g *GestorSesiones) Validar(ctx context.Context, token string) (*SesionActiva, error) {
        if !g.tokenValido(token) {
                return nil, errors.New("token de sesión inválido")
        }
        s, err := g.almacen.SesionPorHash(ctx, hashToken(token))
        if err != nil {
                return nil, errors.New("sesión no reconocida")
        }
        if s.Revocada {
                return nil, errors.New("la sesión fue revocada")
        }
        expira, err := time.Parse(time.RFC3339, s.ExpiraEn)
        if err != nil || time.Now().After(expira) {
                return nil, errors.New("la sesión expiró")
        }
        cred, err := g.almacen.CredencialesPorID(ctx, s.UsuarioID)
        if err != nil {
                return nil, errors.New("el usuario de la sesión ya no existe")
        }
        return &SesionActiva{
                UsuarioID: cred.ID, Usuario: cred.Nombre, Rol: cred.Rol,
                CSRF: s.CSRF, ExpiraEn: expira, DebeCambiarClave: cred.DebeCambiarClave,
        }, nil
}

// Logout — revoca la sesión en el servidor: la cookie muere de inmediato.
func (g *GestorSesiones) Logout(ctx context.Context, token string) error {
        if !g.tokenValido(token) {
                return nil // cerrar sesión con una cookie ajena es un no-op, no un error
        }
        return g.almacen.RevocarSesion(ctx, hashToken(token))
}

// CambiarClave — verifica la clave actual con argon2id, aplica la política de
// fortaleza y persiste el nuevo hash PHC. La sesión sigue activa; el flag de
// cambio obligatorio se despeja en la propia sesión y en la base.
func (g *GestorSesiones) CambiarClave(ctx context.Context, ses *SesionActiva, actual, nueva string) error {
        cred, err := g.almacen.CredencialesPorID(ctx, ses.UsuarioID)
        if err != nil {
                return errors.New("el usuario de la sesión ya no existe")
        }
        if !VerificarClave(cred.HashClave, actual) {
                return errors.New("la clave actual es incorrecta")
        }
        if !ClaveFuerte(nueva) {
                return errors.New("la nueva clave debe tener al menos 10 caracteres")
        }
        hash, err := HashClave(nueva)
        if err != nil {
                return err
        }
        if err := g.almacen.CambiarClaveUsuario(ctx, ses.UsuarioID, hash); err != nil {
                return err
        }
        ses.DebeCambiarClave = false
        return nil
}
