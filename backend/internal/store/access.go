package store

import (
	"context" // Cancelación de la consulta.
	"fmt"     // Errores con contexto.

	"uuid" // Ids.

	"github.com/bayalad7/umami/backend/internal/identity"
	"github.com/bayalad7/umami/backend/internal/store/sqlcgen"
)

// LoadAccess arma lo que una persona puede hacer en una empresa (identity.Access), leyendo sus asignaciones con sus
// roles activos dentro de InCompany (RLS). Es lo que usa el middleware de permisos de httpapi en cada petición: los
// permisos se leen frescos, así que quitar un rol surte efecto en la siguiente petición (ADR-0026 §1).
//
// Las asignaciones archivadas y las de una persona archivada en todo Umami llegan marcadas como archivadas y
// NewAccess las descarta.
func (s *Store) LoadAccess(ctx context.Context, companyID, userID uuid.UUID) (identity.Access, error) {
	var memberships []identity.Membership
	err := s.InCompany(ctx, companyID, func(q *sqlcgen.Queries) error {
		rows, err := q.ListUserMemberships(ctx, sqlcgen.ListUserMembershipsParams{CompanyID: companyID, UserID: userID})
		if err != nil {
			return err
		}
		for _, row := range rows {
			m := identity.Membership{CompanyID: row.CompanyID, BranchID: row.BranchID, CanTakeOrders: row.CanTakeOrders, Archived: row.Archived}
			for _, r := range row.Roles {
				role, err := identity.ParseRole(r)
				if err != nil {
					return err // Un rol que Go no conoce: el CHECK de la base y AllRoles divergieron.
				}
				m.Roles = append(m.Roles, role)
			}
			memberships = append(memberships, m)
		}
		return nil
	})
	if err != nil {
		return identity.Access{}, fmt.Errorf("store: no se pudieron leer los permisos de la persona: %w", err)
	}
	return identity.NewAccess(memberships), nil
}
