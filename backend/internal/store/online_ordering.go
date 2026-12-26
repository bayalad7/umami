package store

import (
	"context" // Cancelación.
	"errors"  // errors.Is.
	"fmt"     // Mensajes con contexto.
	"time"    // Días de operación y horas.

	"github.com/jackc/pgx/v5"        // pgx.ErrNoRows.
	"github.com/jackc/pgx/v5/pgtype" // Horas, fechas y textos que pueden ser nulos.
	"uuid"

	"github.com/bayalad7/umami/backend/internal/ordering"
	"github.com/bayalad7/umami/backend/internal/store/sqlcgen"
)

// La configuración de los pedidos en línea de una sucursal (CU-025, ADR-0030, sesión 1.4.3): horarios, hora de corte,
// formas de pago, la pausa y los días cerrados. Qué horas se ofrecen con eso lo calcula internal/ordering.

// pgTime convierte una hora del reloj al time de PostgreSQL: microsegundos desde la medianoche.
func pgTime(t ordering.LocalTime) pgtype.Time {
	return pgtype.Time{Microseconds: time.Duration(t).Microseconds(), Valid: true}
}

// localTime es lo contrario de pgTime.
func localTime(t pgtype.Time) ordering.LocalTime {
	return ordering.LocalTime(time.Duration(t.Microseconds) * time.Microsecond)
}

// LoadOnlineOrdering lee la configuración de una sucursal con sus días cerrados desde el día de operación from. Una
// sucursal que nunca se configuró trae los valores de fábrica, sin horarios.
func (s *Store) LoadOnlineOrdering(ctx context.Context, companyID, branchID uuid.UUID, from time.Time) (ordering.Config, error) {
	var out ordering.Config
	err := s.InCompany(ctx, companyID, func(q *sqlcgen.Queries) error {
		var err error
		out, err = loadOnlineOrdering(ctx, q, companyID, branchID, from)
		return err
	})
	if err != nil {
		return ordering.Config{}, fmt.Errorf("store: leer los pedidos en línea de la sucursal: %w", err)
	}
	return out, nil
}

// loadOnlineOrdering es LoadOnlineOrdering dentro de una transacción que ya declaró la empresa.
func loadOnlineOrdering(ctx context.Context, q *sqlcgen.Queries, companyID, branchID uuid.UUID, from time.Time) (ordering.Config, error) {
	out := ordering.Config{Settings: ordering.DefaultSettings()}
	row, err := q.GetBranchOrderingSettings(ctx, sqlcgen.GetBranchOrderingSettingsParams{CompanyID: companyID, BranchID: branchID})
	switch {
	case errors.Is(err, pgx.ErrNoRows): // Nunca se guardó: se quedan los valores de fábrica.
	case err != nil:
		return out, err
	default:
		out.Paused, out.Version = row.OnlineOrdersPaused, int(row.OnlineVersion)
		out.PrepMinutes, out.MaxDaysAhead = int(row.PrepMinutes), int(row.MaxDaysAhead)
		if row.OnlineCutoffTime.Valid {
			cutoff := localTime(row.OnlineCutoffTime)
			out.Cutoff = &cutoff
		}
		out.WhatsappPhone = textPtr(row.WhatsappPhone)
		out.TransferAccount = transferAccount(row.BankName, row.HolderName, row.Clabe)
	}
	options, err := q.ListPaymentOptions(ctx, sqlcgen.ListPaymentOptionsParams{CompanyID: companyID, BranchID: branchID})
	if err != nil {
		return out, err
	}
	for _, o := range options {
		out.PaymentOptions = append(out.PaymentOptions, ordering.PaymentOption{Mode: ordering.Mode(o.ServiceMode),
			Method: ordering.PaymentMethod(o.Method), Timing: ordering.PaymentTiming(o.Timing)})
	}
	hours, err := q.ListServiceHours(ctx, sqlcgen.ListServiceHoursParams{CompanyID: companyID, BranchID: branchID})
	if err != nil {
		return out, err
	}
	for _, h := range hours {
		out.Hours = append(out.Hours, ordering.Hours{Weekday: time.Weekday(h.Weekday), Mode: ordering.Mode(h.ServiceMode),
			StartsAt: localTime(h.StartsAt), EndsAt: localTime(h.EndsAt), SlotMinutes: int(h.SlotMinutes)})
	}
	closed, err := q.ListClosedDays(ctx, sqlcgen.ListClosedDaysParams{CompanyID: companyID, BranchID: branchID,
		FromDay: pgtype.Date{Time: from, Valid: true}})
	if err != nil {
		return out, err
	}
	for _, d := range closed {
		out.ClosedDays = append(out.ClosedDays, ordering.ClosedDay{Day: d.Day.Time, Reason: textPtr(d.Reason)})
	}
	return out, nil
}

// SaveOnlineOrdering reemplaza la configuración de una sucursal (PUT …/online-ordering), ya revisada con
// ordering.Settings.Validate. readVersion es la versión que leyó la pantalla: si alguien guardó después, devuelve
// ordering.ErrEditConflict y no cambia nada.
//
// Cómo funciona: el UPDATE de branch_settings solo cambia la fila si su versión sigue siendo la leída, y la deja con
// candado hasta el final de la transacción. Quien guarda al mismo tiempo espera ahí, ve la versión nueva y recibe el
// conflicto. Los horarios anteriores se archivan (nada se borra) y se escriben los nuevos.
func (s *Store) SaveOnlineOrdering(ctx context.Context, companyID, actor, branchID uuid.UUID, readVersion int, settings ordering.Settings) error {
	err := s.InCompany(ctx, companyID, func(q *sqlcgen.Queries) error {
		if err := q.EnsureBranchSettings(ctx, sqlcgen.EnsureBranchSettingsParams{CompanyID: companyID, BranchID: branchID, UpdatedBy: idPtr(actor)}); err != nil {
			return err
		}
		var cutoff pgtype.Time // El valor cero no es válido: se guarda como NULL (sin corte).
		if settings.Cutoff != nil {
			cutoff = pgTime(*settings.Cutoff)
		}
		n, err := q.SaveBranchOrderingSettings(ctx, sqlcgen.SaveBranchOrderingSettingsParams{OnlineCutoffTime: cutoff,
			PrepMinutes: int32(settings.PrepMinutes), MaxDaysAhead: int32(settings.MaxDaysAhead), WhatsappPhone: nullableText(settings.WhatsappPhone), UpdatedBy: idPtr(actor),
			CompanyID: companyID, BranchID: branchID, ReadVersion: int32(readVersion)})
		if err != nil {
			return err
		}
		if n == 0 {
			return ordering.ErrEditConflict
		}
		if err := saveTransferAccount(ctx, q, companyID, branchID, idPtr(actor), settings.TransferAccount); err != nil {
			return err
		}
		if err := q.ArchivePaymentOptions(ctx, sqlcgen.ArchivePaymentOptionsParams{CompanyID: companyID, BranchID: branchID}); err != nil {
			return err
		}
		for _, o := range settings.PaymentOptions {
			if err := q.AddPaymentOption(ctx, sqlcgen.AddPaymentOptionParams{CompanyID: companyID, BranchID: branchID,
				ServiceMode: string(o.Mode), Method: string(o.Method), Timing: string(o.Timing), CreatedBy: idPtr(actor)}); err != nil {
				return err
			}
		}
		if err := q.ArchiveServiceHours(ctx, sqlcgen.ArchiveServiceHoursParams{CompanyID: companyID, BranchID: branchID}); err != nil {
			return err
		}
		for _, h := range settings.Hours {
			if err := q.AddServiceHours(ctx, sqlcgen.AddServiceHoursParams{CompanyID: companyID, BranchID: branchID,
				Weekday: int16(h.Weekday), ServiceMode: string(h.Mode), StartsAt: pgTime(h.StartsAt), EndsAt: pgTime(h.EndsAt),
				SlotMinutes: int32(h.SlotMinutes), CreatedBy: idPtr(actor)}); err != nil {
				return err
			}
		}
		return nil
	})
	if errors.Is(err, ordering.ErrEditConflict) {
		return err
	}
	if err != nil {
		return fmt.Errorf("store: guardar los pedidos en línea de la sucursal: %w", err)
	}
	return nil
}

// saveTransferAccount deja a como la cuenta vigente de la sucursal; nil la quita. Una distinta archiva la anterior, con
// quién lo hizo; guardar la misma no cambia nada. No hacen falta más candados: quien llama ya tiene el de branch_settings.
func saveTransferAccount(ctx context.Context, q *sqlcgen.Queries, companyID, branchID uuid.UUID, actor *uuid.UUID, a *ordering.TransferAccount) error {
	other := sqlcgen.ArchiveOtherTransferAccountParams{Actor: actor, CompanyID: companyID, BranchID: branchID}
	if a != nil {
		other.BankName, other.HolderName, other.Clabe = requiredText(a.BankName), requiredText(a.HolderName), requiredText(a.CLABE)
	}
	if err := q.ArchiveOtherTransferAccount(ctx, other); err != nil || a == nil {
		return err
	}
	return q.AddTransferAccount(ctx, sqlcgen.AddTransferAccountParams{CompanyID: companyID, BranchID: branchID,
		BankName: a.BankName, HolderName: a.HolderName, Clabe: a.CLABE, CreatedBy: actor})
}

// SetOnlineOrdersPaused pausa (true) o reanuda (false) los pedidos en línea de una sucursal. Repetirlo no cambia nada.
func (s *Store) SetOnlineOrdersPaused(ctx context.Context, companyID, actor, branchID uuid.UUID, paused bool) error {
	err := s.InCompany(ctx, companyID, func(q *sqlcgen.Queries) error {
		if err := q.EnsureBranchSettings(ctx, sqlcgen.EnsureBranchSettingsParams{CompanyID: companyID, BranchID: branchID, UpdatedBy: idPtr(actor)}); err != nil {
			return err
		}
		return q.SetOnlineOrdersPaused(ctx, sqlcgen.SetOnlineOrdersPausedParams{Paused: paused, UpdatedBy: idPtr(actor), CompanyID: companyID, BranchID: branchID})
	})
	if err != nil {
		return fmt.Errorf("store: pausar o reanudar los pedidos en línea: %w", err)
	}
	return nil
}

// CloseDay cierra un día de operación de una sucursal, con su motivo (o nil); si ya estaba cerrado, cambia el motivo.
func (s *Store) CloseDay(ctx context.Context, companyID, actor, branchID uuid.UUID, day ordering.ClosedDay) error {
	err := s.InCompany(ctx, companyID, func(q *sqlcgen.Queries) error {
		return q.CloseDay(ctx, sqlcgen.CloseDayParams{CompanyID: companyID, BranchID: branchID,
			Day: pgtype.Date{Time: day.Day, Valid: true}, Reason: nullableText(day.Reason), Actor: idPtr(actor)})
	})
	if err != nil {
		return fmt.Errorf("store: cerrar un día: %w", err)
	}
	return nil
}

// ReopenDay vuelve a abrir un día cerrado (la fila se archiva). ordering.ErrDayNotClosed si no estaba cerrado.
func (s *Store) ReopenDay(ctx context.Context, companyID, actor, branchID uuid.UUID, day time.Time) error {
	err := s.InCompany(ctx, companyID, func(q *sqlcgen.Queries) error {
		n, err := q.ReopenDay(ctx, sqlcgen.ReopenDayParams{CompanyID: companyID, BranchID: branchID, Day: pgtype.Date{Time: day, Valid: true}, Actor: idPtr(actor)})
		if err == nil && n == 0 {
			return ordering.ErrDayNotClosed
		}
		return err
	})
	if errors.Is(err, ordering.ErrDayNotClosed) {
		return err
	}
	if err != nil {
		return fmt.Errorf("store: abrir un día cerrado: %w", err)
	}
	return nil
}
