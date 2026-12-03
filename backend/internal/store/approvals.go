package store

import (
	"context" // Cancelación de cada consulta.
	"fmt"     // Errores con contexto.
	"time"    // Instantes.

	"github.com/jackc/pgx/v5/pgtype" // Textos, enteros y fechas que pueden ser nulos.

	"uuid" // Ids.

	"github.com/bayalad7/umami/backend/internal/auth"
	"github.com/bayalad7/umami/backend/internal/identity"
	"github.com/bayalad7/umami/backend/internal/store/sqlcgen"
)

// Este archivo cumple auth.ApprovalRepository (migración 00009, CU-024): la tabla approvals tiene RLS por empresa y
// se usa con sqlc dentro de InCompany.

// Falla al compilar si *Store deja de cumplir la interfaz.
var _ auth.ApprovalRepository = (*Store)(nil)

// subjectParams convierte el objetivo opcional en las columnas de la consulta.
func subjectParams(s *auth.ApprovalSubject) (pgtype.Text, *uuid.UUID) {
	if s == nil {
		return pgtype.Text{}, nil
	}
	id := s.ID
	return pgtype.Text{String: s.Type, Valid: true}, &id
}

// amountParam convierte el importe opcional.
func amountParam(a *int64) pgtype.Int8 {
	if a == nil {
		return pgtype.Int8{}
	}
	return pgtype.Int8{Int64: *a, Valid: true}
}

// ts convierte un instante de Go en una fecha de PostgreSQL.
func ts(t time.Time) pgtype.Timestamptz { return pgtype.Timestamptz{Time: t, Valid: true} }

// CanDecideApprovals cumple auth.ApprovalRepository: el permiso DecideApprovals de identity, leído fresco.
func (s *Store) CanDecideApprovals(ctx context.Context, companyID, branchID, userID uuid.UUID) (bool, error) {
	acc, err := s.LoadAccess(ctx, companyID, userID)
	if err != nil {
		return false, err
	}
	return acc.Can(branchID, identity.PermDecideApprovals), nil
}

// CreateGrantedApproval cumple auth.ApprovalRepository.
func (s *Store) CreateGrantedApproval(ctx context.Context, n auth.NewApproval) (uuid.UUID, error) {
	var id uuid.UUID
	subjectType, subjectID := subjectParams(n.Subject)
	err := s.InCompany(ctx, n.CompanyID, func(q *sqlcgen.Queries) error {
		var err error
		id, err = q.CreateGrantedApproval(ctx, sqlcgen.CreateGrantedApprovalParams{CompanyID: n.CompanyID, BranchID: n.BranchID,
			Action: string(n.Action), SubjectType: subjectType, SubjectID: subjectID, AmountCents: amountParam(n.AmountCents),
			RequestedBy: n.RequestedBy, RequestedSessionID: n.SessionID, DecidedBy: &n.DecidedBy,
			Reason: pgtype.Text{String: n.Reason, Valid: n.Reason != ""}, TokenHash: pgtype.Text{String: n.TokenHash, Valid: true},
			TokenExpiresAt: ts(n.TokenExpiresAt), Now: ts(n.Now)})
		return err
	})
	if err != nil {
		return uuid.UUID{}, fmt.Errorf("store: no se pudo guardar la autorización: %w", err)
	}
	return id, nil
}

// ConsumeApproval cumple auth.ApprovalRepository.
func (s *Store) ConsumeApproval(ctx context.Context, u auth.ApprovalUse, tokenHash string, now time.Time) (uuid.UUID, bool, error) {
	var id uuid.UUID
	found := false
	subjectType, subjectID := subjectParams(u.Subject)
	err := s.InCompany(ctx, u.CompanyID, func(q *sqlcgen.Queries) error {
		var err error
		id, err = q.ConsumeApproval(ctx, sqlcgen.ConsumeApprovalParams{Now: ts(now), CompanyID: u.CompanyID, BranchID: u.BranchID,
			TokenHash: pgtype.Text{String: tokenHash, Valid: true}, SessionID: u.SessionID, Action: string(u.Action),
			SubjectType: subjectType, SubjectID: subjectID, AmountCents: amountParam(u.AmountCents)})
		found, err = foundOrErr(err, "usar la autorización")
		return err
	})
	return id, found, err
}

// ListApprovals cumple auth.ApprovalRepository.
func (s *Store) ListApprovals(ctx context.Context, companyID, branchID uuid.UUID, status string, now time.Time) ([]auth.Approval, error) {
	out := []auth.Approval{}
	err := s.InCompany(ctx, companyID, func(q *sqlcgen.Queries) error {
		rows, err := q.ListApprovals(ctx, sqlcgen.ListApprovalsParams{CompanyID: companyID, BranchID: branchID, Status: status, Now: ts(now)})
		if err != nil {
			return err
		}
		for _, r := range rows {
			a := auth.Approval{ID: r.ID, BranchID: r.BranchID, Action: auth.ApprovalAction(r.Action), Status: r.Status,
				RequestedBy: auth.PersonRef{ID: r.RequestedBy, Name: r.RequestedByName}, CreatedAt: r.CreatedAt.Time,
				ExpiresAt: timePtr(r.ExpiresAt), DecidedAt: timePtr(r.DecidedAt), UsedAt: timePtr(r.UsedAt)}
			if r.SubjectType.Valid && r.SubjectID != nil {
				a.Subject = &auth.ApprovalSubject{Type: r.SubjectType.String, ID: *r.SubjectID}
			}
			if r.AmountCents.Valid {
				v := r.AmountCents.Int64
				a.AmountCents = &v
			}
			if r.DecidedBy != nil {
				a.DecidedBy = &auth.PersonRef{ID: *r.DecidedBy, Name: r.DecidedByName.String}
			}
			if r.Reason.Valid {
				v := r.Reason.String
				a.Reason = &v
			}
			out = append(out, a)
		}
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("store: no se pudieron leer las autorizaciones: %w", err)
	}
	return out, nil
}
