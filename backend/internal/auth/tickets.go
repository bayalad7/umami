package auth

import (
	"context" // Cancelación.
	"errors"  // Un error con nombre.
	"time"    // Cuánto dura un boleto.

	"uuid" // Ids.
)

// Los boletos del WebSocket (ADR-0026 §12, sesión 1.5.1): un navegador no puede mandar Authorization al abrir un WebSocket, y
// un token en la dirección podría quedar en el registro de un proxy. Por eso se pide antes un boleto, que dura segundos y
// sirve una vez.

// PrefixTicket es el prefijo de un boleto.
const PrefixTicket = "umt_"

// TicketTTL es lo que dura un boleto sin usarse.
const TicketTTL = 30 * time.Second

// TicketOwner dice de quién es un boleto: de una sesión del personal o del enlace de un pedido. Uno de los dos es nil.
type TicketOwner struct {
	SessionID *uuid.UUID
	Order     *TicketOrder
}

// TicketOrder es el pedido que sigue un cliente, con su empresa y su sucursal.
type TicketOrder struct {
	CompanyID, BranchID, OrderID uuid.UUID
}

// TicketRepository es lo que los boletos necesitan de la base (*store.Store lo cumple).
type TicketRepository interface {
	// IssueTicket guarda la huella de un boleto para owner, y de paso borra los vencidos.
	IssueTicket(ctx context.Context, tokenHash string, owner TicketOwner, now, expiresAt time.Time) error
	// UseTicket gasta un boleto vigente y dice de quién es; false si no existe, ya se usó o venció.
	UseTicket(ctx context.Context, tokenHash string, now time.Time) (TicketOwner, bool, error)
	// SessionByID es la sesión de una conexión abierta, abierta o no; false si no existe.
	SessionByID(ctx context.Context, id uuid.UUID) (StoredSession, bool, error)
}

// Ticket es un boleto recién emitido: el texto, que se entrega una sola vez, y hasta cuándo sirve.
type Ticket struct {
	Token     string
	ExpiresAt time.Time
}

// ErrSessionEnded: la sesión de una conexión ya no sirve. Viene junto con el motivo.
var ErrSessionEnded = errors.New("auth: la sesión ya terminó")

// TicketService emite y gasta los boletos, y revisa que la sesión de una conexión abierta siga sirviendo.
type TicketService struct {
	repo TicketRepository
	now  func() time.Time
}

// NewTicketService crea el servicio. now es el reloj (time.Now fuera de las pruebas).
func NewTicketService(repo TicketRepository, now func() time.Time) *TicketService {
	return &TicketService{repo: repo, now: now}
}

// Issue emite un boleto para owner. Quien llama ya comprobó que es suyo: que la sesión es la de la petición, o que el enlace
// del pedido está vigente.
func (s *TicketService) Issue(ctx context.Context, owner TicketOwner) (Ticket, error) {
	token, hash := NewToken(PrefixTicket)
	now := s.now()
	expires := now.Add(TicketTTL)
	if err := s.repo.IssueTicket(ctx, hash, owner, now, expires); err != nil {
		return Ticket{}, err
	}
	return Ticket{Token: token, ExpiresAt: expires}, nil
}

// Use gasta un boleto y dice de quién es. Mal escrito, inventado, usado o vencido es ErrUnauthenticated: no se dice cuál.
func (s *TicketService) Use(ctx context.Context, token string) (TicketOwner, error) {
	if !WellFormed(PrefixTicket, token) {
		return TicketOwner{}, ErrUnauthenticated
	}
	owner, found, err := s.repo.UseTicket(ctx, HashToken(token), s.now())
	if err != nil {
		return TicketOwner{}, err
	}
	if !found {
		return TicketOwner{}, ErrUnauthenticated
	}
	return owner, nil
}

// CheckSession dice de quién es la sesión de una conexión abierta, o ErrSessionEnded con el motivo si ya no sirve.
//
// No registra uso, a diferencia de Authenticate: una pantalla que solo recibe avisos no es una persona usándola, y una
// tablet olvidada tiene que vencer igual (ADR-0034).
func (s *TicketService) CheckSession(ctx context.Context, id uuid.UUID) (Principal, RevokeReason, error) {
	stored, found, err := s.repo.SessionByID(ctx, id)
	if err != nil {
		return Principal{}, "", err
	}
	switch {
	case found && stored.usable(s.now()):
		return stored.principal(), "", nil
	case stored.RevokedAt != nil:
		return Principal{}, stored.RevokedReason, ErrSessionEnded
	case stored.DeviceArchived:
		return Principal{}, ReasonDeviceRevoked, ErrSessionEnded
	case stored.UserArchived:
		return Principal{}, ReasonAccessRemoved, ErrSessionEnded
	default:
		return Principal{}, "", ErrSessionEnded // Venció: nadie la cerró, así que no hay motivo.
	}
}
