package store

import (
	"context" // Cancelación.
	"fmt"     // Mensajes con contexto.
	"time"    // La vigencia.

	"uuid" // Ids.

	"github.com/bayalad7/umami/backend/internal/auth"
)

// Falla al compilar si *Store deja de cumplir la interfaz.
var _ auth.TicketRepository = (*Store)(nil)

// IssueTicket cumple auth.TicketRepository (función auth.issue_realtime_ticket, migración 00019).
func (s *Store) IssueTicket(ctx context.Context, tokenHash string, owner auth.TicketOwner, now, expiresAt time.Time) error {
	var order *uuid.UUID
	if owner.Order != nil {
		order = &owner.Order.OrderID // La empresa y la sucursal salen del pedido al usarlo.
	}
	if _, err := s.pool.Exec(ctx, `SELECT auth.issue_realtime_ticket($1, $2, $3, $4, $5)`, tokenHash, owner.SessionID, order, now, expiresAt); err != nil {
		return fmt.Errorf("store: no se pudo guardar el boleto: %w", err)
	}
	return nil
}

// UseTicket cumple auth.TicketRepository: el boleto se borra al usarlo, así que de dos usos a la vez solo uno lo encuentra.
func (s *Store) UseTicket(ctx context.Context, tokenHash string, now time.Time) (auth.TicketOwner, bool, error) {
	var session, company, branch, order *uuid.UUID // Punteros: la mitad de las columnas viene nula.
	err := s.pool.QueryRow(ctx, `SELECT session_id, company_id, branch_id, order_id FROM auth.use_realtime_ticket($1, $2)`, tokenHash, now).
		Scan(&session, &company, &branch, &order)
	if found, err := foundOrErr(err, "usar el boleto"); err != nil || !found {
		return auth.TicketOwner{}, false, err
	}
	if session != nil {
		return auth.TicketOwner{SessionID: session}, true, nil
	}
	return auth.TicketOwner{Order: &auth.TicketOrder{CompanyID: *company, BranchID: *branch, OrderID: *order}}, true, nil
}

// SessionByID cumple auth.TicketRepository: la misma sesión que SessionByToken, buscada por su id, y por qué se cerró.
func (s *Store) SessionByID(ctx context.Context, id uuid.UUID) (auth.StoredSession, bool, error) {
	return s.session(ctx, "revoked_reason FROM auth.session_by_id($1)", id)
}
