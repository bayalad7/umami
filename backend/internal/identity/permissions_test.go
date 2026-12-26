package identity

import (
	"testing"

	"uuid"
)

// TestEveryRoleAgainstEveryPermission comprueba la tabla de permisos completa, rol por rol (docs/src/conceptos/
// permisos.md): el administrador puede todo; cajeros, cocineros y bartenders, además, marcar agotados; los demás
// roles solo pedir autorizaciones.
func TestEveryRoleAgainstEveryPermission(t *testing.T) {
	branch := uuid.NewV7()
	want := map[Permission][]Role{
		PermManageStaff:          {RoleAdmin},
		PermManageDevices:        {RoleAdmin},
		PermRequestApproval:      AllRoles,
		PermDecideApprovals:      {RoleAdmin},
		PermInvite:               {RoleAdmin},
		PermManageMenu:           {RoleAdmin},
		PermMarkUnavailable:      {RoleAdmin, RoleCashier, RoleCook, RoleBartender},
		PermManageStorefront:     {RoleAdmin},
		PermManageOnlineOrdering: {RoleAdmin},
		PermManageDelivery:       {RoleAdmin},
		PermSetRainRate:          {RoleAdmin, RoleCashier},
	}
	if len(want) != len(AllPermissions) {
		t.Fatalf("la prueba revisa %d permisos y hay %d: agrega el nuevo aquí", len(want), len(AllPermissions))
	}
	for _, p := range AllPermissions {
		for _, role := range AllRoles {
			acc := NewAccess([]Membership{{BranchID: branch, Roles: []Role{role}}})
			expected := false
			for _, r := range want[p] {
				if r == role {
					expected = true
				}
			}
			if got := acc.Can(branch, p); got != expected {
				t.Errorf("%s con rol %s: Can = %v, se esperaba %v", p, role, got, expected)
			}
		}
		if Describe(p) == "" {
			t.Errorf("%s no tiene descripción", p)
		}
	}
}

// TestPermissionIsPerBranchAndNeedsActiveMembership comprueba que un permiso en una sucursal no sirve en otra, que
// una asignación dada de baja no da nada y que un permiso que no existe no lo da nadie.
func TestPermissionIsPerBranchAndNeedsActiveMembership(t *testing.T) {
	centro, norte, baja := uuid.NewV7(), uuid.NewV7(), uuid.NewV7()
	acc := NewAccess([]Membership{
		{BranchID: centro, Roles: []Role{RoleAdmin}},
		{BranchID: norte, Roles: []Role{RoleCashier}},
		{BranchID: baja, Roles: []Role{RoleAdmin}, Archived: true},
	})
	cases := []struct {
		name   string
		branch uuid.UUID
		perm   Permission
		want   bool
	}{
		{"administradora en Centro", centro, PermManageDevices, true},
		{"cajera en Norte no administra dispositivos", norte, PermManageDevices, false},
		{"cajera en Norte sí pide autorizaciones", norte, PermRequestApproval, true},
		{"dada de baja no puede nada", baja, PermManageDevices, false},
		{"sucursal ajena", uuid.NewV7(), PermRequestApproval, false},
		{"permiso que no existe", centro, Permission("BorrarTodo"), false},
	}
	for _, tc := range cases {
		if got := acc.Can(tc.branch, tc.perm); got != tc.want {
			t.Errorf("%s: Can = %v, se esperaba %v", tc.name, got, tc.want)
		}
	}
}

// TestCanEverywhereNeedsThePermissionInEveryBranch comprueba CanEverywhere con una tabla: administradora en sus dos
// sucursales, sí; administradora en una y cajera en otra, no; sin sucursales en esa empresa, no; una asignación dada de
// baja no cuenta (ni para sumar ni para restar); y las sucursales de otra empresa no cuentan.
func TestCanEverywhereNeedsThePermissionInEveryBranch(t *testing.T) {
	empresa, otra := uuid.NewV7(), uuid.NewV7()
	centro, norte, playa := uuid.NewV7(), uuid.NewV7(), uuid.NewV7()
	cases := []struct {
		name        string
		memberships []Membership
		want        bool
	}{
		{"administradora en sus dos sucursales", []Membership{
			{CompanyID: empresa, BranchID: centro, Roles: []Role{RoleAdmin}},
			{CompanyID: empresa, BranchID: norte, Roles: []Role{RoleAdmin, RoleCashier}},
		}, true},
		{"administradora en una, cajera en otra", []Membership{
			{CompanyID: empresa, BranchID: centro, Roles: []Role{RoleAdmin}},
			{CompanyID: empresa, BranchID: norte, Roles: []Role{RoleCashier}},
		}, false},
		{"sin sucursales en la empresa", nil, false},
		{"la cajería dada de baja no le quita el permiso", []Membership{
			{CompanyID: empresa, BranchID: centro, Roles: []Role{RoleAdmin}},
			{CompanyID: empresa, BranchID: norte, Roles: []Role{RoleCashier}, Archived: true},
		}, true},
		{"solo dada de baja: nada", []Membership{
			{CompanyID: empresa, BranchID: centro, Roles: []Role{RoleAdmin}, Archived: true},
		}, false},
		{"una sucursal de otra empresa no cuenta", []Membership{
			{CompanyID: empresa, BranchID: centro, Roles: []Role{RoleAdmin}},
			{CompanyID: otra, BranchID: playa, Roles: []Role{RoleWaiter}},
		}, true},
	}
	for _, tc := range cases {
		if got := NewAccess(tc.memberships).CanEverywhere(empresa, PermManageMenu); got != tc.want {
			t.Errorf("%s: CanEverywhere = %v, se esperaba %v", tc.name, got, tc.want)
		}
	}
}
