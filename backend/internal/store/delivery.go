package store

import (
	"context" // Cancelación.
	"errors"  // errors.Is.
	"fmt"     // Mensajes con contexto.
	"time"    // La hora a la que se apaga la lluvia.

	"github.com/jackc/pgx/v5"        // pgx.ErrNoRows.
	"github.com/jackc/pgx/v5/pgtype" // Valores que pueden ser nulos.
	"uuid"

	"github.com/bayalad7/umami/backend/internal/delivery"
	"github.com/bayalad7/umami/backend/internal/store/sqlcgen"
)

// El costo del envío de una sucursal (CU-017, ADR-0032, sesión 1.4.5): su tarifario, su punto de partida y la tarifa de
// lluvia. Cuánto cuesta un envío con eso lo calcula internal/delivery.

// pointFrom arma un punto con las columnas lat y lng; nil si son nulas.
//
// pgtype.Numeric guarda el número exacto, con sus decimales; Float64Value lo pasa a float64, que para seis decimales de
// una coordenada alcanza de sobra.
func pointFrom(lat, lng pgtype.Numeric) (*delivery.Point, error) {
	if !lat.Valid || !lng.Valid {
		return nil, nil
	}
	la, err := lat.Float64Value()
	if err != nil {
		return nil, err
	}
	ln, err := lng.Float64Value()
	if err != nil {
		return nil, err
	}
	return &delivery.Point{Lat: la.Float64, Lng: ln.Float64}, nil
}

// optionalInt convierte un entero que puede faltar al tipo de una columna que puede ser nula.
func optionalInt(n *int) pgtype.Int4 {
	if n == nil {
		return pgtype.Int4{}
	}
	return pgtype.Int4{Int32: int32(*n), Valid: true}
}

// LoadDelivery lee cómo cobra el envío una sucursal. Una que nunca se configuró trae los valores de fábrica, sin
// renglones. Devuelve delivery.ErrBranchNotFound si la sucursal no existe o es de otra empresa.
func (s *Store) LoadDelivery(ctx context.Context, companyID, branchID uuid.UUID) (delivery.Config, error) {
	out := delivery.Config{Settings: delivery.DefaultSettings()}
	err := s.InCompany(ctx, companyID, func(q *sqlcgen.Queries) error {
		branch, err := q.GetBranch(ctx, sqlcgen.GetBranchParams{CompanyID: companyID, ID: branchID})
		if errors.Is(err, pgx.ErrNoRows) {
			return delivery.ErrBranchNotFound
		}
		if err != nil {
			return err
		}
		if out.Origin, err = pointFrom(branch.Lat, branch.Lng); err != nil {
			return err
		}
		row, err := q.GetDeliverySettings(ctx, sqlcgen.GetDeliverySettingsParams{CompanyID: companyID, BranchID: branchID})
		if errors.Is(err, pgx.ErrNoRows) {
			return nil // Nunca se guardó: se quedan los valores de fábrica, y tampoco hay renglones.
		}
		if err != nil {
			return err
		}
		out.StreetFactorPermille, out.RainMinutes, out.Version = int(row.StreetFactorPermille), int(row.RainMinutes), int(row.Version)
		out.RainUntil = utcTimePtr(row.RainUntil)
		if row.MaxKm.Valid {
			out.MaxKm = new(int(row.MaxKm.Int32))
		}
		bands, err := q.ListDeliveryRateBands(ctx, sqlcgen.ListDeliveryRateBandsParams{CompanyID: companyID, BranchID: branchID})
		if err != nil {
			return err
		}
		for _, b := range bands {
			table := &out.Normal
			if b.Kind == string(delivery.Rain) {
				if out.Rain == nil {
					out.Rain = &delivery.RateTable{}
				}
				table = out.Rain
			}
			table.ExtraKmCents = b.ExtraKmCents // La misma en todos los renglones de una tabla.
			table.Bands = append(table.Bands, delivery.Band{UpToKm: int(b.UpToKm), PriceCents: b.PriceCents})
		}
		return nil
	})
	if errors.Is(err, delivery.ErrBranchNotFound) {
		return delivery.Config{}, err
	}
	if err != nil {
		return delivery.Config{}, fmt.Errorf("store: leer el envío de la sucursal: %w", err)
	}
	return out, nil
}

// SaveDelivery reemplaza el tarifario y el punto de partida de una sucursal (PUT …/delivery-settings), ya revisados con
// delivery.Settings.Validate. readVersion es la versión que leyó la pantalla: si alguien guardó después, devuelve
// delivery.ErrEditConflict y no cambia nada. Las tablas anteriores se archivan con sus renglones.
func (s *Store) SaveDelivery(ctx context.Context, companyID, actor, branchID uuid.UUID, readVersion int, origin delivery.Point, settings delivery.Settings) error {
	err := s.InCompany(ctx, companyID, func(q *sqlcgen.Queries) error {
		// Primero la ubicación: si la sucursal no es de la empresa o está archivada, no se toca nada más.
		n, err := q.SetBranchLocation(ctx, sqlcgen.SetBranchLocationParams{Lat: origin.Lat, Lng: origin.Lng, CompanyID: companyID, BranchID: branchID})
		if err != nil {
			return err
		}
		if n == 0 {
			return delivery.ErrBranchNotFound
		}
		if err := q.EnsureDeliverySettings(ctx, sqlcgen.EnsureDeliverySettingsParams{CompanyID: companyID, BranchID: branchID, UpdatedBy: idPtr(actor)}); err != nil {
			return err
		}
		n, err = q.SaveDeliverySettings(ctx, sqlcgen.SaveDeliverySettingsParams{StreetFactorPermille: int32(settings.StreetFactorPermille),
			MaxKm: optionalInt(settings.MaxKm), RainMinutes: int32(settings.RainMinutes), HasRain: settings.Rain != nil, UpdatedBy: idPtr(actor),
			CompanyID: companyID, BranchID: branchID, ReadVersion: int32(readVersion)})
		if err != nil {
			return err
		}
		if n == 0 {
			return delivery.ErrEditConflict // La transacción se deshace: la ubicación también se queda como estaba.
		}
		if err := q.ArchiveDeliveryRateTables(ctx, sqlcgen.ArchiveDeliveryRateTablesParams{CompanyID: companyID, BranchID: branchID}); err != nil {
			return err
		}
		if err := addRateTable(ctx, q, companyID, actor, branchID, delivery.Normal, settings.Normal); err != nil {
			return err
		}
		if settings.Rain == nil {
			return nil
		}
		return addRateTable(ctx, q, companyID, actor, branchID, delivery.Rain, *settings.Rain)
	})
	if errors.Is(err, delivery.ErrEditConflict) || errors.Is(err, delivery.ErrBranchNotFound) {
		return err
	}
	if err != nil {
		return fmt.Errorf("store: guardar el tarifario de envío: %w", err)
	}
	return nil
}

// addRateTable guarda una tabla del tarifario con sus renglones, dentro de una transacción que ya declaró la empresa.
func addRateTable(ctx context.Context, q *sqlcgen.Queries, companyID, actor, branchID uuid.UUID, kind delivery.RateKind, t delivery.RateTable) error {
	id, err := q.AddDeliveryRateTable(ctx, sqlcgen.AddDeliveryRateTableParams{CompanyID: companyID, BranchID: branchID,
		Kind: string(kind), ExtraKmCents: t.ExtraKmCents, CreatedBy: idPtr(actor)})
	if err != nil {
		return err
	}
	for _, b := range t.Bands {
		if err := q.AddDeliveryRateBand(ctx, sqlcgen.AddDeliveryRateBandParams{CompanyID: companyID, BranchID: branchID, TableID: id,
			UpToKm: int32(b.UpToKm), PriceCents: b.PriceCents}); err != nil {
			return err
		}
	}
	return nil
}

// StartRain enciende la tarifa de lluvia desde now por los minutos de la sucursal; si ya estaba encendida, vuelve a
// contar. Devuelve delivery.ErrNoRainTable si la sucursal no tiene tabla de lluvia.
//
// La fila se lee con candado (FOR UPDATE): si alguien está guardando el tarifario, se espera a que termine y se usan sus
// minutos y sus tablas, no los de antes.
func (s *Store) StartRain(ctx context.Context, companyID, actor, branchID uuid.UUID, now time.Time) error {
	err := s.InCompany(ctx, companyID, func(q *sqlcgen.Queries) error {
		minutes, err := q.LockRainMinutes(ctx, sqlcgen.LockRainMinutesParams{CompanyID: companyID, BranchID: branchID})
		if errors.Is(err, pgx.ErrNoRows) {
			return delivery.ErrNoRainTable // Nunca se guardó el tarifario.
		}
		if err != nil {
			return err
		}
		has, err := q.HasRainTable(ctx, sqlcgen.HasRainTableParams{CompanyID: companyID, BranchID: branchID})
		if err != nil {
			return err
		}
		if !has {
			return delivery.ErrNoRainTable
		}
		return q.SetRainUntil(ctx, sqlcgen.SetRainUntilParams{RainUntil: ts(now.Add(time.Duration(minutes) * time.Minute)),
			ChangedBy: idPtr(actor), CompanyID: companyID, BranchID: branchID})
	})
	if errors.Is(err, delivery.ErrNoRainTable) {
		return err
	}
	if err != nil {
		return fmt.Errorf("store: encender la tarifa de lluvia: %w", err)
	}
	return nil
}

// StopRain apaga la tarifa de lluvia. Apagar lo apagado no cambia nada.
func (s *Store) StopRain(ctx context.Context, companyID, actor, branchID uuid.UUID) error {
	err := s.InCompany(ctx, companyID, func(q *sqlcgen.Queries) error {
		return q.SetRainUntil(ctx, sqlcgen.SetRainUntilParams{ChangedBy: idPtr(actor), CompanyID: companyID, BranchID: branchID})
	})
	if err != nil {
		return fmt.Errorf("store: apagar la tarifa de lluvia: %w", err)
	}
	return nil
}
