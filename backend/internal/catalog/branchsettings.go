package catalog

import (
	"errors" // errors.New para ErrStationInUse.
	"time"   // Fechas.
	"uuid"   // Ids.
)

// Lo de una sucursal que no es el menú de la empresa (contrato 0.6.0, sesión 1.3.2): sus estaciones y lo agotado por
// día de entrega (CU-011). Los tipos tienen las etiquetas JSON del contrato (Station, AvailabilityBlock), como los
// documentos del menú.

// ErrStationInUse: la estación no se puede archivar porque un producto la tiene elegida, una pantalla la muestra o es
// la única de su tipo con productos de ese tipo a la venta.
var ErrStationInUse = errors.New("catalog: la estación todavía se usa")

// DefaultLateMinutes son los minutos de fábrica para marcar retrasada una comanda, por tipo de estación (D4 de
// conceptos/estados.md: frío 20, caliente 20, barra 10).
var DefaultLateMinutes = map[string]int{"cold": 20, "hot": 20, "bar": 10}

// Station es una estación de una sucursal (stations): dónde se prepara.
type Station struct {
	ID               uuid.UUID  `json:"id"`
	BranchID         uuid.UUID  `json:"branch_id"`
	Name             string     `json:"name"`
	Kind             string     `json:"kind"`
	LateEnabled      bool       `json:"late_enabled"`
	LateAfterMinutes int        `json:"late_after_minutes"`
	Sort             int        `json:"sort"`
	ArchivedAt       *time.Time `json:"archived_at"`
}

// StationChange son los campos de una estación que se crean o cambian; un puntero nil no cambia ese campo (al crear,
// toma su valor de fábrica).
type StationChange struct {
	Name             *string
	Kind             string // Solo al crear: el tipo no cambia.
	LateEnabled      *bool
	LateAfterMinutes *int
	Sort             *int
}

// AvailabilityBlock es algo agotado en una sucursal (availability_blocks): un producto o una opción, desde un día de
// entrega hasta otro (o hasta que alguien lo regrese).
type AvailabilityBlock struct {
	ID        uuid.UUID  `json:"id"`
	BranchID  uuid.UUID  `json:"branch_id"`
	ProductID *uuid.UUID `json:"product_id"`
	OptionID  *uuid.UUID `json:"option_id"`
	// FromDate y ToDate son días de operación («2026-12-24»); ToDate nil = hasta que alguien lo regrese.
	FromDate   string     `json:"from_date"`
	ToDate     *string    `json:"to_date"`
	Reason     *string    `json:"reason"`
	CreatedBy  *PersonRef `json:"created_by"`
	CreatedAt  time.Time  `json:"created_at"`
	ArchivedAt *time.Time `json:"archived_at"`
}

// BlockRequest es lo que se agota de un solo toque (POST …/availability-blocks).
type BlockRequest struct {
	CompanyID, BranchID, ActorID uuid.UUID
	// From es el primer día de entrega (medianoche UTC); UntilReactivated, si dura hasta que alguien lo regrese (si
	// no, solo ese día).
	From             time.Time
	UntilReactivated bool
	ProductIDs       []uuid.UUID
	OptionIDs        []uuid.UUID
	Reason           string
}
