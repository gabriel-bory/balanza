// Sincronización store-and-forward (sincronizacion.feature · ADR-005).
// Cada unidad opera sin red y exporta paquetes firmados con Ed25519 que se
// importan después (USB, correo diferido). La consolidación de divisas usa
// SIEMPRE la tasa oficial del servidor que importa: la divergencia queda
// como nota de diferencia auditable, nunca como duplicado contable.

package servicios

import (
	"context"
	"crypto/ed25519"
	"encoding/hex"
	"fmt"
	"strings"
	"time"

	"balanza/internal/nucleo/dominio"
	"balanza/internal/nucleo/puertos"
)

// ---------------------------------------------------------------------------
// Tipos del paquete (viajan como JSON por USB / correo diferido)
// ---------------------------------------------------------------------------

// ComprobanteSync — comprobante que viaja dentro del paquete. La tasa es la
// DECLARADA por la unidad de origen: el servidor que importa la contrasta
// con la oficial vigente y consolida con la suya.
type ComprobanteSync struct {
	ID          string                      `json:"id"` // UUID de la unidad de origen (viaja: trazabilidad)
	Tipo        string                      `json:"tipo"`
	Fecha       string                      `json:"fecha"`
	Descripcion string                      `json:"descripcion"`
	Moneda      string                      `json:"moneda"`
	Tasa        int64                       `json:"tasa"` // centavos CUP por 1 unidad de divisa
	Movimientos []dominio.MovimientoEntrada `json:"movimientos"`
}

// PaqueteSync — sobre firmado Ed25519 sobre la serialización canónica.
type PaqueteSync struct {
	UUID         string            `json:"uuid"`
	Emisor       string            `json:"emisor"`
	Fecha        string            `json:"fecha"`
	Comprobantes []ComprobanteSync `json:"comprobantes"`
	Firma        string            `json:"firma"` // hex Ed25519
}

// ResultadoSync — resumen de la importación para la SPA.
type ResultadoSync struct {
	UUID            string                   `json:"uuid"`
	Aplicados       int                      `json:"aplicados"`
	Omitidos        int                      `json:"omitidos"`
	Idempotente     bool                     `json:"idempotente"`
	NotasDiferencia []puertos.NotaDiferencia `json:"notas_diferencia"`
}

// ---------------------------------------------------------------------------
// Servicio
// ---------------------------------------------------------------------------

// Sync — importación y exportación de paquetes firmados.
type Sync struct {
	almacen  puertos.Almacen
	registro *Registro
	privada  ed25519.PrivateKey
}

// NuevoSync — la clave Ed25519 persistente de la unidad firma y verifica.
func NuevoSync(a puertos.Almacen, reg *Registro, privada ed25519.PrivateKey) *Sync {
	return &Sync{almacen: a, registro: reg, privada: privada}
}

// canonico — serialización estable de todo lo que viaja: lo que se firma
// y verifica es exactamente lo que se aplica (SYNC-FIRMA).
func canonico(p *PaqueteSync) string {
	var b strings.Builder
	b.WriteString(p.UUID)
	b.WriteByte('|')
	b.WriteString(p.Emisor)
	b.WriteByte('|')
	b.WriteString(p.Fecha)
	for i := range p.Comprobantes {
		c := &p.Comprobantes[i]
		b.WriteString("§c")
		b.WriteString(c.ID)
		b.WriteByte('|')
		b.WriteString(c.Tipo)
		b.WriteByte('|')
		b.WriteString(c.Fecha)
		b.WriteByte('|')
		b.WriteString(c.Descripcion)
		b.WriteByte('|')
		b.WriteString(c.Moneda)
		b.WriteByte('|')
		fmt.Fprintf(&b, "%d", c.Tasa)
		for j := range c.Movimientos {
			m := &c.Movimientos[j]
			b.WriteString("§m")
			b.WriteString(m.Cuenta)
			b.WriteByte('|')
			b.WriteString(m.Tercero)
			b.WriteByte('|')
			b.WriteString(m.Centro)
			b.WriteByte('|')
			b.WriteString(m.Moneda)
			b.WriteByte('|')
			b.WriteString(m.Debito)
			b.WriteByte('|')
			b.WriteString(m.Credito)
		}
	}
	return b.String()
}

func (s *Sync) firmar(p *PaqueteSync) string {
	return hex.EncodeToString(ed25519.Sign(s.privada, []byte(canonico(p))))
}

func (s *Sync) verificar(p *PaqueteSync) bool {
	firma, err := hex.DecodeString(p.Firma)
	if err != nil || len(firma) != ed25519.SignatureSize {
		return false
	}
	pub, ok := s.privada.Public().(ed25519.PublicKey)
	if !ok {
		return false
	}
	return ed25519.Verify(pub, []byte(canonico(p)), firma)
}

// ---------------------------------------------------------------------------
// Demostración (GET /v1/sync/demo)
// ---------------------------------------------------------------------------

// DemoPaquete — paquete firmado como si viniera de la «Sucursal Matanzas»:
// una venta en CUP y una compra en USD con tasa divergente (910 vs 940
// oficial) para ejercitar la nota de diferencia en la demo.
func (s *Sync) DemoPaquete(ctx context.Context) (*PaqueteSync, error) {
	p := &PaqueteSync{
		UUID: dominio.NuevoUUID(), Emisor: "Sucursal Matanzas", Fecha: "2026-12-22",
		Comprobantes: []ComprobanteSync{
			{
				ID: dominio.NuevoUUID(), Tipo: string(dominio.TOperaciones), Fecha: "2026-12-20",
				Descripcion: "Venta del día · sucursal Matanzas",
				Moneda:      string(dominio.CUP), Tasa: 100,
				Movimientos: []dominio.MovimientoEntrada{
					{Cuenta: "11100000", Moneda: string(dominio.CUP), Debito: "500.00"},
					{Cuenta: "51100000", Moneda: string(dominio.CUP), Credito: "500.00"},
				},
			},
			{
				ID: dominio.NuevoUUID(), Tipo: string(dominio.TOperaciones), Fecha: "2026-12-21",
				Descripcion: "Compra de insumos · sucursal Matanzas",
				Moneda:      "USD", Tasa: 91000, // la sucursal declara 910.00; la oficial es 940.00
				Movimientos: []dominio.MovimientoEntrada{
					{Cuenta: "12200000", Moneda: "USD", Debito: "60.00"},
					{Cuenta: "41200000", Tercero: "P-0031", Moneda: "USD", Credito: "60.00"},
				},
			},
		},
	}
	p.Firma = s.firmar(p)
	return p, nil
}

// ---------------------------------------------------------------------------
// Importación (POST /v1/sync/paquetes)
// ---------------------------------------------------------------------------

// ImportarPaquete verifica la firma, aplica los comprobantes con el correlativo
// local y las INV completas, y registra las notas de diferencia por tasa
// divergente. El mismo paquete entregado dos veces no duplica nada: se
// reconoce por UUID (idempotencia) y por comprobante (omitidos).
func (s *Sync) ImportarPaquete(ctx context.Context, p PaqueteSync, usuario string) (*ResultadoSync, error) {
	if strings.TrimSpace(p.UUID) == "" {
		return nil, &ErrorSync{Mensaje: "SYNC-FORMATO: paquete sin UUID"}
	}
	// La firma se verifica ANTES de todo: un paquete modificado en tránsito
	// se rechaza íntegro, sin tocar la base.
	if !s.verificar(&p) {
		return nil, &ErrorSync{Mensaje: "SYNC-FIRMA: la firma Ed25519 no verifica (paquete modificado o clave incorrecta)"}
	}
	u, err := s.almacen.UsuarioPorNombre(ctx, usuario)
	if err != nil {
		return nil, &ErrorNoEncontrado{Mensaje: "usuario no encontrado: " + usuario}
	}
	if u.SoloLectura() {
		return nil, ErrorPermisoAPI(u.Rol)
	}
	// Preparación fuera de la transacción: INV completas por comprobante
	// (cuadre, cuentas imputables, período abierto, tasa vigente) y detección
	// de divergencia contra la tasa oficial.
	type preparado struct {
		cs ComprobanteSync
		cb *dominio.Comprobante
	}
	lista := make([]preparado, 0, len(p.Comprobantes))
	notas := make([]puertos.NotaDiferencia, 0)
	for i := range p.Comprobantes {
		cs := p.Comprobantes[i]
		cb, err := s.registro.PrepararParaServicio(ctx, ComprobanteEntrada{
			Tipo: cs.Tipo, Fecha: cs.Fecha, Descripcion: cs.Descripcion, Moneda: cs.Moneda,
			Usuario: usuario, Movimientos: cs.Movimientos,
		})
		if err != nil {
			return nil, err // rechazado íntegro: nada se aplica
		}
		cb.ID = cs.ID // el ID de origen viaja entre unidades
		for i := range cb.Movimientos {
			cb.Movimientos[i].ComprobanteID = cs.ID // FK coherente con el nuevo ID
		}
		lista = append(lista, preparado{cs: cs, cb: cb})
		if cs.Moneda != "" && cs.Moneda != string(dominio.CUP) && cs.Tasa > 0 {
			if oficial, err := s.almacen.TasaVigente(ctx, cs.Moneda, cs.Fecha); err == nil && oficial.Tasa != cs.Tasa {
				var deb, cred int64
				for _, m := range cs.Movimientos {
					if m.Moneda != cs.Moneda && m.Moneda != "" {
						continue
					}
					if v, err := dominio.CentavosDesdeTexto(m.Debito); err == nil {
						deb += v
					}
					if v, err := dominio.CentavosDesdeTexto(m.Credito); err == nil {
						cred += v
					}
				}
				total := deb // el comprobante cuadra: una sola cara basta
				if total == 0 {
					total = cred
				}
				notas = append(notas, puertos.NotaDiferencia{
					ID: dominio.NuevoUUID(), PaqueteUUID: p.UUID, ComprobanteRef: cs.ID, Moneda: cs.Moneda,
					TasaPaquete: cs.Tasa, TasaServidor: oficial.Tasa,
					DeltaCUP: (oficial.Tasa - cs.Tasa) * total / 100,
					CreadoEn: ahora(),
				})
			}
		}
	}
	res := &ResultadoSync{UUID: p.UUID, NotasDiferencia: notas}
	if err := s.almacen.Tx(ctx, func(tx puertos.AlmacenTx) error {
		ya, err := tx.PaqueteYaImportado(ctx, p.UUID)
		if err != nil {
			return err
		}
		if ya { // entrega duplicada: idempotente, sin cambios
			res.Idempotente = true
			return nil
		}
		for _, pr := range lista {
			existe, err := tx.ComprobanteExiste(ctx, pr.cs.ID)
			if err != nil {
				return err
			}
			if existe {
				res.Omitidos++
				continue
			}
			if err := s.registro.RegistrarEnTx(ctx, tx, pr.cb); err != nil {
				return err
			}
			res.Aplicados++
		}
		for _, n := range notas {
			if err := tx.InsertarNotaDiferencia(ctx, n); err != nil {
				return err
			}
		}
		return tx.RegistrarPaqueteImportado(ctx, p.UUID)
	}); err != nil {
		return nil, err
	}
	if res.NotasDiferencia == nil {
		res.NotasDiferencia = []puertos.NotaDiferencia{}
	}
	return res, nil
}

// ---------------------------------------------------------------------------
// Exportación (GET /v1/sync/exportar)
// ---------------------------------------------------------------------------

// ExportarPaquete — comprobantes registrados desde una fecha, con la tasa
// congelada de cada comprobante y la firma Ed25519 de la unidad.
func (s *Sync) ExportarPaquete(ctx context.Context, desde, emisor string) (*PaqueteSync, error) {
	desde = strings.TrimSpace(desde)
	if len(desde) != 10 {
		return nil, &ErrorPeticion{Mensaje: "indique la fecha desde (AAAA-MM-DD)"}
	}
	if _, err := time.Parse("2006-01-02", desde); err != nil {
		return nil, &ErrorPeticion{Mensaje: "fecha desde inválida: " + desde}
	}
	emisor = strings.TrimSpace(emisor)
	if emisor == "" {
		emisor = "Unidad principal"
	}
	cbs, err := s.almacen.Comprobantes(ctx, puertos.FiltroComprobantes{
		Desde: desde, Estado: string(dominio.ERegistrado),
	})
	if err != nil {
		return nil, err
	}
	p := &PaqueteSync{
		UUID: dominio.NuevoUUID(), Emisor: emisor, Fecha: ahora()[:10],
		Comprobantes: make([]ComprobanteSync, 0, len(cbs)),
	}
	for _, cb := range cbs {
		cs := ComprobanteSync{
			ID: cb.ID, Tipo: string(cb.Tipo), Fecha: cb.Fecha, Descripcion: cb.Descripcion,
			Moneda: string(cb.Moneda), Movimientos: make([]dominio.MovimientoEntrada, 0, len(cb.Movimientos)),
		}
		if len(cb.Movimientos) > 0 {
			cs.Tasa = cb.Movimientos[0].Tasa // tasa congelada en el registro
		}
		for _, m := range cb.Movimientos {
			cs.Movimientos = append(cs.Movimientos, dominio.MovimientoEntrada{
				Cuenta: m.Cuenta, Tercero: m.Tercero, Centro: m.Centro, Moneda: string(m.Moneda),
				Debito: dominio.TextoDesdeCentavos(m.Debito), Credito: dominio.TextoDesdeCentavos(m.Credito),
			})
		}
		p.Comprobantes = append(p.Comprobantes, cs)
	}
	p.Firma = s.firmar(p)
	return p, nil
}

// AlterarFirma — para la demostración: la misma carga útil con un byte de
// firma invertido. La verificación debe fallar (y falla).
func (s *Sync) AlterarFirma(p *PaqueteSync) *PaqueteSync {
	copia := *p
	firma, err := hex.DecodeString(p.Firma)
	if err != nil || len(firma) == 0 {
		copia.Firma = "00"
		return &copia
	}
	firma[0] ^= 0xFF
	copia.Firma = hex.EncodeToString(firma)
	return &copia
}
