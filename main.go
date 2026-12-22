// Balanza: núcleo contable offline-first para MIPYMES cubanas.
// Binario único (ADR-001, matriz D3-4: Go 4,65) que sirve la API /v1 y
// la UI en el navegador local (ADR-002) sobre SQLite en modo WAL (ADR-003).
//
// v0.2.0: autenticación real por sesiones (argon2id + HMAC), CSRF
// sincronizador, TLS local autofirmado (-tls-auto), módulos AFT + MINFP,
// Inventarios a costo promedio ponderado y Nómina cubana con protección
// de datos personales cifrada (AES-256-GCM, Ley 149/2022).
//
// Uso:  balanza [-dir datos] [-addr 0.0.0.0:3000] [-resembrar]
//
//      [-tls-cert cert.pem] [-tls-key key.pem] [-tls-auto]
//      [-sesion-horas 8]
package main

import (
        "context"
        "embed"
        "flag"
        "fmt"
        "io/fs"
        "log"
        "net/http"
        "os"
        "os/signal"
        "path/filepath"
        "syscall"
        "time"

        "balanza/internal/adaptadores/httpapi"
        "balanza/internal/adaptadores/seg"
        "balanza/internal/adaptadores/sqlite"
        "balanza/internal/nucleo/servicios"
        "balanza/internal/semillas"
)

//go:embed all:web
var webFS embed.FS

const version = "0.2.2"

func main() {
        dirDatos := flag.String("dir", "datos", "directorio de datos (base SQLite y claves)")
        addr := flag.String("addr", "0.0.0.0:3000", "dirección de escucha (ADR-002: localhost en producción)")
        resembrar := flag.Bool("resembrar", false, "restablecer el escenario de demostración antes de arrancar")
        tlsCert := flag.String("tls-cert", "", "certificado TLS PEM para servir HTTPS (LAN de la MIPYME)")
        tlsClave := flag.String("tls-key", "", "clave privada TLS PEM del certificado")
        tlsAuto := flag.Bool("tls-auto", false, "generar y usar un certificado X.509 autofirmado local (primer arranque)")
        sesionHoras := flag.Int("sesion-horas", 8, "duración de la sesión de trabajo en horas (1-24)")
        flag.Parse()

        rutaBase, _ := filepath.Abs(*dirDatos)
        rutaDB := filepath.Join(rutaBase, "balanza.db")

        // Clave AES-256 de datos personales (Ley 149/2022 · Bloque D): se carga
        // ANTES de resembrar porque la siembra cifra la identidad de los
        // trabajadores con la clave de esta unidad.
        claveDatos, err := seg.CargarOGenerarClaveDatos(rutaBase)
        if err != nil {
                log.Fatalf("clave de datos personales: %v", err)
        }
        cifrador, err := seg.NuevoCifradorDatos(claveDatos)
        if err != nil {
                log.Fatalf("cifrador de datos personales: %v", err)
        }
        if *resembrar {
                if err := semillas.Rehacer(rutaDB, cifrador); err != nil {
                        log.Fatalf("re-siembra: %v", err)
                }
        }

        db, err := sqlite.Abrir(rutaDB)
        if err != nil {
                log.Fatalf("abrir base: %v", err)
        }

        // Claves Ed25519 de la unidad (ADR-005).
        claves, err := seg.CargarOGenerar(rutaBase)
        if err != nil {
                log.Fatalf("claves: %v", err)
        }

        // Clave HMAC de sesiones (Bloque A.1): persistente para no invalidar
        // sesiones en cada rearranque de la unidad.
        claveSesiones, err := seg.CargarOGenerarClaveSesiones(rutaBase)
        if err != nil {
                log.Fatalf("clave de sesiones: %v", err)
        }
        if *sesionHoras < 1 || *sesionHoras > 24 {
                log.Fatalf("-sesion-horas debe estar entre 1 y 24")
        }

        // Cableado del hexágono (ADR-008): servicios reciben puertos.
        registro := servicios.NuevoRegistro(db)
        informes := servicios.NuevosInformes(db)
        cierre := servicios.NuevoCierre(db, registro)
        sync := servicios.NuevoSync(db, registro, claves.Privada)
        respaldos := servicios.NuevosRespaldo(db)
        tasas := servicios.NuevasTasas(db)
        facturacion := servicios.NuevaFacturacion(db, registro)
        aft := servicios.NuevaAFT(db, registro)
        inventario := servicios.NuevaInventario(db, registro)
        nomina := servicios.NuevaNomina(db, registro, cifrador)
        sesiones := seg.NuevoGestorSesiones(db, claveSesiones, time.Duration(*sesionHoras)*time.Hour)

        // Semilla del escenario demo (idempotente).
        if err := semillas.Sembrar(db, cifrador); err != nil {
                log.Fatalf("sembrar: %v", err)
        }

        // Volcado consistente para el respaldo (VACUML INTO en temporal).
        volcar := func() ([]byte, error) {
                tmp := filepath.Join(os.TempDir(), fmt.Sprintf("balanza-volcado-%d.db", time.Now().UnixNano()))
                defer func() { _ = os.Remove(tmp) }() // mejor esfuerzo: el temporal restante es inofensivo
                if err := db.VolcarA(tmp); err != nil {
                        return nil, err
                }
                return os.ReadFile(tmp)
        }

        // Re-siembra en caliente para la demo (cierra, borra, siembra).
        resembrarF := func() error {
                if err := db.Cerrar(); err != nil {
                        return err
                }
                return semillas.Rehacer(rutaDB, cifrador)
        }

        webSub, err := fs.Sub(webFS, "web")
        if err != nil {
                log.Fatalf("web: %v", err)
        }
        srv := httpapi.Nuevo(db, registro, informes, cierre, sync, respaldos, tasas, facturacion,
                aft, inventario, nomina, sesiones, version, volcar, resembrarF, webSub)

        server := &http.Server{
                Addr:              *addr,
                Handler:           srv.Handler(),
                ReadHeaderTimeout: 10 * time.Second,
        }

        // TLS local (Bloque A.3): LAN de la MIPYME con certificado propio.
        usarTLS := *tlsAuto || (*tlsCert != "" && *tlsClave != "")
        if usarTLS {
                if *tlsAuto && *tlsCert == "" {
                        host, _, _ := separarHost(*addr)
                        certPEM, clavePEM, errTLS := seg.CargarOGenerarTLS(rutaBase, host)
                        if errTLS != nil {
                                log.Fatalf("tls-auto: %v", errTLS)
                        }
                        rutaCert := filepath.Join(rutaBase, "tls-cert.pem")
                        rutaClave := filepath.Join(rutaBase, "tls-key.pem")
                        if err := os.WriteFile(rutaCert, certPEM, 0o600); err != nil { // G306: privado aunque sea público (huella verificable en el log)
                                log.Fatalf("tls-auto: %v", err)
                        }
                        if err := os.WriteFile(rutaClave, clavePEM, 0o600); err != nil {
                                log.Fatalf("tls-auto: %v", err)
                        }
                        *tlsCert, *tlsClave = rutaCert, rutaClave
                }
                srv.ActivarHSTS()
        }

        // Apagado limpio: WAL deja la base íntegra tras cualquier corte.
        go func() {
                sig := make(chan os.Signal, 1)
                signal.Notify(sig, os.Interrupt, syscall.SIGTERM)
                <-sig
                ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
                defer cancel()
                _ = server.Shutdown(ctx) // apagado: sin receptor de error
                _ = db.Cerrar()
                log.Println("· Balanza detenido limpiamente.")
        }()

        esquema := "http"
        if usarTLS {
                esquema = "https"
        }
        log.Printf("· Balanza %s — núcleo contable offline (Go + SQLite WAL)", version)
        log.Printf("· UI y API en %s://%s · datos: %s", esquema, *addr, rutaBase)
        log.Printf("· Autenticación activa: sesiones firmadas de %d h · argon2id · CSRF sincronizador", *sesionHoras)
        log.Printf("· Ley 149/2022: identidad de trabajadores cifrada en reposo (AES-256-GCM) · enmascaramiento por rol")
        if usarTLS {
                log.Printf("· TLS activo (%s) · HSTS habilitado", *tlsCert)
        }
        log.Printf("· Huella pública Ed25519 de esta unidad: %s…", claves.Huella())
        if usarTLS {
                if err := server.ListenAndServeTLS(*tlsCert, *tlsClave); err != nil && err != http.ErrServerClosed {
                        log.Fatalf("servidor TLS: %v", err)
                }
                return
        }
        if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
                log.Fatalf("servidor: %v", err)
        }
}

// separarHost — "0.0.0.0:3000" → ("0.0.0.0", 3000).
func separarHost(addr string) (string, int, error) {
        var host string
        var puerto int
        if i := lastIndexDosPuntos(addr); i >= 0 {
                host = addr[:i]
                if _, err := fmt.Sscanf(addr[i+1:], "%d", &puerto); err != nil {
                        return "localhost", 3000, err
                }
        } else {
                host, puerto = addr, 3000
        }
        if host == "" || host == "0.0.0.0" || host == "::" {
                host = "localhost" // nombre estable para el SAN del certificado
        }
        return host, puerto, nil
}

func lastIndexDosPuntos(s string) int {
        for i := len(s) - 1; i >= 0; i-- {
                if s[i] == ':' {
                        return i
                }
        }
        return -1
}
