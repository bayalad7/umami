package store

import (
	"context"       // Cancelación.
	"encoding/json" // El antes y el después de la bitácora.
	"errors"        // errors.Is.
	"fmt"           // Mensajes con contexto.
	"slices"        // Quitar ids repetidos.
	"time"          // Instantes.

	"github.com/jackc/pgx/v5"        // pgx.ErrNoRows.
	"github.com/jackc/pgx/v5/pgtype" // Valores que pueden ser nulos.
	"uuid"

	"github.com/bayalad7/umami/backend/internal/auth"
	"github.com/bayalad7/umami/backend/internal/delivery"
	"github.com/bayalad7/umami/backend/internal/events"
	"github.com/bayalad7/umami/backend/internal/ordering"
	"github.com/bayalad7/umami/backend/internal/store/sqlcgen"
)

// Atender los pedidos (ADR-0035, sesión 1.5.2). Qué se puede hacer lo decide internal/ordering (Progress.Apply); aquí se lee el pedido
// con candado, se guarda lo que cambió y se deja su bitácora y sus eventos.

// ApplyToOrder hace una acción sobre un pedido y devuelve cómo queda. Todo va en una transacción: el pedido, sus artículos, su
// entrega, sus pagos, la autorización que gastó, la bitácora y los eventos. O queda todo o no queda nada.
//
// Cómo funciona con dos personas a la vez: LockOrder toma el candado de la fila («FOR UPDATE»). La segunda espera ahí hasta que la
// primera termina, y entonces lee el pedido como quedó. Si ya no se puede hacer lo que pidió, recibe ordering.ErrInvalidTransition:
// nadie confirma dos veces ni cobra dos veces.
//
// Devuelve los errores de ordering, *ordering.ApprovalRequiredError o auth.ErrApprovalInvalid.
func (s *Store) ApplyToOrder(ctx context.Context, c ordering.OrderCommand) (ordering.Progress, error) {
	var out ordering.Progress
	err := s.InCompanyEmitting(ctx, c.CompanyID, func(q *sqlcgen.Queries) ([]events.Event, error) {
		if _, err := q.LockOrder(ctx, sqlcgen.LockOrderParams{CompanyID: c.CompanyID, BranchID: c.BranchID, ID: c.OrderID}); err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return nil, ordering.ErrOrderNotFound
			}
			return nil, err
		}
		found, err := orderProgress(ctx, q, c.CompanyID, c.BranchID, []uuid.UUID{c.OrderID})
		if err != nil {
			return nil, err
		}
		before := found[c.OrderID]
		approvalID, err := useApproval(ctx, q, &c, before)
		if err != nil {
			return nil, err
		}
		change, err := before.Apply(c.Command)
		if err != nil {
			return nil, err
		}
		if err := saveChange(ctx, q, change); err != nil {
			return nil, err
		}
		if err := addAudit(ctx, q, c, change, approvalID); err != nil {
			return nil, err
		}
		out = change.After
		return change.Events, nil
	})
	if err != nil {
		return ordering.Progress{}, fmt.Errorf("store: %s en un pedido: %w", c.Action, err)
	}
	return out, nil
}

// useApproval gasta la autorización si la acción la pide y pone en c quién la dio. Devuelve cuál fue; nil si no hacía falta (y
// entonces, si se mandó un token, no se gasta).
func useApproval(ctx context.Context, q *sqlcgen.Queries, c *ordering.OrderCommand, before ordering.Progress) (*uuid.UUID, error) {
	need, err := before.ApprovalFor(c.Command)
	if err != nil || need == nil {
		return nil, err
	}
	if c.ApprovalToken == "" {
		return nil, &ordering.ApprovalRequiredError{Need: *need}
	}
	id, decidedBy, err := ConsumeApproval(ctx, q, auth.ApprovalUse{CompanyID: c.CompanyID, BranchID: c.BranchID, SessionID: c.SessionID,
		Token: c.ApprovalToken, Action: auth.ApprovalAction(need.Approval), Subject: &auth.ApprovalSubject{Type: "order", ID: c.OrderID},
		AmountCents: need.AmountCents}, c.Now)
	if err != nil {
		return nil, err
	}
	c.AuthorizedBy = &decidedBy
	return &id, nil
}

// saveChange guarda lo que cambió una acción.
func saveChange(ctx context.Context, q *sqlcgen.Queries, change ordering.Change) error {
	o, now := change.After, ts(change.Now)
	params := sqlcgen.SaveOrderProgressParams{CompanyID: o.CompanyID, BranchID: o.BranchID, ID: o.OrderID, Version: int32(change.Before.Revision),
		Status: string(o.Status), PaymentMethod: requiredText(string(o.Payment.Method)), PaymentTiming: requiredText(string(o.Payment.Timing)),
		TakenBy: o.TakenBy, ConfirmedAt: optionalTS(o.Steps.ConfirmedAt), ReleasedAt: optionalTS(o.ReleasedAt), ClosedAt: optionalTS(o.ClosedAt),
		EndedAt: optionalTS(o.Steps.EndedAt), EndedBy: o.EndedBy, Reason: nullableText(o.Reason), Now: now}
	if o.Promised != nil {
		params.PromisedFrom, params.PromisedTo = ts(o.Promised.From), ts(o.Promised.To)
	}
	saved, err := q.SaveOrderProgress(ctx, params)
	if err != nil {
		return err
	}
	if saved != 1 {
		return fmt.Errorf("la orden ya no está en la versión %d, aunque tenía candado", change.Before.Revision)
	}
	// Los artículos solo se tocan si avanzaron: cambiar la hora no es un cambio en ellos.
	if o.Kitchen != change.Before.Kitchen {
		if err := q.SaveOrderItemsProgress(ctx, sqlcgen.SaveOrderItemsProgressParams{CompanyID: o.CompanyID, BranchID: o.BranchID, OrderID: o.OrderID,
			Status: string(o.Kitchen), SentAt: optionalTS(o.SentAt), StartedAt: optionalTS(o.Steps.PreparingAt), ReadyAt: optionalTS(o.Steps.ReadyAt),
			DeliveredAt: optionalTS(o.Steps.DeliveredAt), Now: now}); err != nil {
			return err
		}
	}
	if d := o.Delivery; d != nil && d.Status != change.Before.Delivery.Status {
		if err := q.SaveDeliveryProgress(ctx, sqlcgen.SaveDeliveryProgressParams{CompanyID: o.CompanyID, BranchID: o.BranchID, ID: d.ID,
			Status: string(d.Status), Attempts: int32(d.Attempts), RequestedAt: optionalTS(d.RequestedAt), OutAt: optionalTS(o.Steps.OutAt),
			DeliveredAt: optionalTS(o.Steps.DeliveredAt), FailureReason: nullableText(d.FailureReason), Now: now}); err != nil {
			return err
		}
	}
	for _, p := range change.NewPayments {
		if err := q.AddPayment(ctx, sqlcgen.AddPaymentParams{CompanyID: o.CompanyID, BranchID: o.BranchID, OrderID: o.OrderID, ID: p.ID,
			Kind: string(p.Kind), Method: string(p.Method), Status: string(p.Status), AmountCents: p.AmountCents, DeliveryFeeCents: p.DeliveryFeeCents,
			ReceivedFrom: string(p.ReceivedFrom), ConfirmedBy: p.ConfirmedBy, ConfirmedAt: optionalTS(p.ConfirmedAt), CreatedAt: ts(p.CreatedAt)}); err != nil {
			return err
		}
	}
	for _, p := range change.ChangedPayments {
		if err := q.SavePayment(ctx, sqlcgen.SavePaymentParams{CompanyID: o.CompanyID, BranchID: o.BranchID, ID: p.ID, Status: string(p.Status),
			ConfirmedBy: p.ConfirmedBy, ConfirmedAt: optionalTS(p.ConfirmedAt), LastCheckedBy: p.LastCheckedBy, LastCheckedAt: optionalTS(p.LastCheckedAt),
			Now: now}); err != nil {
			return err
		}
	}
	return nil
}

// addAudit deja la acción en la bitácora, con el nombre de su evento principal.
func addAudit(ctx context.Context, q *sqlcgen.Queries, c ordering.OrderCommand, change ordering.Change, approvalID *uuid.UUID) error {
	before, after := change.Differences()
	// Son mapas con textos y números: convertirlos a JSON no puede fallar, pero el error se revisa como todos.
	beforeJSON, err := json.Marshal(before)
	if err != nil {
		return err
	}
	afterJSON, err := json.Marshal(after)
	if err != nil {
		return err
	}
	main := change.Events[0]
	entry := sqlcgen.AddAuditEntryParams{CompanyID: c.CompanyID, BranchID: &c.BranchID, ActorID: &c.ActorID, DeviceID: c.DeviceID, Action: string(main.Type),
		EntityType: string(main.Aggregate), EntityID: main.AggregateID, Before: beforeJSON, After: afterJSON, ApprovalID: approvalID,
		AuthorizedBy: change.AuthorizedBy, OccurredAt: ts(c.Now)}
	if c.Reason != "" {
		entry.Reason = requiredText(c.Reason)
	}
	if c.RequestID != "" {
		entry.RequestID = requiredText(c.RequestID)
	}
	return q.AddAuditEntry(ctx, entry)
}

// optionalTS convierte un instante que puede faltar; nil es NULL.
func optionalTS(t *time.Time) pgtype.Timestamptz {
	if t == nil {
		return pgtype.Timestamptz{}
	}
	return ts(*t)
}

// orderProgress lee cómo van unas órdenes de la sucursal, por id. Una que no existe no está en el resultado.
func orderProgress(ctx context.Context, q *sqlcgen.Queries, companyID, branchID uuid.UUID, orderIDs []uuid.UUID) (map[uuid.UUID]ordering.Progress, error) {
	rows, err := q.ListOrderProgress(ctx, sqlcgen.ListOrderProgressParams{CompanyID: companyID, BranchID: branchID, OrderIds: orderIDs})
	if err != nil {
		return nil, err
	}
	payments, err := q.ListOrderPayments(ctx, sqlcgen.ListOrderPaymentsParams{CompanyID: companyID, BranchID: branchID, OrderIds: orderIDs})
	if err != nil {
		return nil, err
	}
	paymentsOf := map[uuid.UUID][]ordering.OrderPayment{}
	for _, p := range payments {
		paymentsOf[p.OrderID] = append(paymentsOf[p.OrderID], ordering.OrderPayment{ID: p.ID, Kind: ordering.PaymentKind(p.Kind),
			Method: ordering.PaymentMethod(p.Method), Status: ordering.PaymentStatus(p.Status), AmountCents: p.AmountCents, DeliveryFeeCents: p.DeliveryFeeCents,
			ReceivedFrom: ordering.Payer(p.ReceivedFrom), CreatedAt: p.CreatedAt.Time.UTC(), ConfirmedBy: p.ConfirmedBy, ConfirmedAt: utcTimePtr(p.ConfirmedAt),
			LastCheckedBy: p.LastCheckedBy, LastCheckedAt: utcTimePtr(p.LastCheckedAt)})
	}
	out := make(map[uuid.UUID]ordering.Progress, len(rows))
	for _, r := range rows {
		p := ordering.Progress{CompanyID: companyID, BranchID: branchID, OrderID: r.ID, Folio: r.Folio, Channel: r.Channel, Revision: int(r.Version),
			Status: ordering.Status(r.Status), Mode: ordering.Mode(r.ServiceMode), Kitchen: ordering.KitchenStatus(r.KitchenStatus.String),
			Payment:         ordering.Payment{Method: ordering.PaymentMethod(r.PaymentMethod.String), Timing: ordering.PaymentTiming(r.PaymentTiming.String)},
			ItemsTotalCents: r.ItemsTotalCents, TakenBy: r.TakenBy, Reason: textPtr(r.Reason), EndedBy: r.EndedBy,
			Steps: ordering.Steps{ConfirmedAt: utcTimePtr(r.ConfirmedAt), PreparingAt: utcTimePtr(r.StartedAt), ReadyAt: utcTimePtr(r.ReadyAt),
				OutAt: utcTimePtr(r.OutAt), DeliveredAt: utcTimePtr(r.DeliveredAt), EndedAt: utcTimePtr(r.EndedAt)},
			SentAt: utcTimePtr(r.SentAt), ReleasedAt: utcTimePtr(r.ReleasedAt), ClosedAt: utcTimePtr(r.ClosedAt), Payments: paymentsOf[r.ID]}
		if r.DeliveryFeeCents.Valid {
			p.DeliveryFeeCents = &r.DeliveryFeeCents.Int64
		}
		if r.PromisedFrom.Valid {
			p.Promised = &ordering.TimeRange{From: r.PromisedFrom.Time.UTC(), To: r.PromisedTo.Time.UTC()}
		}
		if r.DeliveryID != nil {
			p.Delivery = &ordering.DeliveryProgress{ID: *r.DeliveryID, Status: ordering.DeliveryStatus(r.DeliveryStatus.String),
				Attempts: int(r.Attempts.Int32), RequestedAt: utcTimePtr(r.RequestedAt), FailureReason: textPtr(r.FailureReason)}
		}
		out[r.ID] = p
	}
	return out, nil
}

// ListOrders son los pedidos de una sucursal para el panel, del más nuevo al más viejo, y si hay más después.
func (s *Store) ListOrders(ctx context.Context, companyID, branchID uuid.UUID, page ordering.OrderPage) (orders []ordering.StaffOrder, more bool, err error) {
	err = s.InCompany(ctx, companyID, func(q *sqlcgen.Queries) error {
		var ids []uuid.UUID
		var err error
		limit := int32(page.Limit + 1) // Uno de más: si llega, hay otra página.
		if page.DeliveryDate == nil {
			ids, err = q.ListLiveOrderIDs(ctx, sqlcgen.ListLiveOrderIDsParams{CompanyID: companyID, BranchID: branchID, BeforeID: page.Before, MaxRows: limit})
		} else {
			ids, err = q.ListOrderIDsOnDay(ctx, sqlcgen.ListOrderIDsOnDayParams{CompanyID: companyID, BranchID: branchID,
				DeliveryDate: pgtype.Date{Time: *page.DeliveryDate, Valid: true}, BeforeID: page.Before, MaxRows: limit})
		}
		if err != nil {
			return err
		}
		if more = len(ids) > page.Limit; more {
			ids = ids[:page.Limit]
		}
		orders, err = staffOrders(ctx, q, companyID, branchID, ids)
		return err
	})
	if err != nil {
		return nil, false, fmt.Errorf("store: leer los pedidos: %w", err)
	}
	return orders, more, nil
}

// FindOrder es un pedido completo de la sucursal; ordering.ErrOrderNotFound si no es de ella.
func (s *Store) FindOrder(ctx context.Context, companyID, branchID, orderID uuid.UUID) (ordering.StaffOrder, error) {
	var found []ordering.StaffOrder
	err := s.InCompany(ctx, companyID, func(q *sqlcgen.Queries) error {
		var err error
		found, err = staffOrders(ctx, q, companyID, branchID, []uuid.UUID{orderID})
		return err
	})
	if err != nil {
		return ordering.StaffOrder{}, fmt.Errorf("store: leer un pedido: %w", err)
	}
	if len(found) == 0 {
		return ordering.StaffOrder{}, ordering.ErrOrderNotFound
	}
	return found[0], nil
}

// staffOrders arma los pedidos completos de unos ids, en ese orden. Son siempre las mismas consultas, sean uno o cien pedidos.
func staffOrders(ctx context.Context, q *sqlcgen.Queries, companyID, branchID uuid.UUID, ids []uuid.UUID) ([]ordering.StaffOrder, error) {
	out := []ordering.StaffOrder{}
	if len(ids) == 0 {
		return out, nil
	}
	progress, err := orderProgress(ctx, q, companyID, branchID, ids)
	if err != nil {
		return nil, err
	}
	items, err := orderItems(ctx, q, companyID, branchID, ids)
	if err != nil {
		return nil, err
	}
	rows, err := q.ListStaffOrders(ctx, sqlcgen.ListStaffOrdersParams{CompanyID: companyID, BranchID: branchID, OrderIds: ids})
	if err != nil {
		return nil, err
	}
	names, err := peopleNames(ctx, q, progress)
	if err != nil {
		return nil, err
	}
	for _, r := range rows {
		o := ordering.StaffOrder{Progress: progress[r.ID], CreatedAt: r.CreatedAt.Time.UTC(), DeliveryDate: r.DeliveryDate.Time,
			ScheduledFor: utcTimePtr(r.ScheduledFor), Timezone: r.Timezone, PrepMinutes: ordering.DefaultSettings().PrepMinutes,
			CustomerName: r.CustomerName.String, CustomerPhone: r.CustomerPhone.String, Notes: textPtr(r.Notes), Currency: r.Currency,
			TotalCents: r.TotalCents, Items: items[r.ID], Names: names}
		if r.PrepMinutes.Valid { // Sin fila de configuración valen los valores de fábrica.
			o.PrepMinutes = int(r.PrepMinutes.Int32)
		}
		if r.AddressText.Valid {
			if o.Address, err = deliveryAddress(r); err != nil {
				return nil, err
			}
		}
		out = append(out, o)
	}
	// La base no promete el orden de un ANY: se deja el de ids.
	at := make(map[uuid.UUID]int, len(ids))
	for i, id := range ids {
		at[id] = i
	}
	slices.SortFunc(out, func(a, b ordering.StaffOrder) int { return at[a.OrderID] - at[b.OrderID] })
	return out, nil
}

// deliveryAddress convierte el domicilio de una fila.
func deliveryAddress(r sqlcgen.ListStaffOrdersRow) (*ordering.DeliveryAddress, error) {
	a := &ordering.DeliveryAddress{Text: r.AddressText.String, References: textPtr(r.AddressReferences), DistanceM: intPtr(r.DistanceM), ChargedKm: intPtr(r.ChargedKm)}
	if r.RateKind.Valid {
		a.Rate = new(delivery.RateKind(r.RateKind.String))
	}
	if r.AddressLat.Valid { // El punto viene completo o no viene (deliveries_location_check).
		lat, err := r.AddressLat.Float64Value()
		if err != nil {
			return nil, err
		}
		lng, err := r.AddressLng.Float64Value()
		if err != nil {
			return nil, err
		}
		a.Location = &delivery.Point{Lat: lat.Float64, Lng: lng.Float64}
	}
	return a, nil
}

// intPtr convierte un entero que puede ser nulo.
func intPtr(n pgtype.Int4) *int {
	if !n.Valid {
		return nil
	}
	return new(int(n.Int32))
}

// peopleNames lee los nombres de quienes atendieron unos pedidos y confirmaron sus pagos.
func peopleNames(ctx context.Context, q *sqlcgen.Queries, orders map[uuid.UUID]ordering.Progress) (map[uuid.UUID]string, error) {
	var ids []uuid.UUID
	add := func(id *uuid.UUID) {
		if id != nil && !slices.Contains(ids, *id) {
			ids = append(ids, *id)
		}
	}
	for _, o := range orders {
		add(o.TakenBy)
		for _, p := range o.Payments {
			add(p.ConfirmedBy)
		}
	}
	names := map[uuid.UUID]string{}
	rows, err := q.ListUserNames(ctx, ids)
	if err != nil {
		return nil, err
	}
	for _, r := range rows {
		names[r.ID] = r.Name
	}
	return names, nil
}
