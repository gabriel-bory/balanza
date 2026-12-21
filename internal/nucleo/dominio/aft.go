// Reglas puras del módulo de Activos Fijos Tangibles (activos_fijos.feature).
// Sin dependencias: solo aritmética entera de centavos y calendario.

package dominio

import (
	"fmt"
)

// MesesDepreciables — número de meses completos depreciables del activo hasta
// el mes (anio, mes) inclusive, contando DESDE el mes siguiente al alta
// (escenario 2: alta 2026-11-20 → noviembre 0 meses, diciembre 1 mes).
// Nunca negativo: fechas anteriores al alta devuelven 0.
func MesesDepreciables(fechaAlta string, anio, mes int) int {
	aAlta, mAlta := anioMesDe(fechaAlta)
	if aAlta == 0 {
		return 0
	}
	n := (anio-aAlta)*12 + (mes - mAlta) // el mes del alta no se deprecia: diciembre cuenta 1
	if n < 0 {
		return 0
	}
	return n
}

// anioMesDe — "2026-11-20" → (2026, 11); (0, 0) si no parsea.
func anioMesDe(fecha string) (int, int) {
	var a, m int
	if _, err := fmt.Sscanf(fecha, "%d-%d", &a, &m); err != nil {
		return 0, 0
	}
	return a, m
}

// ErrAFTInvariante — error INV-AFT del submayor de activos fijos.
func ErrAFTInvariante(mensaje string) *ErrorInvariante {
	return &ErrorInvariante{Codigo: "INV-AFT", Mensaje: mensaje}
}

// ErrAFTActa — la baja exige acta de aprobación (RF-018).
func ErrAFTActa() *ErrorInvariante {
	return ErrAFTInvariante("INV-AFT: la baja exige el número de acta de aprobación")
}
