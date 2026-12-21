// Informes NCIF: sumas y saldos, balance general y estado de resultados
// (informes.feature). Proyecciones CQRS-lite (ADR-009): todo se recalcula
// desde el libro; los estados verifican su cuadre interno antes de salir.
package servicios

import (
	"context"
	"fmt"

	"balanza/internal/nucleo/puertos"
)

// LineaInforme — partida de un estado financiero.
type LineaInforme struct {
	Cuenta  string `json:"cuenta"`
	Nombre  string `json:"nombre"`
	Importe int64  `json:"importe"` // centavos CUP
}

// InformeSumasYSaldos — balance de sumas y saldos con verificación de cuadre.
type InformeSumasYSaldos struct {
	Ejercicio  int                 `json:"ejercicio"`
	Desde      string              `json:"desde"`
	Hasta      string              `json:"hasta"`
	Filas      []puertos.FilaSaldo `json:"filas"`
	TotalDebe  int64               `json:"total_debe"`
	TotalHaber int64               `json:"total_haber"`
	Cuadra     bool                `json:"cuadra"`
}

// InformeBalance — balance general NCIF (A = P + Pt).
type InformeBalance struct {
	Ejercicio       int            `json:"ejercicio"`
	Hasta           string         `json:"hasta"`
	Activo          []LineaInforme `json:"activo"`
	Pasivo          []LineaInforme `json:"pasivo"`
	Patrimonio      []LineaInforme `json:"patrimonio"`
	TotalActivo     int64          `json:"total_activo"`
	TotalPasivo     int64          `json:"total_pasivo"`
	TotalPatrimonio int64          `json:"total_patrimonio"`
	Cuadra          bool           `json:"cuadra"`
}

// InformeResultados — estado de resultados NCIF por submayores.
type InformeResultados struct {
	Ejercicio     int            `json:"ejercicio"`
	Desde         string         `json:"desde"`
	Hasta         string         `json:"hasta"`
	Ingresos      []LineaInforme `json:"ingresos"`
	Gastos        []LineaInforme `json:"gastos"`
	TotalIngresos int64          `json:"total_ingresos"`
	TotalGastos   int64          `json:"total_gastos"`
	Utilidad      int64          `json:"utilidad"`
}

// Informes — servicio de lectura de estados financieros.
type Informes struct {
	almacen puertos.Almacen
}

// NuevosInformes — construye el servicio sobre el almacén.
func NuevosInformes(a puertos.Almacen) *Informes { return &Informes{almacen: a} }

// rangoDelEjercicio — desde/hasta por defecto: el año completo. El mayor es
// continuo entre ejercicios (arrastre implícito), así que "desde" vacío
// arranca desde el principio de los tiempos contables.
func rangoDelEjercicio(ctx context.Context, a puertos.Almacen, ejercicioID, desde, hasta string) (int, string, string, error) {
	ej, err := a.EjercicioPorID(ctx, ejercicioID)
	if err != nil {
		return 0, "", "", &ErrorNoEncontrado{Mensaje: "ejercicio no encontrado"}
	}
	if hasta == "" {
		hasta = itoaAnioMes(ej.Anio, 12, 31)
	}
	return ej.Anio, desde, hasta, nil
}

func itoaAnioMes(anio, mes, dia int) string {
	return fmt.Sprintf("%04d-%02d-%02d", anio, mes, dia)
}

// SumasYSaldos — balance de sumas y saldos del rango con verificación
// contable: Σ débitos = Σ créditos del período examinado.
func (s *Informes) SumasYSaldos(ctx context.Context, ejercicioID, desde, hasta string) (*InformeSumasYSaldos, error) {
	anio, desde, hasta, err := rangoDelEjercicio(ctx, s.almacen, ejercicioID, desde, hasta)
	if err != nil {
		return nil, err
	}
	filas, err := s.almacen.SaldosPorCuenta(ctx, desde, hasta, nil)
	if err != nil {
		return nil, err
	}
	inf := &InformeSumasYSaldos{Ejercicio: anio, Desde: desde, Hasta: hasta,
		Filas: []puertos.FilaSaldo{}}
	for _, f := range filas {
		inf.TotalDebe += f.Debe
		inf.TotalHaber += f.Haber
		if f.Debe == 0 && f.Haber == 0 && f.SaldoFinalD == 0 && f.SaldoFinalA == 0 {
			continue // cuentas sin movimiento en el rango no ensucian el listado
		}
		inf.Filas = append(inf.Filas, f)
	}
	inf.Cuadra = inf.TotalDebe == inf.TotalHaber && inf.TotalDebe > 0
	return inf, nil
}

// BalanceGeneral — estado de situación a la fecha (mayor continuo: las
// saldos iniciales del ejercicio ya traen el arrastre del anterior).
// La utilidad del ejercicio EN CURSO (resultados sin cancelar) se presenta
// dentro del patrimonio: A = P + Pt + utilidad en curso (NCIF).
func (s *Informes) BalanceGeneral(ctx context.Context, ejercicioID, hasta string) (*InformeBalance, error) {
	anio, _, hasta, err := rangoDelEjercicio(ctx, s.almacen, ejercicioID, "", hasta)
	if err != nil {
		return nil, err
	}
	filas, err := s.almacen.SaldosPorCuenta(ctx, "", hasta, []int{1, 2, 3, 4})
	if err != nil {
		return nil, err
	}
	inf := &InformeBalance{Ejercicio: anio, Hasta: hasta,
		Activo: []LineaInforme{}, Pasivo: []LineaInforme{}, Patrimonio: []LineaInforme{}}
	for _, f := range filas {
		var saldo int64
		switch f.Clase {
		case 1, 2: // activo; la dep. acumulada entra como deducción (negativa)
			saldo = f.SaldoFinalD - f.SaldoFinalA
		default: // patrimonio (3) y pasivo (4): naturaleza acreedora
			saldo = f.SaldoFinalA - f.SaldoFinalD
		}
		if saldo == 0 {
			continue
		}
		linea := LineaInforme{Cuenta: f.Cuenta, Nombre: f.Nombre, Importe: saldo}
		switch f.Clase {
		case 1, 2:
			inf.Activo = append(inf.Activo, linea)
			inf.TotalActivo += linea.Importe
		case 4:
			inf.Pasivo = append(inf.Pasivo, linea)
			inf.TotalPasivo += linea.Importe
		case 3:
			inf.Patrimonio = append(inf.Patrimonio, linea)
			inf.TotalPatrimonio += linea.Importe
		}
	}
	// Utilidad del ejercicio en curso (clases 5/6 desde el 1.º de enero):
	// todavía no pasó por la cancelación al 33100000.
	res, err := s.EstadoResultados(ctx, ejercicioID, itoaAnioMes(anio, 1, 1), hasta)
	if err == nil && res.Utilidad != 0 {
		inf.Patrimonio = append(inf.Patrimonio, LineaInforme{
			Cuenta: "33100000", Nombre: "Utilidad del ejercicio (en curso)", Importe: res.Utilidad})
		inf.TotalPatrimonio += res.Utilidad
	}
	inf.Cuadra = inf.TotalActivo == inf.TotalPasivo+inf.TotalPatrimonio
	return inf, nil
}

// EstadoResultados — ingresos contra gastos del rango con la utilidad.
func (s *Informes) EstadoResultados(ctx context.Context, ejercicioID, desde, hasta string) (*InformeResultados, error) {
	anio, desde, hasta, err := rangoDelEjercicio(ctx, s.almacen, ejercicioID, desde, hasta)
	if err != nil {
		return nil, err
	}
	filas, err := s.almacen.SaldosPorCuenta(ctx, desde, hasta, []int{5, 6})
	if err != nil {
		return nil, err
	}
	inf := &InformeResultados{Ejercicio: anio, Desde: desde, Hasta: hasta,
		Ingresos: []LineaInforme{}, Gastos: []LineaInforme{}}
	for _, f := range filas {
		switch f.Clase {
		case 5:
			saldo := f.SaldoFinalA - f.SaldoFinalD // ingreso neto (acreedor)
			if saldo > 0 {
				inf.Ingresos = append(inf.Ingresos, LineaInforme{Cuenta: f.Cuenta, Nombre: f.Nombre, Importe: saldo})
				inf.TotalIngresos += saldo
			}
		case 6:
			saldo := f.SaldoFinalD - f.SaldoFinalA // gasto neto (deudor)
			if saldo > 0 {
				inf.Gastos = append(inf.Gastos, LineaInforme{Cuenta: f.Cuenta, Nombre: f.Nombre, Importe: saldo})
				inf.TotalGastos += saldo
			}
		}
	}
	inf.Utilidad = inf.TotalIngresos - inf.TotalGastos
	return inf, nil
}
