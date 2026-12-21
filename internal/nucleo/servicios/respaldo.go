// Respaldo cifrado de la base (respaldo.feature · Bloque A.2).
// Formato BLZ2: «BLZ2» + sal argon2id (16) + parámetros KDF (4+4+1) + nonce
// (12) + sellado AES-256-GCM. La restauración verifica la integridad ANTES
// de tocar nada: un respaldo corrupto o con otra frase se rechaza y la base
// vigente permanece intacta. Se sigue leyendo el formato BLZ1 de v0.1.0
// (KDF SHA-256) por retrocompatibilidad.

package servicios

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/binary"
	"encoding/hex"
	"fmt"
	"strings"
	"time"

	"golang.org/x/crypto/argon2"

	"balanza/internal/nucleo/puertos"
)

// ResultadoRespaldo — DTO del respaldo cifrado que viaja al navegador.
type ResultadoRespaldo struct {
	Nombre     string `json:"nombre"`
	DatosB64   string `json:"datos_b64"`
	SHA256     string `json:"sha256"` // del volcado en claro: igual al verificar
	Verificado bool   `json:"verificado"`
	Bytes      int    `json:"bytes"`
	CreadoEn   string `json:"creado_en"`
}

// RespaldoSvc — crea y verifica respaldos cifrados de la instantánea.
type RespaldoSvc struct {
	almacen puertos.Almacen
}

// NuevosRespaldo — el servicio recibe el almacén por puertos (hexágono).
func NuevosRespaldo(a puertos.Almacen) *RespaldoSvc {
	return &RespaldoSvc{almacen: a}
}

// Parámetros del KDF argon2id (RFC 9106, perfil interactivo).
const (
	fraseMinimaRespaldo        = 8
	aadRespaldoV2              = "balanza-respaldo-v2"
	kdfIteraciones      uint32 = 3
	kdfMemoriaKiB              = 64 * 1024
	kdfParalelismo      uint8  = 1
)

// CrearRespaldo cifra el volcado con AES-256-GCM bajo una clave argon2id
// derivada de la frase, y verifica la legibilidad del resultado ANTES de
// entregarlo: nunca se entrega un respaldo que no se pueda leer.
func (s *RespaldoSvc) CrearRespaldo(volcado []byte, frase string) (*ResultadoRespaldo, error) {
	if len(volcado) == 0 {
		return nil, &ErrorPeticion{Mensaje: "el volcado está vacío: no hay nada que respaldar"}
	}
	frase = strings.TrimSpace(frase)
	if len(frase) < fraseMinimaRespaldo {
		return nil, &ErrorPeticion{Mensaje: fmt.Sprintf("la frase debe tener al menos %d caracteres", fraseMinimaRespaldo)}
	}
	sal := make([]byte, 16)
	nonce := make([]byte, 12)
	if _, err := rand.Read(sal); err != nil {
		return nil, err
	}
	if _, err := rand.Read(nonce); err != nil {
		return nil, err
	}
	clave := argon2.IDKey([]byte(frase), sal, kdfIteraciones, kdfMemoriaKiB, kdfParalelismo, 32)
	gcm, err := nuevoGCM(clave)
	if err != nil {
		return nil, err
	}
	sellado := gcm.Seal(nil, nonce, volcado, []byte(aadRespaldoV2))

	cuerpo := make([]byte, 0, 4+16+9+12+len(sellado))
	cuerpo = append(cuerpo, "BLZ2"...)
	cuerpo = append(cuerpo, sal...)
	var params [9]byte // 4 iteraciones + 4 memoria + 1 paralelismo, LE
	binary.LittleEndian.PutUint32(params[0:4], kdfIteraciones)
	binary.LittleEndian.PutUint32(params[4:8], kdfMemoriaKiB)
	params[8] = kdfParalelismo
	cuerpo = append(cuerpo, params[:]...)
	cuerpo = append(cuerpo, nonce...)
	cuerpo = append(cuerpo, sellado...)

	// Verificación inmediata: descifrar lo recién escrito con la misma frase.
	if _, err := descifrarRespaldo(cuerpo, frase); err != nil {
		return nil, &ErrorEstado{Mensaje: "RESPALDO-CORRUPTO: el respaldo recién escrito no verifica: " + err.Error()}
	}
	suma := sha256.Sum256(volcado)
	return &ResultadoRespaldo{
		Nombre:     "balanza-respaldo-" + time.Now().Format("20060102-150405"),
		DatosB64:   base64.StdEncoding.EncodeToString(cuerpo),
		SHA256:     hex.EncodeToString(suma[:]),
		Verificado: true,
		Bytes:      len(volcado),
		CreadoEn:   ahora(),
	}, nil
}

// RestaurarRespaldo descifra y verifica integridad SIN tocar la base vigente:
// devuelve los metadatos (sha256 del contenido en claro) para confirmar.
func (s *RespaldoSvc) RestaurarRespaldo(datosB64, frase string) (map[string]any, error) {
	crudo, err := base64.StdEncoding.DecodeString(strings.TrimSpace(datosB64))
	if err != nil {
		return nil, &ErrorPeticion{Mensaje: "RESPALDO-FORMATO: base64 ilegible"}
	}
	claro, err := descifrarRespaldo(crudo, strings.TrimSpace(frase))
	if err != nil {
		return nil, err
	}
	suma := sha256.Sum256(claro)
	return map[string]any{
		"restaurado": true,
		"verificado": true,
		"sha256":     hex.EncodeToString(suma[:]),
		"bytes":      len(claro),
	}, nil
}

// descifrarRespaldo — lee BLZ2 (argon2id + sal) y BLZ1 (v0.1.0, SHA-256).
func descifrarRespaldo(crudo []byte, frase string) ([]byte, error) {
	if len(crudo) < 4 {
		return nil, &ErrorPeticion{Mensaje: "RESPALDO-FORMATO: demasiado corto para ser un respaldo"}
	}
	switch string(crudo[:4]) {
	case "BLZ2":
		if len(crudo) < 4+16+9+12 {
			return nil, &ErrorPeticion{Mensaje: "RESPALDO-FORMATO: cabecera BLZ2 truncada"}
		}
		sal := crudo[4:20]
		iter := binary.LittleEndian.Uint32(crudo[20:24])
		mem := binary.LittleEndian.Uint32(crudo[24:28])
		par := crudo[28]
		nonce := crudo[29:41]
		sellado := crudo[41:]
		clave := argon2.IDKey([]byte(frase), sal, iter, mem, par, 32)
		gcm, err := nuevoGCM(clave)
		if err != nil {
			return nil, err
		}
		claro, err := gcm.Open(nil, nonce, sellado, []byte(aadRespaldoV2))
		if err != nil {
			return nil, &ErrorEstado{Mensaje: "RESPALDO-CORRUPTO: la autenticación AES-GCM falló (frase errónea o byte dañado)"}
		}
		return claro, nil
	case "BLZ1":
		if len(crudo) < 4+12+16 {
			return nil, &ErrorPeticion{Mensaje: "RESPALDO-FORMATO: cabecera BLZ1 truncada"}
		}
		nonce := crudo[4:16]
		sellado := crudo[16:]
		suma := sha256.Sum256([]byte(frase))
		gcm, err := nuevoGCM(suma[:])
		if err != nil {
			return nil, err
		}
		claro, err := gcm.Open(nil, nonce, sellado, []byte("balanza-respaldo"))
		if err != nil {
			return nil, &ErrorEstado{Mensaje: "RESPALDO-CORRUPTO: la autenticación AES-GCM falló (frase errónea o byte dañado)"}
		}
		return claro, nil
	}
	return nil, &ErrorPeticion{Mensaje: "RESPALDO-FORMATO: no es un respaldo Balanza (BLZ1 | BLZ2)"}
}

// nuevoGCM — cifrador AES-256-GCM a partir de la clave derivada.
func nuevoGCM(clave []byte) (cipher.AEAD, error) {
	bloque, err := aes.NewCipher(clave)
	if err != nil {
		return nil, err
	}
	return cipher.NewGCM(bloque)
}
