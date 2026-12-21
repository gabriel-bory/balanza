// Paquete seg — adaptador de seguridad (hardening v0.2.0 · Bloque A).
//
// Custodia las claves de la unidad (Ed25519 para sincronización, HMAC de
// sesiones, AES-256 de datos personales y el certificado TLS local) y el
// gestor de sesiones con hash de claves argon2id en formato PHC.
//
// La criptografía es un detalle de infraestructura: el núcleo solo ve los
// puertos (Cifrador) o tipos opacos (hash PHC), nunca algoritmos.
package seg

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/sha256"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/hex"
	"encoding/pem"
	"fmt"
	"math/big"
	"net"
	"os"
	"path/filepath"
	"time"

	"crypto/ed25519"
)

// ---------------------------------------------------------------------------
// Claves Ed25519 de la unidad (ADR-005: paquetes firmados store-and-forward)
// ---------------------------------------------------------------------------

// Claves — par de firma de esta unidad. La privada jamás sale del directorio
// de datos (0600); la pública viaja en cada paquete para que el receptor
// verifique el origen.
type Claves struct {
	Privada ed25519.PrivateKey
	Publica ed25519.PublicKey
}

// Huella — hex de los primeros 16 bytes del SHA-256 de la pública: identificador
// humano verificable que se muestra en el arranque y en los paquetes.
func (c Claves) Huella() string {
	suma := sha256.Sum256(c.Publica)
	return hex.EncodeToString(suma[:16])
}

// CargarOGenerar — carga el par Ed25519 persistente de la unidad o lo crea en
// el primer arranque. Formato en disco: seed de 32 bytes sin extender (la
// semilla determina el par completo), permisos 0600.
func CargarOGenerar(dir string) (Claves, error) {
	ruta := filepath.Join(dir, "clave-ed25519.seed")
	if datos, err := os.ReadFile(ruta); err == nil {
		if len(datos) != ed25519.SeedSize {
			return Claves{}, fmt.Errorf("la semilla Ed25519 debe tener %d bytes (tiene %d)", ed25519.SeedSize, len(datos))
		}
		priv := ed25519.NewKeyFromSeed(datos)
		return Claves{Privada: priv, Publica: priv.Public().(ed25519.PublicKey)}, nil
	}
	_, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		return Claves{}, fmt.Errorf("generar Ed25519: %w", err)
	}
	if err := os.MkdirAll(dir, 0o750); err != nil {
		return Claves{}, err
	}
	if err := os.WriteFile(ruta, priv.Seed(), 0o600); err != nil {
		return Claves{}, fmt.Errorf("persistir semilla Ed25519: %w", err)
	}
	return Claves{Privada: priv, Publica: priv.Public().(ed25519.PublicKey)}, nil
}

// ---------------------------------------------------------------------------
// Clave HMAC de sesiones (Bloque A.1)
// ---------------------------------------------------------------------------

// CargarOGenerarClaveSesiones — clave de 32 bytes para firmar los tokens de
// sesión (HMAC-SHA256). Persistente: un rearranque no invalida las sesiones
// activas de la unidad.
func CargarOGenerarClaveSesiones(dir string) ([]byte, error) {
	ruta := filepath.Join(dir, "clave-sesiones.key")
	if datos, err := os.ReadFile(ruta); err == nil {
		if len(datos) != 32 {
			return nil, fmt.Errorf("la clave de sesiones debe tener 32 bytes (tiene %d)", len(datos))
		}
		return datos, nil
	}
	clave := make([]byte, 32)
	if _, err := rand.Read(clave); err != nil {
		return nil, fmt.Errorf("generar clave de sesiones: %w", err)
	}
	if err := os.MkdirAll(dir, 0o750); err != nil {
		return nil, err
	}
	if err := os.WriteFile(ruta, clave, 0o600); err != nil {
		return nil, fmt.Errorf("persistir clave de sesiones: %w", err)
	}
	return clave, nil
}

// ---------------------------------------------------------------------------
// Certificado TLS local autofirmado (Bloque A.3 · -tls-auto)
// ---------------------------------------------------------------------------

// CargarOGenerarTLS — certificado X.509 autofirmado ECDSA P-256 para la LAN
// de la MIPYME: SAN con localhost, el hostname del equipo y todas las IPs
// locales; vigencia de 825 días (máximo aceptado por navegadores actuales).
// Se persiste junto a los datos para reutilizarlo entre arranques.
func CargarOGenerarTLS(dir, host string) (certPEM, clavePEM []byte, err error) {
	rutaCert := filepath.Join(dir, "tls-autocert.pem")
	rutaClave := filepath.Join(dir, "tls-autokey.pem")
	if c, e1 := os.ReadFile(rutaCert); e1 == nil {
		if k, e2 := os.ReadFile(rutaClave); e2 == nil {
			return c, k, nil
		}
	}

	priv, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		return nil, nil, fmt.Errorf("generar ECDSA P-256: %w", err)
	}

	serial, err := rand.Int(rand.Reader, new(big.Int).Lsh(big.NewInt(1), 128))
	if err != nil {
		return nil, nil, err
	}
	plantilla := x509.Certificate{
		SerialNumber: serial,
		Subject:      pkix.Name{CommonName: "Balanza " + host, Organization: []string{"MIPYME"}},
		NotBefore:    time.Now().Add(-time.Hour),
		NotAfter:     time.Now().Add(825 * 24 * time.Hour),
		KeyUsage:     x509.KeyUsageDigitalSignature | x509.KeyUsageKeyEncipherment,
		ExtKeyUsage:  []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth},
	}
	// SAN: localhost, hostname y todas las interfaces de la unidad.
	ips := []net.IP{net.ParseIP("127.0.0.1"), net.ParseIP("::1")}
	if direcciones, err := net.InterfaceAddrs(); err == nil {
		for _, d := range direcciones {
			if ipNet, ok := d.(*net.IPNet); ok && !ipNet.IP.IsLoopback() {
				if v4 := ipNet.IP.To4(); v4 != nil {
					ips = append(ips, v4)
				} else {
					ips = append(ips, ipNet.IP)
				}
			}
		}
	}
	plantilla.IPAddresses = ips
	dns := []string{"localhost"}
	if host != "" && host != "localhost" {
		dns = append(dns, host)
	}
	plantilla.DNSNames = dns

	der, err := x509.CreateCertificate(rand.Reader, &plantilla, &plantilla, &priv.PublicKey, priv)
	if err != nil {
		return nil, nil, fmt.Errorf("emitir certificado autofirmado: %w", err)
	}
	certPEM = pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der})
	derClave, err := x509.MarshalECPrivateKey(priv)
	if err != nil {
		return nil, nil, err
	}
	clavePEM = pem.EncodeToMemory(&pem.Block{Type: "EC PRIVATE KEY", Bytes: derClave})

	if err := os.MkdirAll(dir, 0o750); err != nil {
		return nil, nil, err
	}
	if err := os.WriteFile(rutaCert, certPEM, 0o600); err != nil {
		return nil, nil, err
	}
	if err := os.WriteFile(rutaClave, clavePEM, 0o600); err != nil {
		return nil, nil, err
	}
	return certPEM, clavePEM, nil
}
