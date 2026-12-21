// Agregado de Inventarios a costo promedio ponderado móvil
// (inventario.feature · RF-013, RF-014, RN-10). Puro: sin SQLite, sin HTTP.
// Las invariantes llevan el código INV-* canónico que comparten feature,
// dominio, API y pruebas BDD (D4-5). Toda la aritmética es entera (int64):
// cantidades en unidades y costos en centavos por unidad (D4-5, INV-CUADRE).

package dominio

import (
	"fmt"
	"strings"
	"time"
)

// ---------------------------------------------------------------------------
// Tipos de movimiento del kardex (libro de solo anexión)
// ---------------------------------------------------------------------------

// TipoMovInv — clase de movimiento del kardex.
type TipoMovInv string

// Tipos de movimiento del kardex de inventarios.
const (
	InvEntrada TipoMovInv = "entrada" // compra u otra entrada valorizada
	InvSalida  TipoMovInv = "salida"  // consumo/venta al costo promedio vigente
	InvAjuste  TipoMovInv = "ajuste"  // regularización por conteo físico aprobado
)

// TipoMovInvValido dice si el código corresponde a un movimiento admitido.
func TipoMovInvValido(t string) bool {
	return t == string(InvEntrada) || t == string(InvSalida) || t == string(InvAjuste)
}

// EstadoAjusteInv — ciclo de vida del ajuste por conteo físico: exige doble
// aprobación (escenario 4 de inventario.feature).
type EstadoAjusteInv string

// Estados del ajuste de inventario.
const (
	AjustePendiente EstadoAjusteInv = "pendiente" // esperando al segundo usuario
	AjusteAprobado  EstadoAjusteInv = "aprobado"  // comprobante emitido y existencia corregida
)

// ---------------------------------------------------------------------------
// Errores canónicos INV-INV / INV-EXISTENCIA / INV-STOCK / INV-AJUSTE
// ---------------------------------------------------------------------------

// errInventario construye el error INV-INVENTARIO con detalle.
func errInventario(detalle string) *ErrorInvariante {
	return &ErrorInvariante{Codigo: "INV-INVENTARIO", Mensaje: "INV-INVENTARIO: " + detalle}
}

// ErrArticuloNoEncontrado — el código no existe en el catálogo de inventario.
func ErrArticuloNoEncontrado(codigo string) *ErrorInvariante {
	return errInventario("artículo no encontrado en el inventario: " + codigo)
}

// ErrEntradaInvalida — datos de la entrada ilegibles.
func ErrEntradaInvalida(detalle string) *ErrorInvariante {
	return errInventario("entrada inválida: " + detalle)
}

// ErrExistencia — INV-EXISTENCIA con el mensaje EXACTO del feature
// (inventario.feature, escenario 3): "salida (200) mayor que existencia (150)".
func ErrExistencia(salida, existencia int64) *ErrorInvariante {
	return &ErrorInvariante{
		Codigo:   "INV-EXISTENCIA",
		Mensaje:  fmt.Sprintf("INV-EXISTENCIA: salida (%d) mayor que existencia (%d)", salida, existencia),
		Detalles: map[string]any{"salida": salida, "existencia": existencia},
	}
}

// ErrStockNegativo — INV-STOCK: la existencia jamás baja de cero. Custodia
// también los ajustes (la existencia física contada no puede ser negativa).
func ErrStockNegativo(razon string) *ErrorInvariante {
	return &ErrorInvariante{Codigo: "INV-STOCK",
		Mensaje: "INV-STOCK: la existencia no puede ser negativa (" + razon + ")"}
}

// ErrAjusteInv — INV-AJUSTE con detalle del rechazo.
func ErrAjusteInv(detalle string) *ErrorInvariante {
	return &ErrorInvariante{Codigo: "INV-AJUSTE", Mensaje: "INV-AJUSTE: " + detalle}
}

// ---------------------------------------------------------------------------
// Costo promedio ponderado móvil (RN-10): aritmética exacta en int64
// ---------------------------------------------------------------------------

// RecalcularPromedio — costo promedio ponderado móvil tras una entrada:
//
//	prom_nuevo = (existencia·prom + entrada·costoUnit) / (existencia + entrada)
//
// con redondeo half-up a centavos por unidad, sin coma flotante. Devuelve la
// nueva existencia y el nuevo costo promedio. Escenario 1 del feature:
// 100 kg a 120.00 + 100 kg a 150.00 → 200 kg a 135.00 CUP/kg.
func RecalcularPromedio(existencia, prom, entrada, costoUnit int64) (int64, int64, error) {
	if entrada <= 0 {
		return 0, 0, ErrEntradaInvalida("la cantidad de entrada debe ser mayor que cero")
	}
	if costoUnit <= 0 {
		return 0, 0, ErrEntradaInvalida("el costo unitario debe ser mayor que cero")
	}
	if existencia < 0 || prom < 0 {
		return 0, 0, ErrStockNegativo("estado del artículo corrupto al recalcular el promedio")
	}
	total := existencia*prom + entrada*costoUnit
	nueva := existencia + entrada
	return nueva, (total + nueva/2) / nueva, nil
}

// ValorSalida — valor en centavos de una salida valorizada al costo promedio
// vigente: cantidad (unidades) × prom (centavos/unidad). Escenario 2:
// 50 kg × 135.00 CUP/kg = 6750.00 CUP.
func ValorSalida(cantidad, prom int64) int64 {
	return cantidad * prom
}

// ValidarSalida — INV-EXISTENCIA/INV-STOCK antes de tocar el kardex.
func ValidarSalida(existencia, cantidad int64) error {
	if cantidad <= 0 {
		return ErrEntradaInvalida("la cantidad de salida debe ser mayor que cero")
	}
	if cantidad > existencia {
		return ErrExistencia(cantidad, existencia)
	}
	return nil
}

// ValidarAjusteFisico — el conteo físico arroja la existencia real; nunca
// negativa (INV-STOCK) y debe diferir del libro para que exista ajuste.
// Devuelve la diferencia con signo (física − libro).
func ValidarAjusteFisico(existenciaLibro, existenciaFisica int64) (int64, error) {
	if existenciaFisica < 0 {
		return 0, ErrStockNegativo("la existencia física contada es menor que cero")
	}
	return existenciaFisica - existenciaLibro, nil
}

// FechaValidaISO dice si la cadena es una fecha ISO AAAA-MM-DD real.
func FechaValidaISO(s string) bool {
	_, err := time.Parse("2006-01-02", s)
	return err == nil
}

// NormalizarCodigo — trim + mayúsculas para códigos de artículo/almacén.
func NormalizarCodigo(s string) string { return strings.ToUpper(strings.TrimSpace(s)) }
