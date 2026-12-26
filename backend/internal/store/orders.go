package store

import (
	"context" // Cancelación.
	"errors"  // errors.Is.
	"fmt"     // Mensajes con contexto.

	"github.com/jackc/pgx/v5"        // pgx.ErrNoRows.
	"github.com/jackc/pgx/v5/pgtype" // Valores que pueden ser nulos.
	"uuid"

	"github.com/bayalad7/umami/backend/internal/delivery"
	"github.com/bayalad7/umami/backend/internal/events"
	"github.com/bayalad7/umami/backend/internal/ordering"
	"github.com/bayalad7/umami/backend/internal/store/sqlcgen"
)

// Las órdenes en línea (ADR-0030, sesión 1.4.3). Si un pedido se acepta lo decide internal/ordering; aquí se guarda
// completo, en una sola transacción, y se vuelve a leer.

// La línea no hace nada al correr: pide al compilador que revise que *Store cumple ordering.Repository.
var _ ordering.Repository = (*Store)(nil)

// requiredText convierte un texto obligatorio al tipo de una columna que puede ser nula.
func requiredText(s string) pgtype.Text { return pgtype.Text{String: s, Valid: true} }

// OrderByKey busca la orden que creó una llave de idempotencia en la sucursal, con la huella de su petición. Devuelve
// ordering.ErrNoOrder si ninguna la usó (o si la sucursal es de otra empresa).
func (s *Store) OrderByKey(ctx context.Context, companyID, branchID uuid.UUID, key string) (ordering.Order, string, error) {
	var order ordering.Order
	var hash string
	err := s.InCompany(ctx, companyID, func(q *sqlcgen.Queries) error {
		var err error
		order, hash, err = orderByKey(ctx, q, companyID, branchID, key)
		return err
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return ordering.Order{}, "", ordering.ErrNoOrder
	}
	if err != nil {
		return ordering.Order{}, "", fmt.Errorf("store: buscar la orden de una llave: %w", err)
	}
	return order, hash, nil
}

// orderByKey lee la orden con sus artículos y opciones dentro de una transacción que ya declaró la empresa.
func orderByKey(ctx context.Context, q *sqlcgen.Queries, companyID, branchID uuid.UUID, key string) (ordering.Order, string, error) {
	row, err := q.GetOrderByKey(ctx, sqlcgen.GetOrderByKeyParams{CompanyID: companyID, BranchID: branchID, IdempotencyKey: key})
	if err != nil {
		return ordering.Order{}, "", err
	}
	out := ordering.Order{Folio: row.Folio, Status: ordering.Status(row.Status), Mode: ordering.Mode(row.ServiceMode),
		ScheduledFor: utcTimePtr(row.ScheduledFor), Notes: textPtr(row.Notes), Currency: row.Currency,
		Payment:         ordering.Payment{Method: ordering.PaymentMethod(row.PaymentMethod.String), Timing: ordering.PaymentTiming(row.PaymentTiming.String)},
		ItemsTotalCents: row.ItemsTotalCents, TotalCents: row.TotalCents, CreatedAt: row.CreatedAt.Time.UTC()}
	if row.DeliveryFeeCents.Valid {
		out.DeliveryFeeCents = &row.DeliveryFeeCents.Int64
	}
	items, err := orderItems(ctx, q, companyID, branchID, []uuid.UUID{row.ID})
	if err != nil {
		return ordering.Order{}, "", err
	}
	out.Items = items[row.ID]
	return out, row.RequestHash.String, nil
}

// orderItems lee los artículos de unas órdenes con sus opciones, en su orden, por orden. Una lista de pedidos se lee con las mismas
// dos consultas que un solo pedido.
func orderItems(ctx context.Context, q *sqlcgen.Queries, companyID, branchID uuid.UUID, orderIDs []uuid.UUID) (map[uuid.UUID][]ordering.OrderItem, error) {
	items, err := q.ListOrderItems(ctx, sqlcgen.ListOrderItemsParams{CompanyID: companyID, BranchID: branchID, OrderIds: orderIDs})
	if err != nil {
		return nil, err
	}
	options, err := q.ListOrderItemOptions(ctx, sqlcgen.ListOrderItemOptionsParams{CompanyID: companyID, BranchID: branchID, OrderIds: orderIDs})
	if err != nil {
		return nil, err
	}
	optionsOf := map[uuid.UUID][]ordering.OrderOption{}
	for _, o := range options {
		optionsOf[o.OrderItemID] = append(optionsOf[o.OrderItemID], ordering.OrderOption{GroupName: o.GroupName, OptionName: o.OptionName, Quantity: int(o.Quantity)})
	}
	out := map[uuid.UUID][]ordering.OrderItem{}
	for _, it := range items {
		out[it.OrderID] = append(out[it.OrderID], ordering.OrderItem{ProductName: it.ProductName, VariantName: it.VariantName, Quantity: int(it.Quantity),
			UnitPriceCents: it.UnitPriceCents, LineTotalCents: it.LineTotalCents, Notes: textPtr(it.Notes), Options: optionsOf[it.ID]})
	}
	return out, nil
}

// CreateOnlineOrder guarda una orden de la web ya revisada (O1 de estados.md): toma el folio del día y escribe la orden,
// su domicilio, sus artículos en draft, las opciones y los impuestos de cada uno, y su evento order.received, con el que las
// pantallas se enteran (ADR-0034). O queda todo o no queda nada.
//
// Si otra petición ya usó la llave en la sucursal, devuelve ordering.ErrKeyTaken. Cómo se da cuenta: las dos piden folio
// y la segunda espera a la primera en el candado del contador; cuando le toca, el índice único de la llave la rechaza,
// la transacción se deshace y su número de folio no se gasta. Si lo repetido es el enlace de seguimiento, devuelve
// ordering.ErrTrackingTaken.
func (s *Store) CreateOnlineOrder(ctx context.Context, o ordering.NewOrder) (ordering.Order, error) {
	var out ordering.Order
	err := s.InCompanyEmitting(ctx, o.CompanyID, func(q *sqlcgen.Queries) ([]events.Event, error) {
		branch, err := q.GetBranch(ctx, sqlcgen.GetBranchParams{CompanyID: o.CompanyID, ID: o.BranchID})
		if err != nil {
			return nil, err
		}
		received := pgtype.Date{Time: o.BusinessDate, Valid: true}
		number, err := q.NextFolio(ctx, sqlcgen.NextFolioParams{CompanyID: o.CompanyID, BranchID: o.BranchID, BusinessDate: received})
		if err != nil {
			return nil, err
		}
		params := sqlcgen.CreateOnlineOrderParams{CompanyID: o.CompanyID, BranchID: o.BranchID,
			Folio: ordering.Folio(branch.FolioPrefix, o.BusinessDate, int(number)), BusinessDate: received,
			DeliveryDate: pgtype.Date{Time: o.DeliveryDate, Valid: true}, ServiceMode: string(o.Mode),
			PaymentMethod: requiredText(string(o.Payment.Method)), PaymentTiming: requiredText(string(o.Payment.Timing)),
			CustomerName: requiredText(o.CustomerName), CustomerPhone: requiredText(o.Phone.Text), CustomerPhoneKey: requiredText(o.Phone.Key),
			Notes: nullableText(o.Notes), Currency: o.Currency, ItemsTotalCents: o.ItemsTotalCents, TotalCents: o.TotalCents(),
			MenuVersion: int32(o.MenuVersion), IdempotencyKey: requiredText(o.Key), RequestHash: requiredText(o.Hash), TrackingTokenHash: requiredText(o.TrackingHash), CreatedAt: ts(o.CreatedAt)}
		if o.ScheduledFor != nil {
			params.ScheduledFor = ts(*o.ScheduledFor)
		}
		if o.DeliveryFeeCents != nil {
			params.DeliveryFeeCents = pgtype.Int8{Int64: *o.DeliveryFeeCents, Valid: true}
		}
		orderID, err := q.CreateOnlineOrder(ctx, params)
		if err != nil {
			return nil, err
		}
		if o.Address != nil {
			to := sqlcgen.CreateDeliveryParams{CompanyID: o.CompanyID, BranchID: o.BranchID, OrderID: orderID,
				AddressText: o.Address.Text, AddressReferences: nullableText(o.Address.References)}
			if p := o.Address.Location; p != nil {
				to.AddressLat, to.AddressLng = pgtype.Float8{Float64: p.Lat, Valid: true}, pgtype.Float8{Float64: p.Lng, Valid: true}
			}
			// De dónde salió el envío. Si la sucursal no tiene tarifario no hubo cálculo: queda nulo.
			if d := o.Delivery; d != nil && d.Pending != delivery.NotConfigured {
				to.DistanceM, to.ChargedKm, to.RateKind = optionalInt(&d.DistanceM), optionalInt(&d.ChargedKm), requiredText(string(d.Rate))
			}
			if err := q.CreateDelivery(ctx, to); err != nil {
				return nil, err
			}
		}
		for i, line := range o.Lines {
			itemID, err := q.AddOrderItem(ctx, sqlcgen.AddOrderItemParams{CompanyID: o.CompanyID, BranchID: o.BranchID, OrderID: orderID,
				Seq: int32(i + 1), ProductID: line.ProductID, VariantID: line.VariantID, ProductName: line.ProductName, VariantName: line.VariantName,
				Quantity: int32(line.Quantity), UnitPriceCents: line.UnitPriceCents, LineTotalCents: line.LineTotalCents,
				PriceRuleID: line.RuleID, Notes: nullableText(o.Items[i].Notes)})
			if err != nil {
				return nil, err
			}
			for j, opt := range line.Options {
				if err := q.AddOrderItemOption(ctx, sqlcgen.AddOrderItemOptionParams{CompanyID: o.CompanyID, BranchID: o.BranchID, OrderItemID: itemID,
					GroupID: opt.GroupID, OptionID: opt.OptionID, Seq: int32(j + 1), GroupName: opt.GroupName, OptionName: opt.OptionName,
					Quantity: int32(opt.Quantity), PriceDeltaCents: opt.PriceDeltaCents}); err != nil {
					return nil, err
				}
			}
			if err := q.CopyOrderItemTaxes(ctx, sqlcgen.CopyOrderItemTaxesParams{CompanyID: o.CompanyID, BranchID: o.BranchID, OrderItemID: itemID}); err != nil {
				return nil, err
			}
		}
		// Se responde lo que quedó guardado, leído igual que en un reintento: las dos respuestas no pueden ser distintas.
		if out, _, err = orderByKey(ctx, q, o.CompanyID, o.BranchID, o.Key); err != nil {
			return nil, err
		}
		return []events.Event{ordering.ReceivedEvent(orderID, o.BranchID, out.Folio, o.Mode, o.CreatedAt)}, nil
	})
	if code, constraint := pgError(err); code == "23505" {
		switch constraint {
		case "orders_idempotency_key":
			return ordering.Order{}, ordering.ErrKeyTaken
		case "orders_tracking_token_key":
			return ordering.Order{}, ordering.ErrTrackingTaken
		}
	}
	if err != nil {
		return ordering.Order{}, fmt.Errorf("store: guardar la orden: %w", err)
	}
	return out, nil
}
