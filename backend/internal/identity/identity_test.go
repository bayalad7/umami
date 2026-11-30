// Pruebas de las reglas de identidad, sin base de datos.
package identity

import (
	"slices"  // slices.Sort y slices.Equal para comparar listas sin depender del orden.
	"testing" // Pruebas de Go.
	"uuid"    // Ids de prueba.
)

// TestParseRoleAcceptsOnlyKnownRoles comprueba que solo se aceptan las seis claves del glosario,
// en mayúsculas, y que SUP no es un rol de sucursal.
func TestParseRoleAcceptsOnlyKnownRoles(t *testing.T) {
	cases := []struct {
		in      string
		want    Role
		wantErr bool
	}{
		{in: "ADM", want: RoleAdmin},
		{in: "CAJ", want: RoleCashier},
		{in: "MES", want: RoleWaiter},
		{in: "COC", want: RoleCook},
		{in: "BAR", want: RoleBartender},
		{in: "REP", want: RoleCourier},
		{in: "caj", wantErr: true}, // Minúsculas: no, igual que el CHECK de la base.
		{in: "SUP", wantErr: true}, // El superadministrador no es un rol de sucursal.
		{in: "", wantErr: true},
		{in: "GERENTE", wantErr: true},
	}
	for _, tc := range cases {
		t.Run(tc.in, func(t *testing.T) {
			got, err := ParseRole(tc.in)
			if tc.wantErr {
				if err == nil {
					t.Fatalf("ParseRole(%q) = %q, se esperaba un error", tc.in, got)
				}
				return
			}
			if err != nil || got != tc.want {
				t.Fatalf("ParseRole(%q) = %q, %v; se esperaba %q", tc.in, got, err, tc.want)
			}
		})
	}
}

// TestAccessFollowsMembershipsPerBranch comprueba las reglas de la sesión 1.1.2 con una persona que
// trabaja en dos sucursales de una empresa y en una de otra empresa:
//   - roles distintos en sucursales distintas, sin que se mezclen;
//   - el permiso «Atender pedidos» es por sucursal, no por rol;
//   - una asignación archivada (dada de baja) no da ningún permiso;
//   - sin asignación en una sucursal, no puede nada ahí.
func TestAccessFollowsMembershipsPerBranch(t *testing.T) {
	companyA, companyB := uuid.NewV7(), uuid.NewV7()
	centro, norte, sur := uuid.NewV7(), uuid.NewV7(), uuid.NewV7() // Sucursales de A.
	tacosB := uuid.NewV7()                                         // Sucursal de B.

	access := NewAccess([]Membership{
		{CompanyID: companyA, BranchID: centro, Roles: []Role{RoleCashier, RoleWaiter}, CanTakeOrders: true},
		{CompanyID: companyA, BranchID: norte, Roles: []Role{RoleCook}},
		{CompanyID: companyA, BranchID: sur, Roles: []Role{RoleAdmin}, CanTakeOrders: true, Archived: true},
		{CompanyID: companyB, BranchID: tacosB, Roles: []Role{RoleAdmin}},
	})

	cases := []struct {
		name string
		got  bool
		want bool
	}{
		{"es cajera en Centro", access.HasRole(centro, RoleCashier), true},
		{"es mesera en Centro (dos roles en la misma sucursal)", access.HasRole(centro, RoleWaiter), true},
		{"no es cocinera en Centro", access.HasRole(centro, RoleCook), false},
		{"es cocinera en Norte", access.HasRole(norte, RoleCook), true},
		{"no es cajera en Norte: el rol de Centro no cuenta ahí", access.HasRole(norte, RoleCashier), false},
		{"atiende pedidos en Centro", access.CanTakeOrders(centro), true},
		{"no atiende pedidos en Norte", access.CanTakeOrders(norte), false},
		{"en Sur fue dada de baja: no trabaja ahí", access.WorksIn(sur), false},
		{"en Sur fue dada de baja: ya no es administradora", access.HasRole(sur, RoleAdmin), false},
		{"en Sur fue dada de baja: ya no atiende pedidos", access.CanTakeOrders(sur), false},
		{"es administradora en la empresa B", access.HasRole(tacosB, RoleAdmin), true},
		{"en una sucursal desconocida no puede nada", access.WorksIn(uuid.NewV7()), false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if tc.got != tc.want {
				t.Errorf("= %v, se esperaba %v", tc.got, tc.want)
			}
		})
	}

	t.Run("Branches da solo las sucursales activas de la empresa pedida", func(t *testing.T) {
		got := access.Branches(companyA)
		want := []uuid.UUID{centro, norte}
		// El orden de Branches no está garantizado: ordenamos los dos antes de comparar.
		slices.SortFunc(got, uuid.UUID.Compare)
		slices.SortFunc(want, uuid.UUID.Compare)
		if !slices.Equal(got, want) {
			t.Errorf("Branches(A) = %v, se esperaba %v", got, want)
		}
		if b := access.Branches(companyB); len(b) != 1 || b[0] != tacosB {
			t.Errorf("Branches(B) = %v, se esperaba solo la sucursal de B", b)
		}
	})
}

// TestAccessWithoutMembershipsAllowsNothing comprueba la regla «sin asignación activa no ve nada»:
// sin asignaciones (o con todas archivadas), ninguna pregunta da verdadero.
func TestAccessWithoutMembershipsAllowsNothing(t *testing.T) {
	branch := uuid.NewV7()
	cases := []struct {
		name        string
		memberships []Membership
	}{
		{"sin ninguna asignación", nil},
		{"con todas archivadas", []Membership{
			{CompanyID: uuid.NewV7(), BranchID: branch, Roles: AllRoles, CanTakeOrders: true, Archived: true},
		}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			a := NewAccess(tc.memberships)
			if a.WorksIn(branch) || a.CanTakeOrders(branch) {
				t.Error("se esperaba que no pudiera nada")
			}
			for _, r := range AllRoles {
				if a.HasRole(branch, r) {
					t.Errorf("tiene el rol %s sin asignación activa", r)
				}
			}
		})
	}
}

// TestAccessIsNotChangedByTheCallersSlice comprueba la corrección de la revisión: Access guarda su
// propia copia de los roles. Si quien lo armó modifica su lista después, los permisos no cambian.
func TestAccessIsNotChangedByTheCallersSlice(t *testing.T) {
	branch := uuid.NewV7()
	roles := []Role{RoleWaiter}
	a := NewAccess([]Membership{{CompanyID: uuid.NewV7(), BranchID: branch, Roles: roles}})

	roles[0] = RoleAdmin // Quien llamó cambia su lista.

	if a.HasRole(branch, RoleAdmin) {
		t.Error("Access se volvió administrador al cambiar la lista de quien lo armó")
	}
	if !a.HasRole(branch, RoleWaiter) {
		t.Error("Access perdió el rol de mesero")
	}
}
