// Pruebas del catálogo de monedas (c_Moneda del SAT), cargado por la migración 00001.
package store_test

import (
	"errors"  // errors.Is para reconocer «no se encontró».
	"testing" // Pruebas de Go.

	"github.com/jackc/pgx/v5" // pgx.ErrNoRows.

	"github.com/bayalad7/umami/backend/internal/store/sqlcgen"
	"github.com/bayalad7/umami/backend/internal/store/storetest"
)

// TestCurrenciesComeFromTheSATCatalog comprueba que la migración cargó el catálogo c_Moneda completo
// (183 monedas en catCFDI_V_4_20261120.xls) y algunos valores conocidos.
func TestCurrenciesComeFromTheSATCatalog(t *testing.T) {
	db := storetest.New(t)
	ctx := t.Context()

	var count int
	if err := db.App.QueryRow(ctx, "SELECT count(*) FROM currencies").Scan(&count); err != nil {
		t.Fatal(err)
	}
	if count != 183 {
		t.Errorf("hay %d monedas, se esperaban las 183 del catálogo del SAT", count)
	}

	cases := []struct {
		code         string
		wantName     string
		wantDecimals int16
		wantFound    bool
	}{
		{code: "MXN", wantName: "Peso Mexicano", wantDecimals: 2, wantFound: true},
		{code: "USD", wantName: "Dólar americano", wantDecimals: 2, wantFound: true},
		// Una comilla en el nombre: comprueba que el generador la escapó bien.
		{code: "TOP", wantName: "Pa'anga", wantDecimals: 2, wantFound: true},
		// El yen no tiene centavos.
		{code: "JPY", wantDecimals: 0, wantFound: true},
		// Una clave que no existe en el catálogo.
		{code: "ZZZ", wantFound: false},
	}
	for _, tc := range cases {
		t.Run(tc.code, func(t *testing.T) {
			err := db.Store.Global(func(q *sqlcgen.Queries) error {
				cur, err := q.GetCurrency(ctx, tc.code)
				if !tc.wantFound {
					if !errors.Is(err, pgx.ErrNoRows) {
						t.Errorf("err = %v, se esperaba que no existiera", err)
					}
					return nil
				}
				if err != nil {
					return err
				}
				if tc.wantName != "" && cur.Name != tc.wantName {
					t.Errorf("nombre = %q, se esperaba %q", cur.Name, tc.wantName)
				}
				if cur.Decimals != tc.wantDecimals {
					t.Errorf("decimales = %d, se esperaban %d", cur.Decimals, tc.wantDecimals)
				}
				return nil
			})
			if err != nil {
				t.Fatal(err)
			}
		})
	}
}

// TestBranchCurrencyMustExistInCatalog comprueba que una sucursal no puede tener una moneda que no
// esté en el catálogo del SAT (llave foránea branches.currency → currencies.code).
func TestBranchCurrencyMustExistInCatalog(t *testing.T) {
	db := storetest.New(t)
	a := newTenant(t, db.Store, "Mariscos A", "AAA")
	ctx := t.Context()

	_, err := db.Admin.Exec(ctx, "UPDATE branches SET currency = 'ZZZ' WHERE id = $1", a.branch.ID)
	if code := sqlState(err); code != codeForeignKeyViolation {
		t.Fatalf("err = %v, se esperaba SQLSTATE %s", err, codeForeignKeyViolation)
	}
}
