package store_test

import (
	"errors"  // errors.Is con los errores de auth.
	"testing" // Pruebas de Go.
	"time"    // Instantes de las invitaciones.

	"github.com/jackc/pgx/v5/pgtype" // Fechas y el correo para sqlc.
	"uuid"

	"github.com/bayalad7/umami/backend/internal/auth"
	"github.com/bayalad7/umami/backend/internal/store"
	"github.com/bayalad7/umami/backend/internal/store/sqlcgen"
	"github.com/bayalad7/umami/backend/internal/store/storetest"
)

// newInviter crea en la empresa del tenant a una administradora que invita (invited_by apunta a users).
func newInviter(t *testing.T, st *store.Store, tn tenant) uuid.UUID {
	t.Helper()
	ctx := t.Context()
	id := uuid.NewV7()
	err := st.InCompany(ctx, tn.company.ID, func(q *sqlcgen.Queries) error {
		if err := q.CreateUser(ctx, sqlcgen.CreateUserParams{ID: id, Name: "Administradora"}); err != nil {
			return err
		}
		_, err := q.CreateMembership(ctx, sqlcgen.CreateMembershipParams{CompanyID: tn.company.ID, BranchID: tn.branch.ID, UserID: id})
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	return id
}

// newInvitation guarda una invitación pendiente en la sucursal del tenant y devuelve su id y la huella de su token.
func newInvitation(t *testing.T, st *store.Store, tn tenant, inviter uuid.UUID, email string, now time.Time) (uuid.UUID, string) {
	t.Helper()
	_, hash := auth.NewToken(auth.PrefixInvitation)
	id, err := st.CreateInvitation(t.Context(), auth.NewInvitation{CompanyID: tn.company.ID, BranchID: tn.branch.ID, Email: email,
		Name: "Persona invitada", Roles: []string{"CAJ"}, TokenHash: hash, InvitedBy: inviter, ExpiresAt: now.Add(7 * 24 * time.Hour), Now: now})
	if err != nil {
		t.Fatal(err)
	}
	return id, hash
}

// TestInvitationsAreSeparatedByCompany comprueba que una invitación de la empresa A no se ve ni se toca declarando la
// empresa B (ADR-0011): ni leerla por su huella, ni aceptarla, ni reemplazarla, ni contarla. La única puerta sin
// empresa, auth.invitation_company, solo devuelve la empresa.
func TestInvitationsAreSeparatedByCompany(t *testing.T) {
	db := storetest.New(t)
	ctx := t.Context()
	a, b := newTenant(t, db.Store, "Empresa A", "AAA"), newTenant(t, db.Store, "Empresa B", "BBB")
	inviter := newInviter(t, db.Store, a)
	now := time.Now().UTC().Truncate(time.Second)
	id, hash := newInvitation(t, db.Store, a, inviter, "nueva@ejemplo.mx", now)

	err := db.Store.InCompany(ctx, b.company.ID, func(q *sqlcgen.Queries) error {
		if _, err := q.GetInvitationByToken(ctx, sqlcgen.GetInvitationByTokenParams{CompanyID: a.company.ID, TokenHash: hash}); err == nil {
			t.Error("desde la empresa B se leyó la invitación de A")
		}
		if n, err := q.AcceptInvitation(ctx, sqlcgen.AcceptInvitationParams{Now: pgtype.Timestamptz{Time: now, Valid: true},
			UserID: &inviter, CompanyID: a.company.ID, ID: id}); err != nil || n != 0 {
			t.Errorf("desde la empresa B se aceptó la invitación de A: %d filas (%v)", n, err)
		}
		if n, err := q.SupersedeInvitations(ctx, sqlcgen.SupersedeInvitationsParams{Now: pgtype.Timestamptz{Time: now, Valid: true},
			CompanyID: a.company.ID, BranchID: a.branch.ID, Email: "nueva@ejemplo.mx"}); err != nil || n != 0 {
			t.Errorf("desde la empresa B se reemplazó la invitación de A: %d filas (%v)", n, err)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	// execAs (identity_test.go) corre la sentencia como la API con la empresa B declarada; en un SELECT, RowsAffected
	// es cuántas filas devolvió.
	tag, err := execAs(t, db, b.company.ID, "SELECT 1 FROM invitations")
	if err != nil {
		t.Fatal(err)
	}
	if tag.RowsAffected() != 0 {
		t.Errorf("la empresa B ve %d invitaciones; no debe ver ninguna", tag.RowsAffected())
	}
	if tag, err := execAs(t, db, a.company.ID, "SELECT 1 FROM invitations"); err != nil || tag.RowsAffected() != 1 {
		t.Errorf("la empresa A debe ver su invitación: %v, %v", tag, err)
	}

	// Por la puerta sin empresa: la huella lleva a la empresa A y a la invitación, que sigue pendiente.
	inv, found, err := db.Store.InvitationByToken(ctx, hash)
	if err != nil || !found || inv.CompanyID != a.company.ID || inv.AcceptedAt != nil || inv.SupersededAt != nil {
		t.Errorf("InvitationByToken = %+v, %v, %v", inv, found, err)
	}
	if _, found, err := db.Store.InvitationByToken(ctx, auth.HashToken("umi_no-existe")); err != nil || found {
		t.Errorf("una huella desconocida encontró algo: %v, %v", found, err)
	}
}

// TestAcceptInvitationLeavesNothingWhenItFails comprueba que aceptar es todo o nada: si la cuenta nueva choca con un
// correo que ya existe, no queda ni la persona, ni la asignación, ni la invitación aceptada; y una invitación ya
// aceptada no se acepta otra vez (ErrInvitationNotFound).
func TestAcceptInvitationLeavesNothingWhenItFails(t *testing.T) {
	db := storetest.New(t)
	ctx := t.Context()
	a := newTenant(t, db.Store, "Empresa A", "AAA")
	inviter := newInviter(t, db.Store, a)
	now := time.Now().UTC().Truncate(time.Second)
	// Ya hay alguien con ese correo (en la misma empresa, para poder contarla).
	existing := uuid.NewV7()
	err := db.Store.InCompany(ctx, a.company.ID, func(q *sqlcgen.Queries) error {
		if err := q.CreateUser(ctx, sqlcgen.CreateUserParams{ID: existing, Name: "Ya existe",
			Email: pgtype.Text{String: "Repetida@Ejemplo.mx", Valid: true}}); err != nil {
			return err
		}
		_, err := q.CreateMembership(ctx, sqlcgen.CreateMembershipParams{CompanyID: a.company.ID, BranchID: a.branch.ID, UserID: existing})
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	_, hash := newInvitation(t, db.Store, a, inviter, "repetida@ejemplo.mx", now)
	inv, _, err := db.Store.InvitationByToken(ctx, hash)
	if err != nil {
		t.Fatal(err)
	}
	newID := uuid.NewV7()
	err = db.Store.AcceptInvitation(ctx, auth.InvitationAcceptance{Invitation: inv, UserID: newID, Now: now,
		NewUser: &auth.NewInvitedUser{Name: "Otra", Email: inv.Email, PasswordHash: "$argon2id$v=19$m=1,t=1,p=1$c2Fs$aGFzaA"}})
	if !errors.Is(err, auth.ErrEmailInUse) {
		t.Fatalf("crear una cuenta con un correo que ya existe (otras mayúsculas): %v; se esperaba ErrEmailInUse", err)
	}
	var users, credentials, accepted int
	if err := db.Admin.QueryRow(ctx, `SELECT (SELECT count(*) FROM users WHERE id = $1), (SELECT count(*) FROM user_credentials WHERE user_id = $1),
		(SELECT count(*) FROM invitations WHERE accepted_at IS NOT NULL)`, newID).Scan(&users, &credentials, &accepted); err != nil {
		t.Fatal(err)
	}
	if users != 0 || credentials != 0 || accepted != 0 {
		t.Errorf("después de fallar quedaron %d personas, %d contraseñas y %d invitaciones aceptadas; no debe quedar nada", users, credentials, accepted)
	}

	// Con la cuenta que ya existe sí entra; la segunda vez, la invitación ya no está pendiente.
	if err := db.Store.AcceptInvitation(ctx, auth.InvitationAcceptance{Invitation: inv, UserID: existing, Now: now}); err != nil {
		t.Fatal(err)
	}
	if err := db.Store.AcceptInvitation(ctx, auth.InvitationAcceptance{Invitation: inv, UserID: existing, Now: now}); !errors.Is(err, auth.ErrInvitationNotFound) {
		t.Errorf("aceptar dos veces: %v; se esperaba ErrInvitationNotFound", err)
	}
}
