// Agregado de Nómina con conceptos parametrizables y protección de datos
// personales (nomina.feature · RF-015, RF-016, RF-017, RN-11, Ley 149/2022).
// Puro: sin SQLite, sin HTTP, sin criptografía (el cifrado AES-256-GCM en
// reposo vive en el adaptador seg; aquí viven las reglas de cálculo, las
// tasas vigentes y el enmascaramiento por rol). Aritmética entera: importes
// en centavos int64 y tasas en puntos básicos (1 pb = 0,01 %).

package dominio

import (
	"fmt"
	"strings"
)

// ---------------------------------------------------------------------------
// Tipos y constantes
// ---------------------------------------------------------------------------

// EstadoNomina — ciclo de vida: procesada (calculada, mutable) y
// contabilizada (asiento emitido; invariante: no se recalcula).
type EstadoNomina string

// Estados de la nómina mensual.
const (
	NomProcesada     EstadoNomina = "procesada"     // calculada con tasas vigentes al período
	NomContabilizada EstadoNomina = "contabilizada" // asiento de gastos/pasivos emitido
)

// TipoConceptoNom — devengo (suma al bruto) o retención (resta).
type TipoConceptoNom string

// Tipos de concepto del catálogo salarial firmado.
const (
	Devengo   TipoConceptoNom = "devengo"
	Retencion TipoConceptoNom = "retencion"
)

// TipoConceptoValido dice si el código es devengo o retención.
func TipoConceptoValido(t string) bool {
	return t == string(Devengo) || t == string(Retencion)
}

// BaseConcepto — base de cálculo del concepto. La versión MIPYME trabaja
// sobre el salario básico (los devengos por importe fijo usan tasa 100 %).
const BaseConcepto = "salario_basico"

// PuntosBasicosPorUnidad — una tasa de 10000 pb aplica el 100,00 % de la base.
const PuntosBasicosPorUnidad int64 = 10000

// ---------------------------------------------------------------------------
// Errores canónicos INV-NOMINA (mismo contrato que el resto del libro)
// ---------------------------------------------------------------------------

// errNomina construye el error INV-NOMINA con detalle.
func errNomina(detalle string) *ErrorInvariante {
	return &ErrorInvariante{Codigo: "INV-NOMINA", Mensaje: "INV-NOMINA: " + detalle}
}

// ErrNominaYaExiste — ya hay nómina para ese período.
func ErrNominaYaExiste(anio, mes int) *ErrorInvariante {
	return errNomina(fmt.Sprintf("ya existe una nómina para %d-%02d", anio, mes))
}

// ErrNominaEstado — operación no admitida por el estado.
func ErrNominaEstado(estado, operacion string) *ErrorInvariante {
	return errNomina(fmt.Sprintf("la nómina está %s y no admite %s", estado, operacion))
}

// ErrNominaNoEncontrado — no hay nómina del período.
func ErrNominaNoEncontrado(anio, mes int) *ErrorInvariante {
	return errNomina(fmt.Sprintf("no existe nómina de %d-%02d", anio, mes))
}

// ErrNominaPorID — identificador de nómina inexistente.
func ErrNominaPorID(id string) *ErrorInvariante {
	return errNomina("nómina no encontrada: " + id)
}

// ErrTrabajadorDuplicado — código de trabajador repetido.
func ErrTrabajadorDuplicado(codigo string) *ErrorInvariante {
	return errNomina("ya existe un trabajador con el código " + codigo)
}

// ErrConceptoNoEncontrado — concepto fuera del catálogo firmado.
func ErrConceptoNoEncontrado(codigo string) *ErrorInvariante {
	return errNomina("concepto no encontrado en el catálogo firmado: " + codigo)
}

// ErrTasaConcepto — no hay tasa vigente del concepto a la fecha.
func ErrTasaConcepto(concepto, fecha string) *ErrorInvariante {
	return errNomina(fmt.Sprintf("no existe tasa vigente del concepto %s a la fecha %s", concepto, fecha))
}

// ErrTrabajadorNoEncontrado — identificador inexistente.
func ErrTrabajadorNoEncontrado(codigo string) *ErrorInvariante {
	return errNomina("trabajador no encontrado: " + codigo)
}

// ---------------------------------------------------------------------------
// Motor de cálculo: devengos y retenciones con tasas del catálogo (RN-11)
// ---------------------------------------------------------------------------

// AplicarTasa — base (centavos) × tasa (pb) / 10000, redondeo half-up.
// 4200.00 CUP con 500 pb (5 %) → 210.00 CUP exactos.
func AplicarTasa(base, tasaBP int64) int64 {
	if base <= 0 || tasaBP <= 0 {
		return 0
	}
	return (base*tasaBP + PuntosBasicosPorUnidad/2) / PuntosBasicosPorUnidad
}

// FechaVigenciaNomina — fecha a la que se resuelven las tasas del período:
// el último día del mes (las tasas publicadas con vigencia dentro del mes
// rigen la nómina de ese mes; escenario 2 del feature).
func FechaVigenciaNomina(anio, mes int) string {
	ultimo := []int{0, 31, 28, 31, 30, 31, 30, 31, 31, 30, 31, 30, 31}[mes]
	if mes == 2 && (anio%4 == 0 && (anio%100 != 0 || anio%400 == 0)) {
		ultimo = 29
	}
	return fmt.Sprintf("%04d-%02d-%02d", anio, mes, ultimo)
}

// TotalNomina — cuadre del período: devengado = retenciones + neto (entero
// exacto; el redondeo ocurre una sola vez, en AplicarTasa).
func TotalNomina(devengado, retenciones int64) (int64, error) {
	if devengado < 0 || retenciones < 0 || retenciones > devengado {
		return 0, errNomina(fmt.Sprintf("retenciones (%s) mayores que el devengado (%s)",
			TextoDesdeCentavos(retenciones), TextoDesdeCentavos(devengado)))
	}
	return devengado - retenciones, nil
}

// ---------------------------------------------------------------------------
// Ley 149/2022: enmascaramiento por rol y principio de mínimo necesario
// ---------------------------------------------------------------------------

// EnmascararNombre — "Yoandra Pérez Reyes" → "Yoandra P. R." (iniciales de
// apellidos). Suficiente para verificar sin exponer la identidad completa.
func EnmascararNombre(nombre string) string {
	partes := strings.Fields(strings.TrimSpace(nombre))
	if len(partes) == 0 {
		return "—"
	}
	// el nombre de pila se conserva para identificar la fila
	var sb strings.Builder
	sb.WriteString(partes[0])
	for _, p := range partes[1:] {
		if p == "" {
			continue
		}
		sb.WriteString(" ")
		sb.WriteString(strings.ToUpper(p[:1]))
		sb.WriteString(".")
	}
	return sb.String()
}

// EnmascararCI — carne de identidad de 11 dígitos: conserva los 2 primeros
// y el último (departamento y dígito verificador), el resto queda oculto.
func EnmascararCI(ci string) string {
	d := strings.TrimSpace(ci)
	if len(d) < 4 {
		return strings.Repeat("*", len(d))
	}
	return d[:2] + strings.Repeat("*", len(d)-3) + d[len(d)-1:]
}
