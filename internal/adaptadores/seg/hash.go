// Hash de claves de acceso: argon2id en formato PHC (Bloque A.1).
//
// Parámetros OWASP para servicios interactivos con memoria moderada:
// t=2 iteraciones, m=19 456 KiB (19 MiB), p=1, sal aleatoria de 16 bytes.
// El formato persistido es el PHC estándar ($argon2id$v=19$m=...,t=...,p=...$sal$hash)
// para que el hash sea portable y auditable con herramientas del ecosistema.
package seg

import (
	"crypto/rand"
	"crypto/subtle"
	"encoding/base64"
	"fmt"
	"strings"

	"golang.org/x/crypto/argon2"
)

// Parámetros del KDF de claves de acceso (OWASP, interactivo con 19 MiB).
const (
	argonTiempo    = 2
	argonMemoriaKB = 19 * 1024 // 19 456 KiB
	argonHilos     = 1
	argonSalLen    = 16
	argonClaveLen  = 32
)

// HashClave — produce el hash PHC argon2id de la clave de acceso.
func HashClave(clave string) (string, error) {
	if clave == "" {
		return "", fmt.Errorf("la clave no puede estar vacía")
	}
	sal := make([]byte, argonSalLen)
	if _, err := rand.Read(sal); err != nil {
		return "", fmt.Errorf("sal argon2id: %w", err)
	}
	derivada := argon2.IDKey([]byte(clave), sal, argonTiempo, argonMemoriaKB, argonHilos, argonClaveLen)
	return fmt.Sprintf("$argon2id$v=%d$m=%d,t=%d,p=%d$%s$%s",
		argon2.Version, argonMemoriaKB, argonTiempo, argonHilos,
		base64.RawStdEncoding.EncodeToString(sal),
		base64.RawStdEncoding.EncodeToString(derivada)), nil
}

// VerificarClave — compara la clave candidata contra el hash PHC persistido.
// Repite el KDF con los parámetros EXACTOS del hash original (los hashes
// viejos con otros parámetros siguen verificando) en comparación de tiempo
// constante. Un hash PHC malformado no verifica nunca.
func VerificarClave(hashPHC, clave string) bool {
	partes := strings.Split(hashPHC, "$")
	// "", "argon2id", "v=19", "m=...,t=...,p=...", sal, hash
	if len(partes) != 6 || partes[1] != "argon2id" {
		return false
	}
	var version int
	if _, err := fmt.Sscanf(partes[2], "v=%d", &version); err != nil || version != argon2.Version {
		return false
	}
	var m uint32
	var t uint32
	var p uint8
	if _, err := fmt.Sscanf(partes[3], "m=%d,t=%d,p=%d", &m, &t, &p); err != nil {
		return false
	}
	sal, err := base64.RawStdEncoding.DecodeString(partes[4])
	if err != nil {
		return false
	}
	esperada, err := base64.RawStdEncoding.DecodeString(partes[5])
	if err != nil {
		return false
	}
	derivada := argon2.IDKey([]byte(clave), sal, t, m, p, uint32(len(esperada)))
	return subtle.ConstantTimeCompare(derivada, esperada) == 1
}

// ClaveFuerte — política mínima de la unidad: 10 caracteres. Se aplica en el
// cambio de clave obligatorio y en cada actualización posterior.
func ClaveFuerte(clave string) bool {
	return len(clave) >= 10
}
