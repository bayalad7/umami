package ordering

import "time" // La hora estimada como texto.

// Lo que cada acción deja en la bitácora (tabla audit_log): el antes y el después. Los eventos avisan a las pantallas; la
// bitácora es para saber, meses después, quién hizo qué y quién lo autorizó.

// audited son los datos de un pedido que se comparan. No hay datos del cliente: la bitácora no se puede borrar ni corregir. El motivo se
// guarda aparte, tal como lo escribió la persona, y ahí sí puede venir alguno: el panel (1.5.3) pedirá no escribirlos (P-007).
func (p Progress) audited() map[string]any {
	out := map[string]any{"status": p.Status, "kitchen_status": p.Kitchen, "held": p.Held(), "payment_method": p.Payment.Method,
		"payment_timing": p.Payment.Timing, "balance_cents": p.BalanceCents(), "refund_cents": p.RefundCents(),
		"promised_from": nil, "promised_to": nil, "last_checked_at": nil}
	if p.Promised != nil {
		out["promised_from"], out["promised_to"] = p.Promised.From.UTC().Format(time.RFC3339), p.Promised.To.UTC().Format(time.RFC3339)
	}
	if p.Delivery != nil {
		out["delivery_status"], out["delivery_attempts"] = p.Delivery.Status, p.Delivery.Attempts
	}
	for _, pay := range p.Payments {
		if pay.LastCheckedAt != nil {
			out["last_checked_at"] = pay.LastCheckedAt.UTC().Format(time.RFC3339)
		}
	}
	return out
}

// Differences son solo los datos que cambiaron, con su valor de antes y el de después.
func (c Change) Differences() (before, after map[string]any) {
	before, after = c.Before.audited(), c.After.audited()
	// Concepto: borrar de un mapa mientras se recorre está permitido en Go; las llaves borradas ya no aparecen.
	for key := range before {
		if before[key] == after[key] { // Comparar dos `any` compara su tipo y su valor; aquí todos son simples.
			delete(before, key)
			delete(after, key)
		}
	}
	return before, after
}
