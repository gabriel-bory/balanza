// Tasas de cambio oficiales (multimoneda.feature · RN-06).
// La tasa queda congelada en cada comprobante histórico: publicar una
// nueva no reescribe la historia (el mayor es de solo anexión).

package servicios

import (
	"context"
	"strings"

	"balanza/internal/nucleo/dominio"
	"balanza/internal/nucleo/puertos"
)

// TasaEntrada — publicación de una tasa oficial de divisa.
type TasaEntrada struct {
	Moneda     string `json:"moneda"`
	FechaDesde string `json:"fecha_desde"`
	Tasa       string `json:"tasa"`
	Fuente     string `json:"fuente"`
}

// Tasas — catálogo de tasas oficiales del MIPYME.
type Tasas struct {
	almacen puertos.Almacen
}

// NuevasTasas — construye el servicio sobre el almacén (hexágono).
func NuevasTasas(a puertos.Almacen) *Tasas {
	return &Tasas{almacen: a}
}

// Publicar valida y persiste una tasa vigente desde fecha_desde. Solo se
// cotizan divisas (USD | MLC): el CUP es la moneda de cuenta y no se cotiza.
func (s *Tasas) Publicar(ctx context.Context, e TasaEntrada, usuario string) (*dominio.TasaCambio, error) {
	u, err := s.almacen.UsuarioPorNombre(ctx, usuario)
	if err != nil {
		return nil, &ErrorNoEncontrado{Mensaje: "usuario no encontrado: " + usuario}
	}
	if u.SoloLectura() {
		return nil, ErrorPermisoAPI(u.Rol)
	}
	moneda := strings.ToUpper(strings.TrimSpace(e.Moneda))
	if moneda != string(dominio.USD) && moneda != string(dominio.MLC) {
		return nil, &ErrorPeticion{Mensaje: "la tasa se publica solo para divisas (USD | MLC): el CUP no se cotiza"}
	}
	fecha := strings.TrimSpace(e.FechaDesde)
	if !fechaValida(fecha) {
		return nil, &ErrorPeticion{Mensaje: "fecha_desde inválida (use AAAA-MM-DD): " + e.FechaDesde}
	}
	centavos, err := dominio.CentavosDesdeTexto(strings.TrimSpace(e.Tasa))
	if err != nil || centavos <= 0 {
		return nil, &ErrorPeticion{Mensaje: `tasa inválida: use un número mayor que cero, p. ej. "940.00"`}
	}
	fuente := strings.TrimSpace(e.Fuente)
	if fuente == "" {
		return nil, &ErrorPeticion{Mensaje: "indique la fuente de la tasa (p. ej. CADECA oficial)"}
	}
	t := dominio.TasaCambio{
		ID: dominio.NuevoUUID(), Moneda: dominio.Moneda(moneda), FechaDesde: fecha,
		Tasa: centavos, Fuente: fuente, Ambito: "oficial",
	}
	if err := s.almacen.Tx(ctx, func(tx puertos.AlmacenTx) error {
		return tx.InsertarTasa(ctx, t)
	}); err != nil {
		return nil, err
	}
	return &t, nil
}
