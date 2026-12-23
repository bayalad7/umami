package store

import (
	"context"       // Cancelación.
	"encoding/json" // Los encabezados guardados, como objeto JSON.
	"errors"        // errors.Is con pgx.ErrNoRows.
	"fmt"           // Mensajes con contexto.
	"time"          // Instantes.

	"github.com/jackc/pgx/v5"        // pgx.ErrNoRows.
	"github.com/jackc/pgx/v5/pgtype" // Números que pueden ser nulos.

	"github.com/bayalad7/umami/backend/internal/idempotency"
	"github.com/bayalad7/umami/backend/internal/store/sqlcgen"
)

// La línea no hace nada al correr: pide al compilador que revise que *Store cumple idempotency.Store.
var _ idempotency.Store = (*Store)(nil)

// ClaimIdempotencyKey toma una llave de idempotencia «en curso» (ADR-0013), dentro de la empresa de la llave.
//
// Cómo funciona: un solo INSERT … ON CONFLICT DO UPDATE que solo reemplaza una llave libre (fallida, caducada o
// abandonada). Si la consulta no devuelve fila, la llave existía y no estaba libre: se lee para que el llamador decida
// (idempotency.Decide). Las dos cosas van en la misma transacción.
func (s *Store) ClaimIdempotencyKey(ctx context.Context, c idempotency.Claim) (bool, idempotency.Record, error) {
	var claimed bool
	var rec idempotency.Record
	err := s.InCompany(ctx, c.CompanyID, func(q *sqlcgen.Queries) error {
		_, err := q.ClaimIdempotencyKey(ctx, sqlcgen.ClaimIdempotencyKeyParams{
			CompanyID: c.CompanyID, UserID: c.UserID, Key: c.Value, Method: c.Method, Path: c.Path,
			RequestHash: c.RequestHash, Now: ts(c.Now), ExpiredBefore: ts(c.Now.Add(-idempotency.TTL)),
			StaleBefore: ts(c.Now.Add(-idempotency.StaleAfter)),
		})
		switch {
		case err == nil:
			claimed = true
			return nil
		case !errors.Is(err, pgx.ErrNoRows):
			return err
		}
		row, err := q.GetIdempotencyKey(ctx, sqlcgen.GetIdempotencyKeyParams{CompanyID: c.CompanyID, UserID: c.UserID, Key: c.Value})
		if err != nil {
			return err
		}
		rec = idempotency.Record{Method: row.Method, Path: row.Path, RequestHash: row.RequestHash,
			Status: idempotency.Status(row.Status), CreatedAt: row.CreatedAt.Time}
		if row.ResponseStatus.Valid {
			rec.Response = idempotency.Response{Status: int(row.ResponseStatus.Int32), Body: row.ResponseBody}
			if len(row.ResponseHeaders) > 0 {
				if err := json.Unmarshal(row.ResponseHeaders, &rec.Response.Headers); err != nil {
					return fmt.Errorf("leer los encabezados guardados: %w", err)
				}
			}
		}
		return nil
	})
	if err != nil {
		return false, idempotency.Record{}, fmt.Errorf("store: no se pudo tomar la llave de idempotencia: %w", err)
	}
	return claimed, rec, nil
}

// CompleteIdempotencyKey guarda la respuesta final de una llave en curso. Si la llave ya no estaba en curso (la tomó
// un reintento después de darla por abandonada), no cambia nada: la del reintento es la que vale.
func (s *Store) CompleteIdempotencyKey(ctx context.Context, k idempotency.Key, r idempotency.Response, now time.Time) error {
	headers, err := json.Marshal(r.Headers)
	if err != nil {
		return fmt.Errorf("store: encabezados de la respuesta: %w", err)
	}
	err = s.InCompany(ctx, k.CompanyID, func(q *sqlcgen.Queries) error {
		_, err := q.CompleteIdempotencyKey(ctx, sqlcgen.CompleteIdempotencyKeyParams{
			ResponseStatus: pgtype.Int4{Int32: int32(r.Status), Valid: true}, ResponseHeaders: headers,
			ResponseBody: r.Body, Now: ts(now), CompanyID: k.CompanyID, UserID: k.UserID, Key: k.Value,
		})
		return err
	})
	if err != nil {
		return fmt.Errorf("store: no se pudo guardar la respuesta de la llave: %w", err)
	}
	return nil
}

// FailIdempotencyKey deja libre una llave en curso cuya petición respondió 5xx: el reintento vuelve a correr.
func (s *Store) FailIdempotencyKey(ctx context.Context, k idempotency.Key) error {
	err := s.InCompany(ctx, k.CompanyID, func(q *sqlcgen.Queries) error {
		_, err := q.FailIdempotencyKey(ctx, sqlcgen.FailIdempotencyKeyParams{CompanyID: k.CompanyID, UserID: k.UserID, Key: k.Value})
		return err
	})
	if err != nil {
		return fmt.Errorf("store: no se pudo liberar la llave: %w", err)
	}
	return nil
}
