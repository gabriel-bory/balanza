// Cifrador de datos personales en reposo (Ley 149/2022 · Bloque D).
// AES-256-GCM con nonce aleatorio de 12 bytes por registro: el texto sellado
// viaja como BLOB opaco hacia el almacén y la clave NUNCA sale de la unidad
// (archivo clave-datos.key junto a la base, permisos 0600, fuera de los
// respaldos que el usuario comparte). Implementa puertos.Cifrador: el núcleo
// no conoce el algoritmo, solo el puerto.

package seg

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"errors"
	"fmt"
	"os"
	"path/filepath"
)

// CifradorDatos — AES-256-GCM sobre una clave de 32 bytes.
type CifradorDatos struct {
	gcm cipher.AEAD
}

// NuevoCifradorDatos construye el cifrador con una clave de 256 bits.
func NuevoCifradorDatos(clave []byte) (*CifradorDatos, error) {
	if len(clave) != 32 {
		return nil, fmt.Errorf("la clave de datos personales debe ser de 32 bytes (recibidos %d)", len(clave))
	}
	bloque, err := aes.NewCipher(clave)
	if err != nil {
		return nil, err
	}
	gcm, err := cipher.NewGCM(bloque)
	if err != nil {
		return nil, err
	}
	return &CifradorDatos{gcm: gcm}, nil
}

// Cifrar sella el texto: nonce aleatorio || ciphertext+tag (BLOB del almacén).
func (c *CifradorDatos) Cifrar(texto string) ([]byte, error) {
	nonce := make([]byte, c.gcm.NonceSize())
	if _, err := rand.Read(nonce); err != nil {
		return nil, err
	}
	return c.gcm.Seal(nonce, nonce, []byte(texto), nil), nil
}

// Descifrar abre el BLOB: valida el tag GCM (integridad + autenticidad).
func (c *CifradorDatos) Descifrar(datos []byte) (string, error) {
	ns := c.gcm.NonceSize()
	if len(datos) < ns {
		return "", errors.New("registro cifrado truncado (nonce ausente)")
	}
	claro, err := c.gcm.Open(nil, datos[:ns], datos[ns:], nil)
	if err != nil {
		return "", errors.New("registro cifrado inválido: tag GCM o clave incorrecta")
	}
	return string(claro), nil
}

// CargarOGenerarClaveDatos — clave AES-256 persistente de la unidad, misma
// disciplina que la clave HMAC de sesiones (Bloque A.1): si no existe se
// genera con CSPRNG y se guarda con 0600; si existe se reutiliza para no
// dejar ilegibles los datos personales de nómina entre rearranques.
func CargarOGenerarClaveDatos(dirDatos string) ([]byte, error) {
	ruta := filepath.Join(dirDatos, "clave-datos.key")
	if clave, err := os.ReadFile(ruta); err == nil {
		if len(clave) != 32 {
			return nil, fmt.Errorf("clave-datos.key corrupta: %d bytes (se esperaban 32)", len(clave))
		}
		return clave, nil
	}
	clave := make([]byte, 32)
	if _, err := rand.Read(clave); err != nil {
		return nil, err
	}
	if err := os.MkdirAll(dirDatos, 0o750); err != nil {
		return nil, err
	}
	if err := os.WriteFile(ruta, clave, 0o600); err != nil {
		return nil, err
	}
	return clave, nil
}
