package catalog

import (
	"context" // Cancelación de la carga del menú.
	"uuid"    // Ids de empresa y sucursal.
)

// MenuSource es de donde se carga el menú vigente de una empresa con los ajustes de una sucursal.
//
// Es una INTERFAZ: dice qué método hay que tener, no cómo se hace. Cualquier tipo con un método
// LoadMenu(ctx, companyID, branchID) (Menu, error) la cumple, sin declararlo en ningún lado. En producción la cumple
// *store.Store (lee de PostgreSQL); en una prueba la puede cumplir un tipo que devuelva un menú fijo.
//
// Por qué así: catalog define lo que necesita y store lo implementa. Así catalog no importa store (las reglas no
// dependen de la base de datos, ADR-0004) y quien use un MenuSource se puede probar sin PostgreSQL.
type MenuSource interface {
	// LoadMenu devuelve el menú de la empresa. Si branchID existe, Menu.Branches trae sus ajustes; si no existe (o es
	// de otra empresa), Menu.Branches no la trae y Quote da UNKNOWN_BRANCH.
	LoadMenu(ctx context.Context, companyID, branchID uuid.UUID) (Menu, error)
}
