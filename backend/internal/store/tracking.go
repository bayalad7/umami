package store

import (
	"context" // Cancelación.
	"errors"  // errors.Is.
	"fmt"     // Mensajes con contexto.
	"time"    // La hora a la que empieza el día de la sucursal.

	"github.com/jackc/pgx/v5"        // pgx.ErrNoRows.
	"github.com/jackc/pgx/v5/pgtype" // Textos que pueden ser nulos.

	"github.com/bayalad7/umami/backend/internal/auth"
	"github.com/bayalad7/umami/backend/internal/ordering"
	"github.com/bayalad7/umami/backend/internal/store/sqlcgen"
	"github.com/bayalad7/umami/backend/internal/storefront"
)

// transferAccount arma la cuenta de tres columnas que vienen juntas; nil si la sucursal no tiene (LEFT JOIN sin fila).
func transferAccount(bank, holder, clabe pgtype.Text) *ordering.TransferAccount {
	if !clabe.Valid {
		return nil
	}
	return &ordering.TransferAccount{BankName: bank.String, HolderName: holder.String, CLABE: clabe.String}
}

// FindTracking busca el pedido de un enlace de seguimiento por su huella (auth.HashToken), sin saber de qué empresa es:
// primero pregunta la empresa, la sucursal y la orden con la única función que lo permite (open_tracking) y después lee lo
// que se enseña dentro de esa empresa, con RLS. Devuelve ordering.ErrTrackingNotFound si no existe. Si el enlace ya venció
// lo decide quien llama (Tracking.Expired).
func (s *Store) FindTracking(ctx context.Context, tokenHash string) (ordering.Tracking, error) {
	var found sqlcgen.OpenTrackingRow
	err := s.Global(func(q *sqlcgen.Queries) error {
		var err error
		found, err = q.OpenTracking(ctx, tokenHash)
		return err
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return ordering.Tracking{}, ordering.ErrTrackingNotFound
	}
	if err != nil {
		return ordering.Tracking{}, fmt.Errorf("store: buscar un enlace de seguimiento: %w", err)
	}

	var out ordering.Tracking
	err = s.InCompany(ctx, found.CompanyID, func(q *sqlcgen.Queries) error {
		o, err := q.GetTrackedOrder(ctx, sqlcgen.GetTrackedOrderParams{CompanyID: found.CompanyID, BranchID: found.BranchID, ID: found.OrderID})
		if err != nil {
			return err
		}
		b, err := q.GetTrackedBranch(ctx, sqlcgen.GetTrackedBranchParams{CompanyID: found.CompanyID, ID: found.BranchID})
		if err != nil {
			return err
		}
		out = ordering.Tracking{CompanyID: found.CompanyID, BranchID: found.BranchID, OrderID: found.OrderID,
			Order: ordering.Order{Folio: o.Folio, Status: ordering.Status(o.Status), Mode: ordering.Mode(o.ServiceMode),
				ScheduledFor: utcTimePtr(o.ScheduledFor), Currency: o.Currency, ItemsTotalCents: o.ItemsTotalCents, TotalCents: o.TotalCents,
				Payment:   ordering.Payment{Method: ordering.PaymentMethod(o.PaymentMethod.String), Timing: ordering.PaymentTiming(o.PaymentTiming.String)},
				CreatedAt: o.CreatedAt.Time.UTC()},
			DeliveryDate: o.DeliveryDate.Time, Revision: int(o.Version),
			Brand: storefront.Brand{Name: b.CompanyName, LogoURL: textPtr(b.LogoUrl), BrandColor: textPtr(b.BrandColor)},
			Branch: ordering.TrackedBranch{Name: b.Name, Address: textPtr(b.Address), Phone: textPtr(b.Phone), WhatsappPhone: textPtr(b.WhatsappPhone),
				Timezone: b.Timezone, DayStart: time.Duration(b.BusinessDayStartsAt.Microseconds) * time.Microsecond},
			Account: transferAccount(b.BankName, b.HolderName, b.Clabe)}
		if !b.ArchivedAt.Valid { // Una sucursal archivada ya no tiene página a la que volver.
			out.Branch.Slug = textPtr(b.Slug)
		}
		if o.DeliveryFeeCents.Valid {
			out.DeliveryFeeCents = &o.DeliveryFeeCents.Int64
		}
		out.Items, err = orderItems(ctx, q, found.CompanyID, found.BranchID, found.OrderID)
		if err != nil {
			return err
		}
		for i := range out.Items {
			out.Items[i].Notes = nil // Las escribió el cliente: quien reciba el enlace no tiene por qué leerlas.
		}
		return nil
	})
	if err != nil {
		return ordering.Tracking{}, fmt.Errorf("store: leer el pedido de un enlace de seguimiento: %w", err)
	}
	return out, nil
}

// OrderOfLink dice de qué pedido es un enlace de seguimiento, por su huella; false si de ninguno.
func (s *Store) OrderOfLink(ctx context.Context, tokenHash string) (auth.TicketOrder, bool, error) {
	var row sqlcgen.OpenTrackingRow
	err := s.Global(func(q *sqlcgen.Queries) error {
		var err error
		row, err = q.OpenTracking(ctx, tokenHash)
		return err
	})
	found, err := foundOrErr(err, "buscar el pedido de un enlace")
	return auth.TicketOrder{CompanyID: row.CompanyID, BranchID: row.BranchID, OrderID: row.OrderID}, found, err
}

// CustomerStatus es lo que ve el cliente de su pedido (ordering.Tracking.CustomerStatus) y su revisión, sin leer lo demás.
func (s *Store) CustomerStatus(ctx context.Context, order auth.TicketOrder) (string, int, error) {
	var t ordering.Tracking
	err := s.InCompany(ctx, order.CompanyID, func(q *sqlcgen.Queries) error {
		o, err := q.GetTrackedOrder(ctx, sqlcgen.GetTrackedOrderParams{CompanyID: order.CompanyID, BranchID: order.BranchID, ID: order.OrderID})
		t.Status, t.Payment.Timing, t.Revision = ordering.Status(o.Status), ordering.PaymentTiming(o.PaymentTiming.String), int(o.Version)
		return err
	})
	if err != nil {
		return "", 0, fmt.Errorf("store: leer el estado del pedido de un cliente: %w", err)
	}
	return string(t.CustomerStatus()), t.Revision, nil
}
