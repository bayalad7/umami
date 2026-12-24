package store

import (
	"context" // Cancelación de cada consulta.
	"errors"  // errors.Is: los errores del dominio pasan sin envolver.
	"fmt"     // Errores con contexto.

	"github.com/jackc/pgx/v5"        // pgx.Tx dentro de la transacción de la empresa.
	"github.com/jackc/pgx/v5/pgtype" // El correo de la cuenta nueva (texto que puede ser nulo).

	"uuid" // Ids.

	"github.com/bayalad7/umami/backend/internal/auth"
	"github.com/bayalad7/umami/backend/internal/store/sqlcgen"
)

// Este archivo cumple auth.InvitationRepository (migración 00012, CU-040). Encontrar la empresa de una invitación por la
// huella de su token es lo único que pasa antes de saber la empresa: va por la función auth.invitation_company, a mano
// con pgx como en auth.go. Lo demás va con sqlc dentro de InCompany, con RLS por empresa.

// Falla al compilar si *Store deja de cumplir la interfaz.
var _ auth.InvitationRepository = (*Store)(nil)

// CreateInvitation cumple auth.InvitationRepository: reemplaza las pendientes al mismo correo en la sucursal y guarda la
// nueva, en UNA transacción (si guardar falla, las anteriores siguen sirviendo). Antes toma el candado de ese correo en
// esa sucursal: de dos a la vez, la segunda espera a la primera, la ve y la reemplaza.
func (s *Store) CreateInvitation(ctx context.Context, n auth.NewInvitation) (uuid.UUID, error) {
	var id uuid.UUID
	err := s.inCompanyTx(ctx, n.CompanyID, func(_ pgx.Tx, q *sqlcgen.Queries) error {
		if err := q.LockInvitationsTo(ctx, sqlcgen.LockInvitationsToParams{BranchID: n.BranchID, Email: n.Email}); err != nil {
			return err
		}
		if _, err := q.SupersedeInvitations(ctx, sqlcgen.SupersedeInvitationsParams{Now: ts(n.Now), CompanyID: n.CompanyID,
			BranchID: n.BranchID, Email: n.Email}); err != nil {
			return err
		}
		var err error
		id, err = q.CreateInvitation(ctx, sqlcgen.CreateInvitationParams{CompanyID: n.CompanyID, BranchID: n.BranchID,
			Email: n.Email, Name: n.Name, Roles: n.Roles, CanTakeOrders: n.CanTakeOrders, TokenHash: n.TokenHash,
			InvitedBy: n.InvitedBy, ExpiresAt: ts(n.ExpiresAt), CreatedAt: ts(n.Now)})
		return err
	})
	if err != nil {
		return uuid.UUID{}, fmt.Errorf("store: no se pudo guardar la invitación: %w", err)
	}
	return id, nil
}

// InvitationByToken cumple auth.InvitationRepository.
//
// Cómo funciona: auth.invitation_company devuelve la empresa de la huella (nula si no hay ninguna); con ella se declara
// la empresa y se lee la invitación con RLS, junto con los nombres de la empresa, la sucursal y quien invitó.
func (s *Store) InvitationByToken(ctx context.Context, tokenHash string) (auth.StoredInvitation, bool, error) {
	var companyID *uuid.UUID // Puntero: la función devuelve NULL si no hay invitación con esa huella.
	if err := s.pool.QueryRow(ctx, `SELECT auth.invitation_company($1)`, tokenHash).Scan(&companyID); err != nil {
		return auth.StoredInvitation{}, false, fmt.Errorf("store: no se pudo buscar la invitación: %w", err)
	}
	if companyID == nil {
		return auth.StoredInvitation{}, false, nil
	}
	var inv auth.StoredInvitation
	found := false
	err := s.InCompany(ctx, *companyID, func(q *sqlcgen.Queries) error {
		r, err := q.GetInvitationByToken(ctx, sqlcgen.GetInvitationByTokenParams{CompanyID: *companyID, TokenHash: tokenHash})
		if found, err = foundOrErr(err, "leer la invitación"); err != nil || !found {
			return err
		}
		inv = auth.StoredInvitation{ID: r.ID, CompanyID: r.CompanyID, CompanyName: r.CompanyName, CompanyArchived: r.CompanyArchived,
			BranchID: r.BranchID, BranchName: r.BranchName, BranchArchived: r.BranchArchived, Email: r.Email, Name: r.Name,
			Roles: r.Roles, CanTakeOrders: r.CanTakeOrders, InvitedBy: r.InvitedBy, InvitedByName: r.InvitedByName,
			ExpiresAt: r.ExpiresAt.Time, AcceptedAt: timePtr(r.AcceptedAt), SupersededAt: timePtr(r.SupersededAt)}
		return nil
	})
	return inv, found, err
}

// AcceptInvitation cumple auth.InvitationRepository: todo en UNA transacción de la empresa de la invitación.
//
// Cómo funciona, en orden:
//  1. Si la persona no tenía cuenta, la crea con el correo de la invitación y le pone su contraseña (auth.set_password,
//     dentro de la misma transacción). Un correo que ya existe choca con users_email_key: ErrEmailInUse.
//  2. Marca la invitación aceptada (AcceptInvitation solo toma la fila si sigue pendiente): si otra aceptación ganó,
//     ErrInvitationNotFound y se deshace también la cuenta del paso 1.
//  3. Crea o reactiva la asignación en la sucursal y deja sus roles exactamente como los de la invitación.
//
// Por qué la cuenta va antes de marcar la invitación: accepted_by apunta a users, y la llave foránea se revisa en cada
// sentencia; con la persona ya creada, el UPDATE la encuentra.
func (s *Store) AcceptInvitation(ctx context.Context, a auth.InvitationAcceptance) error {
	inv := a.Invitation // ts (approvals.go) convierte cada instante de Go en la fecha que espera sqlc.
	err := s.inCompanyTx(ctx, inv.CompanyID, func(tx pgx.Tx, q *sqlcgen.Queries) error {
		if a.NewUser != nil {
			err := q.CreateUser(ctx, sqlcgen.CreateUserParams{ID: a.UserID, Name: a.NewUser.Name,
				Email: pgtype.Text{String: a.NewUser.Email, Valid: true}})
			if code, constraint := pgError(err); code == "23505" && constraint == "users_email_key" {
				return auth.ErrEmailInUse
			}
			if err != nil {
				return err
			}
			if _, err := tx.Exec(ctx, `SELECT auth.set_password($1, $2, $3)`, a.UserID, a.NewUser.PasswordHash, a.Now); err != nil {
				return err
			}
		}
		n, err := q.AcceptInvitation(ctx, sqlcgen.AcceptInvitationParams{Now: ts(a.Now), UserID: &a.UserID,
			CompanyID: inv.CompanyID, ID: inv.ID})
		if err != nil {
			return err
		}
		if n == 0 {
			return auth.ErrInvitationNotFound
		}
		membershipID, err := q.UpsertInvitedMembership(ctx, sqlcgen.UpsertInvitedMembershipParams{CompanyID: inv.CompanyID,
			BranchID: inv.BranchID, UserID: a.UserID, CanTakeOrders: inv.CanTakeOrders, CreatedBy: &inv.InvitedBy})
		if err != nil {
			return err
		}
		if _, err := q.ArchiveRolesExcept(ctx, sqlcgen.ArchiveRolesExceptParams{CompanyID: inv.CompanyID,
			MembershipID: membershipID, Keep: inv.Roles}); err != nil {
			return err
		}
		for _, role := range inv.Roles {
			if err := q.GrantRole(ctx, sqlcgen.GrantRoleParams{CompanyID: inv.CompanyID, BranchID: inv.BranchID,
				MembershipID: membershipID, Role: role, CreatedBy: &inv.InvitedBy}); err != nil {
				return err
			}
		}
		return nil
	})
	switch {
	case err == nil:
		return nil
	// Los errores del dominio se devuelven tal cual (con %w se podrían envolver, pero así el mensaje no se repite).
	case errors.Is(err, auth.ErrEmailInUse), errors.Is(err, auth.ErrInvitationNotFound):
		return err
	default:
		return fmt.Errorf("store: no se pudo aceptar la invitación: %w", err)
	}
}
