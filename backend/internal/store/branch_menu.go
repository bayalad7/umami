package store

import (
	"context" // Cancelación.
	"errors"  // errors.Is.
	"fmt"     // Mensajes con contexto.
	"strconv" // Índices en los JSON Pointer.
	"strings" // Nombres de las restricciones.
	"time"    // Días de entrega.

	"github.com/jackc/pgx/v5"        // pgx.ErrNoRows.
	"github.com/jackc/pgx/v5/pgtype" // Valores que pueden ser nulos.
	"uuid"

	"github.com/bayalad7/umami/backend/internal/businessday"
	"github.com/bayalad7/umami/backend/internal/catalog"
	"github.com/bayalad7/umami/backend/internal/store/sqlcgen"
)

// Lo de una sucursal en el menú (sesión 1.3.2, contrato 0.6.0): sus ajustes (crean versión del menú, porque la versión
// guarda también los ajustes de cada sucursal), sus estaciones y lo agotado por día (CU-011). Estas dos últimas no
// crean versión: son operación de la sucursal, no menú.

// ---------------------------------------------------------------------------------------------------------------
// Ajustes
// ---------------------------------------------------------------------------------------------------------------

// LoadBranchSettings devuelve los ajustes del menú de una sucursal y la versión actual del menú (GET
// /v1/branches/{branch_id}/menu/settings).
func (s *Store) LoadBranchSettings(ctx context.Context, companyID, branchID uuid.UUID) (catalog.BranchSettings, int, error) {
	out := catalog.BranchSettings{BranchID: branchID, Products: []catalog.BranchProductDoc{}, PriceOverrides: []catalog.PriceOverrideDoc{}}
	var version int
	err := s.InCompany(ctx, companyID, func(q *sqlcgen.Queries) error {
		all, err := loadAllBranchSettings(ctx, q, companyID)
		if err != nil {
			return err
		}
		for _, b := range all {
			if b.BranchID == branchID {
				out = b
			}
		}
		v, err := q.LatestMenuVersion(ctx, companyID)
		version = int(v)
		return err
	})
	if err != nil {
		return catalog.BranchSettings{}, 0, fmt.Errorf("store: leer los ajustes de la sucursal: %w", err)
	}
	return out, version, nil
}

// SetBranchProduct pone el ajuste de un producto en una sucursal (PUT …/menu/products/{product_id}): si lo vende, en
// qué estación se prepara (de esta sucursal, vigente y del tipo del producto) y su posición. Crea una versión del menú.
// catalog.ErrNotFound si el producto no existe o está archivado; *catalog.FieldConflictError en /station_id si la
// estación no sirve.
func (s *Store) SetBranchProduct(ctx context.Context, companyID, actor, branchID uuid.UUID, d catalog.BranchProductDoc) (int, error) {
	return s.menuChange(ctx, companyID, actor, func(q *sqlcgen.Queries) (string, error) {
		kind, err := q.GetMenuProductKind(ctx, sqlcgen.GetMenuProductKindParams{CompanyID: companyID, ID: d.ProductID})
		if errors.Is(err, pgx.ErrNoRows) {
			return "", catalog.ErrNotFound
		}
		if err != nil {
			return "", err
		}
		if d.StationID != nil {
			st, err := q.GetStation(ctx, sqlcgen.GetStationParams{CompanyID: companyID, BranchID: branchID, ID: *d.StationID})
			if errors.Is(err, pgx.ErrNoRows) || (err == nil && (st.ArchivedAt.Valid || st.Kind != kind)) {
				return "", &catalog.FieldConflictError{Pointer: "/station_id", Code: catalog.Invalid}
			}
			if err != nil {
				return "", err
			}
		}
		params := sqlcgen.SetBranchProductFullParams{CompanyID: companyID, BranchID: branchID, ProductID: d.ProductID,
			Enabled: d.Enabled, StationID: d.StationID, CreatedBy: idPtr(actor)}
		if d.Sort != nil {
			params.Sort = pgtype.Int4{Int32: int32(*d.Sort), Valid: true}
		}
		if err := q.SetBranchProductFull(ctx, params); err != nil {
			return "", err
		}
		if d.Enabled {
			return "Ajuste de un producto en una sucursal", nil
		}
		return "Una sucursal dejó de vender un producto", nil
	})
}

// SetBranchPriceOverride pone el precio propio de una regla activa en una sucursal (PUT …/menu/price-overrides/
// {rule_id}). Crea una versión. catalog.ErrNotFound si la regla no existe o no está activa.
func (s *Store) SetBranchPriceOverride(ctx context.Context, companyID, actor, branchID, ruleID uuid.UUID, cents int64) (int, error) {
	return s.menuChange(ctx, companyID, actor, func(q *sqlcgen.Queries) (string, error) {
		active, err := q.RuleIsActive(ctx, sqlcgen.RuleIsActiveParams{CompanyID: companyID, ID: ruleID})
		if err != nil {
			return "", err
		}
		if !active {
			return "", catalog.ErrNotFound
		}
		if err := q.SetBranchPriceOverride(ctx, sqlcgen.SetBranchPriceOverrideParams{CompanyID: companyID, BranchID: branchID,
			RuleID: ruleID, PriceCents: cents, CreatedBy: idPtr(actor)}); err != nil {
			return "", err
		}
		return "Precio propio de una sucursal", nil
	})
}

// RemoveBranchPriceOverride quita el precio propio de una regla en una sucursal (DELETE …/price-overrides/{rule_id}):
// vuelve al de la empresa. Crea una versión. catalog.ErrNotFound si no tenía.
func (s *Store) RemoveBranchPriceOverride(ctx context.Context, companyID, actor, branchID, ruleID uuid.UUID) (int, error) {
	return s.menuChange(ctx, companyID, actor, func(q *sqlcgen.Queries) (string, error) {
		n, err := q.ArchiveBranchOverride(ctx, sqlcgen.ArchiveBranchOverrideParams{CompanyID: companyID, BranchID: branchID, RuleID: ruleID})
		if err != nil {
			return "", err
		}
		if n == 0 {
			return "", catalog.ErrNotFound
		}
		return "Se quitó un precio propio de una sucursal", nil
	})
}

// ---------------------------------------------------------------------------------------------------------------
// Estaciones
// ---------------------------------------------------------------------------------------------------------------

// stationOf convierte una fila de stations a la estación.
func stationOf(id, branch uuid.UUID, name, kind string, lateEnabled bool, late, sort int32, archived pgtype.Timestamptz) catalog.Station {
	return catalog.Station{ID: id, BranchID: branch, Name: name, Kind: kind, LateEnabled: lateEnabled,
		LateAfterMinutes: int(late), Sort: int(sort), ArchivedAt: utcTimePtr(archived)}
}

// stationNameConflict traduce un nombre repetido de una estación a NAME_IN_USE.
func stationNameConflict(err error) error {
	if code, constraint := pgError(err); code == "23505" && strings.HasSuffix(constraint, "_name_key") {
		return &catalog.FieldConflictError{Pointer: "/name", Code: catalog.NameInUse}
	}
	return err
}

// ListStations devuelve las estaciones de una sucursal en su orden (con las archivadas al final si se piden).
func (s *Store) ListStations(ctx context.Context, companyID, branchID uuid.UUID, includeArchived bool) ([]catalog.Station, error) {
	var out []catalog.Station
	err := s.InCompany(ctx, companyID, func(q *sqlcgen.Queries) error {
		rows, err := q.ListStations(ctx, sqlcgen.ListStationsParams{CompanyID: companyID, BranchID: branchID, IncludeArchived: includeArchived})
		for _, r := range rows {
			out = append(out, stationOf(r.ID, r.BranchID, r.Name, r.Kind, r.LateEnabled, r.LateAfterMinutes, r.Sort, r.ArchivedAt))
		}
		return err
	})
	if err != nil {
		return nil, fmt.Errorf("store: leer las estaciones: %w", err)
	}
	return out, nil
}

// CreateStation crea una estación en la sucursal (POST …/stations). Lo que no viene toma su valor de fábrica: se marca
// retrasado, a los minutos de su tipo (catalog.DefaultLateMinutes), al final del orden.
func (s *Store) CreateStation(ctx context.Context, companyID, actor, branchID uuid.UUID, c catalog.StationChange) (catalog.Station, error) {
	var out catalog.Station
	err := s.InCompany(ctx, companyID, func(q *sqlcgen.Queries) error {
		lateEnabled, late := true, catalog.DefaultLateMinutes[c.Kind]
		if c.LateEnabled != nil {
			lateEnabled = *c.LateEnabled
		}
		if c.LateAfterMinutes != nil {
			late = *c.LateAfterMinutes
		}
		var sort int32
		if c.Sort != nil {
			sort = int32(*c.Sort)
		} else {
			next, err := q.NextStationSort(ctx, sqlcgen.NextStationSortParams{CompanyID: companyID, BranchID: branchID})
			if err != nil {
				return err
			}
			sort = next
		}
		id, err := q.CreateStation(ctx, sqlcgen.CreateStationParams{CompanyID: companyID, BranchID: branchID, Name: *c.Name, Kind: c.Kind,
			LateEnabled: lateEnabled, LateAfterMinutes: int32(late), Sort: sort, CreatedBy: idPtr(actor)})
		if err != nil {
			return stationNameConflict(err)
		}
		out = catalog.Station{ID: id, BranchID: branchID, Name: *c.Name, Kind: c.Kind, LateEnabled: lateEnabled, LateAfterMinutes: late, Sort: int(sort)}
		return nil
	})
	return out, err
}

// UpdateStation cambia los campos que vienen de una estación (PATCH …/stations/{station_id}); el tipo no cambia.
// catalog.ErrNotFound si no existe en la sucursal.
func (s *Store) UpdateStation(ctx context.Context, companyID, branchID, stationID uuid.UUID, c catalog.StationChange) (catalog.Station, error) {
	var out catalog.Station
	err := s.InCompany(ctx, companyID, func(q *sqlcgen.Queries) error {
		cur, err := q.GetStation(ctx, sqlcgen.GetStationParams{CompanyID: companyID, BranchID: branchID, ID: stationID})
		if errors.Is(err, pgx.ErrNoRows) {
			return catalog.ErrNotFound
		}
		if err != nil {
			return err
		}
		params := sqlcgen.UpdateStationParams{CompanyID: companyID, BranchID: branchID, ID: stationID, Name: cur.Name,
			LateEnabled: cur.LateEnabled, LateAfterMinutes: cur.LateAfterMinutes, Sort: cur.Sort}
		if c.Name != nil {
			params.Name = *c.Name
		}
		if c.LateEnabled != nil {
			params.LateEnabled = *c.LateEnabled
		}
		if c.LateAfterMinutes != nil {
			params.LateAfterMinutes = int32(*c.LateAfterMinutes)
		}
		if c.Sort != nil {
			params.Sort = int32(*c.Sort)
		}
		r, err := q.UpdateStation(ctx, params)
		if err != nil {
			return stationNameConflict(err)
		}
		out = stationOf(r.ID, r.BranchID, r.Name, r.Kind, r.LateEnabled, r.LateAfterMinutes, r.Sort, r.ArchivedAt)
		return nil
	})
	return out, err
}

// ArchiveStation archiva una estación que ya no se usa (POST …/stations/{station_id}/archive). catalog.ErrStationInUse
// si un producto la tiene elegida, una pantalla la muestra o es la única de su tipo con productos de ese tipo a la
// venta; catalog.ErrInvalidState si ya estaba archivada; catalog.ErrNotFound si no existe en la sucursal.
func (s *Store) ArchiveStation(ctx context.Context, companyID, branchID, stationID uuid.UUID) (catalog.Station, error) {
	var out catalog.Station
	err := s.InCompany(ctx, companyID, func(q *sqlcgen.Queries) error {
		cur, err := q.GetStation(ctx, sqlcgen.GetStationParams{CompanyID: companyID, BranchID: branchID, ID: stationID})
		if errors.Is(err, pgx.ErrNoRows) {
			return catalog.ErrNotFound
		}
		if err != nil {
			return err
		}
		if cur.ArchivedAt.Valid {
			return catalog.ErrInvalidState
		}
		use, err := q.StationUsage(ctx, sqlcgen.StationUsageParams{CompanyID: companyID, BranchID: branchID, ID: stationID})
		if err != nil {
			return err
		}
		if use.ChosenBy > 0 || use.ShownOn > 0 || (use.SameKind == 1 && use.ProductsOfKind > 0) {
			return catalog.ErrStationInUse
		}
		r, err := q.ArchiveStation(ctx, sqlcgen.ArchiveStationParams{CompanyID: companyID, BranchID: branchID, ID: stationID})
		if errors.Is(err, pgx.ErrNoRows) {
			return catalog.ErrInvalidState
		}
		if err != nil {
			return err
		}
		out = stationOf(r.ID, r.BranchID, r.Name, r.Kind, r.LateEnabled, r.LateAfterMinutes, r.Sort, r.ArchivedAt)
		return nil
	})
	return out, err
}

// ---------------------------------------------------------------------------------------------------------------
// Agotados
// ---------------------------------------------------------------------------------------------------------------

// dateOf convierte un date de PostgreSQL a un día de operación del contrato («2026-12-24»).
func dateOf(d pgtype.Date) string { return d.Time.Format(businessday.Layout) }

// blockOf arma un bloqueo a partir de sus columnas.
func blockOf(id, branch uuid.UUID, product, option *uuid.UUID, from, to pgtype.Date, reason pgtype.Text, by *uuid.UUID,
	byName pgtype.Text, created, archived pgtype.Timestamptz) catalog.AvailabilityBlock {
	b := catalog.AvailabilityBlock{ID: id, BranchID: branch, ProductID: product, OptionID: option, FromDate: dateOf(from),
		CreatedAt: created.Time.UTC(), ArchivedAt: utcTimePtr(archived)}
	if to.Valid {
		s := dateOf(to)
		b.ToDate = &s
	}
	if reason.Valid {
		b.Reason = &reason.String
	}
	if by != nil {
		b.CreatedBy = &catalog.PersonRef{ID: *by, Name: byName.String}
	}
	return b
}

// ListAvailabilityBlocks devuelve lo agotado en la sucursal el día de entrega day, del más nuevo al más viejo.
func (s *Store) ListAvailabilityBlocks(ctx context.Context, companyID, branchID uuid.UUID, day time.Time) ([]catalog.AvailabilityBlock, error) {
	var out []catalog.AvailabilityBlock
	err := s.InCompany(ctx, companyID, func(q *sqlcgen.Queries) error {
		rows, err := q.ListBlocksOn(ctx, sqlcgen.ListBlocksOnParams{CompanyID: companyID, BranchID: branchID, Day: pgtype.Date{Time: day, Valid: true}})
		for _, r := range rows {
			out = append(out, blockOf(r.ID, r.BranchID, r.ProductID, r.OptionID, r.FromDate, r.ToDate, r.Reason, r.CreatedBy,
				r.CreatedByName, r.CreatedAt, r.ArchivedAt))
		}
		return err
	})
	if err != nil {
		return nil, fmt.Errorf("store: leer lo agotado: %w", err)
	}
	return out, nil
}

// CreateAvailabilityBlocks agota de un solo toque productos y opciones en la sucursal (POST …/availability-blocks,
// CU-011), en una transacción: un bloqueo por cada uno, desde el día From, solo ese día o hasta que alguien lo regrese.
// Lo que ya estaba agotado ese día no se repite: se devuelve el bloqueo que ya existía y, si el nuevo llega más lejos
// (hasta que se reactive), el existente se extiende; nunca se acorta. Un producto o una opción que no existe (o está
// archivado) es *catalog.FieldConflictError en /product_ids/i u /option_ids/i.
func (s *Store) CreateAvailabilityBlocks(ctx context.Context, r catalog.BlockRequest) ([]catalog.AvailabilityBlock, error) {
	var out []catalog.AvailabilityBlock
	err := s.InCompany(ctx, r.CompanyID, func(q *sqlcgen.Queries) error {
		day := pgtype.Date{Time: r.From, Valid: true}
		to := day
		if r.UntilReactivated {
			to = pgtype.Date{}
		}
		block := func(product, option *uuid.UUID) error {
			existing, err := q.FindCoveringBlock(ctx, sqlcgen.FindCoveringBlockParams{CompanyID: r.CompanyID, BranchID: r.BranchID,
				ProductID: product, OptionID: option, Day: day})
			var id uuid.UUID
			switch {
			case err == nil:
				id = existing.ID
				if r.UntilReactivated && existing.ToDate.Valid {
					if err := q.ExtendBlock(ctx, sqlcgen.ExtendBlockParams{CompanyID: r.CompanyID, ID: id}); err != nil {
						return err
					}
				}
			case errors.Is(err, pgx.ErrNoRows):
				id, err = q.BlockAvailability(ctx, sqlcgen.BlockAvailabilityParams{CompanyID: r.CompanyID, BranchID: r.BranchID,
					ProductID: product, OptionID: option, FromDate: day, ToDate: to, Reason: optText(r.Reason), CreatedBy: idPtr(r.ActorID)})
				if err != nil {
					return err
				}
			default:
				return err
			}
			b, err := q.GetBlock(ctx, sqlcgen.GetBlockParams{CompanyID: r.CompanyID, BranchID: r.BranchID, ID: id})
			if err != nil {
				return err
			}
			out = append(out, blockOf(b.ID, b.BranchID, b.ProductID, b.OptionID, b.FromDate, b.ToDate, b.Reason, b.CreatedBy,
				b.CreatedByName, b.CreatedAt, b.ArchivedAt))
			return nil
		}
		for i, id := range r.ProductIDs {
			if _, err := q.GetMenuProductKind(ctx, sqlcgen.GetMenuProductKindParams{CompanyID: r.CompanyID, ID: id}); errors.Is(err, pgx.ErrNoRows) {
				return &catalog.FieldConflictError{Pointer: "/product_ids/" + strconv.Itoa(i), Code: catalog.Invalid}
			} else if err != nil {
				return err
			}
			if err := block(&id, nil); err != nil {
				return err
			}
		}
		for i, id := range r.OptionIDs {
			ok, err := q.OptionExists(ctx, sqlcgen.OptionExistsParams{CompanyID: r.CompanyID, ID: id})
			if err != nil {
				return err
			}
			if !ok {
				return &catalog.FieldConflictError{Pointer: "/option_ids/" + strconv.Itoa(i), Code: catalog.Invalid}
			}
			if err := block(nil, &id); err != nil {
				return err
			}
		}
		return nil
	})
	return out, err
}

// ReleaseAvailabilityBlock vuelve a ofrecer algo agotado (POST …/availability-blocks/{block_id}/release).
// catalog.ErrInvalidState si ya se había quitado; catalog.ErrNotFound si no existe en la sucursal.
func (s *Store) ReleaseAvailabilityBlock(ctx context.Context, companyID, branchID, blockID uuid.UUID) (catalog.AvailabilityBlock, error) {
	var out catalog.AvailabilityBlock
	err := s.InCompany(ctx, companyID, func(q *sqlcgen.Queries) error {
		n, err := q.ReleaseBlock(ctx, sqlcgen.ReleaseBlockParams{CompanyID: companyID, BranchID: branchID, ID: blockID})
		if err != nil {
			return err
		}
		b, err := q.GetBlock(ctx, sqlcgen.GetBlockParams{CompanyID: companyID, BranchID: branchID, ID: blockID})
		if errors.Is(err, pgx.ErrNoRows) {
			return catalog.ErrNotFound
		}
		if err != nil {
			return err
		}
		if n == 0 {
			return catalog.ErrInvalidState
		}
		out = blockOf(b.ID, b.BranchID, b.ProductID, b.OptionID, b.FromDate, b.ToDate, b.Reason, b.CreatedBy, b.CreatedByName, b.CreatedAt, b.ArchivedAt)
		return nil
	})
	return out, err
}
