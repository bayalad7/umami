package store

import (
	"context"       // Cancelación.
	"encoding/json" // Los datos del evento.
	"fmt"           // Mensajes con contexto y el texto del aviso.

	"uuid" // Ids.

	"github.com/bayalad7/umami/backend/internal/events"
	"github.com/bayalad7/umami/backend/internal/store/sqlcgen"
)

// Los eventos en tiempo real (ADR-0034, migración 00019): se guardan en la misma transacción que el cambio que cuentan.

// InCompanyEmitting es InCompany para un cambio que las pantallas tienen que saber: fn hace el cambio y devuelve sus
// eventos, y aquí se numeran, se guardan y se avisa, todo en la misma transacción. Si algo falla no queda ni el cambio ni
// el evento.
//
// Por qué los eventos se devuelven y no se guardan dentro de fn: darles número toma el candado del contador de la empresa,
// que dura hasta el final de la transacción. Tiene que ser lo último por dos razones:
//   - Dos cambios de la misma empresa solo se esperan ese instante, y no lo que tarde cada uno.
//   - No se pueden trabar. Si una transacción tomara el contador y después una orden, y otra tomara la orden y después el
//     contador, cada una esperaría a la otra para siempre (PostgreSQL cancelaría una).
//
// Con esta forma no hay manera de hacerlo antes.
func (s *Store) InCompanyEmitting(ctx context.Context, companyID uuid.UUID, fn func(q *sqlcgen.Queries) ([]events.Event, error)) error {
	return s.InCompany(ctx, companyID, func(q *sqlcgen.Queries) error {
		pending, err := fn(q)
		if err != nil {
			return err
		}
		return appendEvents(ctx, q, companyID, pending)
	})
}

// appendEvents numera y guarda los eventos, en su orden, y deja listo un solo aviso con el último número. Sin eventos no
// hace nada: una transacción que no cambió nada no toma el candado.
func appendEvents(ctx context.Context, q *sqlcgen.Queries, companyID uuid.UUID, pending []events.Event) error {
	var last int64
	for _, e := range pending {
		data, err := json.Marshal(e.Data)
		if err != nil {
			return fmt.Errorf("store: convertir a JSON el evento %s: %w", e.Type, err)
		}
		if last, err = q.NextEventSeq(ctx, companyID); err != nil {
			return fmt.Errorf("store: numerar el evento %s: %w", e.Type, err)
		}
		if err := q.AddEvent(ctx, sqlcgen.AddEventParams{CompanyID: companyID, Seq: last, BranchID: e.BranchID, Type: string(e.Type),
			AggregateType: string(e.Aggregate), AggregateID: e.AggregateID, Version: events.Version, ActorID: e.ActorID, Data: data,
			OccurredAt: ts(e.OccurredAt)}); err != nil {
			return fmt.Errorf("store: guardar el evento %s: %w", e.Type, err)
		}
	}
	if len(pending) == 0 {
		return nil
	}
	return q.NotifyEvents(ctx, fmt.Sprintf("%s:%d", companyID, last))
}

// EventsAfter lee los eventos de la empresa después de un número, en orden, hasta limit. Como los números se dan en orden de
// confirmación y sin huecos, lo que devuelve empieza siempre en after+1: nunca se salta uno que todavía no se confirmaba.
func (s *Store) EventsAfter(ctx context.Context, companyID uuid.UUID, after int64, limit int) ([]events.Stored, error) {
	var out []events.Stored
	err := s.InCompany(ctx, companyID, func(q *sqlcgen.Queries) error {
		rows, err := q.ListEventsAfter(ctx, sqlcgen.ListEventsAfterParams{CompanyID: companyID, Seq: after, Limit: int32(limit)})
		if err != nil {
			return err
		}
		out = make([]events.Stored, 0, len(rows))
		for _, r := range rows {
			out = append(out, events.Stored{Type: events.Type(r.Type), Aggregate: events.Aggregate(r.AggregateType), AggregateID: r.AggregateID,
				BranchID: r.BranchID, ActorID: r.ActorID, OccurredAt: r.OccurredAt.Time.UTC(), ID: r.ID, Seq: r.Seq, Version: int(r.Version), Data: r.Data})
		}
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("store: leer los eventos: %w", err)
	}
	return out, nil
}

// LastEventSeq es el número del último evento confirmado de la empresa; 0 si no tiene ninguno.
func (s *Store) LastEventSeq(ctx context.Context, companyID uuid.UUID) (int64, error) {
	var last int64
	err := s.InCompany(ctx, companyID, func(q *sqlcgen.Queries) error {
		var err error
		last, err = q.GetLastEventSeq(ctx, companyID)
		return err
	})
	if err != nil {
		return 0, fmt.Errorf("store: leer el número del último evento: %w", err)
	}
	return last, nil
}
