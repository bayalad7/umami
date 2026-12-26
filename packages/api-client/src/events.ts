// ARCHIVO GENERADO por packages/api-client/scripts/generate.mjs desde contracts/asyncapi.yaml. No se edita a mano:
// cambia el contrato y corre `pnpm --filter @umami/api-client generate` (ADR-0024).

import type { components as rest } from './schema';

type Rest = rest['schemas'];

export type paths = Record<string, never>;
export type webhooks = Record<string, never>;
export interface components {
    schemas: {
        HelloPayload: {
            /** @constant */
            type: "hello";
            connection_id: Rest["Uuid"];
            server_time: Rest["Timestamp"];
            head_seq: components["schemas"]["HeadSeq"];
            /** @description Cada cuántos segundos manda el servidor un latido (`heartbeat`). */
            heartbeat_seconds: number;
        };
        HeartbeatPayload: {
            /** @constant */
            type: "heartbeat";
            server_time: Rest["Timestamp"];
            head_seq: components["schemas"]["HeadSeq"];
        };
        /**
         * Format: int64
         * @description El `seq` del último evento publicado en la empresa (0 si no hay ninguno). En un latido, después de `subscribed`, quiere
         *     decir que la app ya recibió todo lo suyo hasta ahí, y puede reanudar desde este número. Antes de `subscribed` no: lo
         *     que pidió con `since_seq` todavía no le llega. `null` en el seguimiento de un cliente: el número diría cuánto se mueve el restaurante.
         */
        HeadSeq: number | null;
        SubscribePayload: {
            /** @constant */
            type: "subscribe";
            channels: string[];
            /**
             * Format: int64
             * @description El último `seq` que la app conoce: el del último evento que procesó o el `head_seq` del último latido, el que sea
             *     mayor. Recibirá los posteriores, después de `subscribed`. Sin él, recibe solo lo que pase desde ahora.
             */
            since_seq?: number;
        };
        SubscribedPayload: {
            /** @constant */
            type: "subscribed";
            /** @description Canales aceptados. */
            channels: string[];
            /**
             * @description Canales que no se dieron: `VALIDATION_FAILED` si la dirección está mal escrita y `FORBIDDEN` si no le toca, exista o
             *     no la sucursal, la estación o el pedido.
             */
            rejected: {
                channel: string;
                code: Rest["ErrorCode"];
            }[];
        };
        ResyncRequiredPayload: {
            /** @constant */
            type: "resync_required";
            /**
             * @description Hubo más eventos de los que se reenvían, o los de entonces ya se limpiaron.
             * @enum {string}
             */
            reason: "gap_too_large";
            /**
             * Format: int64
             * @description Hasta dónde va la empresa. Lo que pase después sí llega, porque la suscripción ya quedó; falta pedir el estado por
             *     REST.
             */
            head_seq: number;
        };
        SessionEndedPayload: {
            /** @constant */
            type: "session_ended";
            /**
             * @description `logged_out` cerró sesión o cambió de usuario; `logged_out_everywhere` cerró en todos lados o cambió su
             *     contraseña; `expired` venció; `device_revoked` dieron de baja el dispositivo; `access_removed` le quitaron
             *     la asignación o la archivaron.
             * @enum {string}
             */
            reason: "logged_out" | "logged_out_everywhere" | "expired" | "device_revoked" | "access_removed";
        };
        /** @description Sobre que comparten todos los eventos de operación. `data` cambia según la entidad y el `type`. */
        EventEnvelope: {
            id: Rest["Uuid"];
            /** @description `<entidad>.<transición>`, por ejemplo `order.confirmed`. Cada valor sale de `estados.md`. */
            type: string;
            /**
             * Format: int64
             * @description Número de secuencia de la empresa, creciente en el orden en que se guardaron los cambios. El servidor no publica
             *     el `seq` N antes que los menores, y por eso sirve para reanudar (`since_seq`). Entre dos que recibe una pantalla
             *     puede haber otros, de canales que no son suyos.
             */
            seq: number;
            /** @description Sucursal del evento; nulo si el cambio es de toda la empresa (el menú, el personal). */
            branch_id: Rest["Uuid"] | null;
            occurred_at: Rest["Timestamp"];
            /** @description Persona que hizo el cambio; nulo si lo hizo el sistema (un reloj, una regla). */
            actor_id: Rest["Uuid"] | null;
            /** @enum {string} */
            aggregate_type: "order" | "item" | "ticket" | "check" | "payment" | "delivery" | "shift" | "approval";
            aggregate_id: Rest["Uuid"];
            /**
             * @description Versión del formato de `data`. Sube cuando un cambio rompe compatibilidad.
             * @constant
             */
            version: 1;
            /**
             * @description `true` si el evento se reenvía por un `since_seq`.
             * @default false
             */
            replayed?: boolean;
            data: Record<string, unknown>;
        };
        OrderEventData: {
            order_id: Rest["Uuid"];
            status: Rest["OrderStatus"];
            folio?: string;
            channel?: Rest["Channel"];
            service_mode?: Rest["ServiceMode"];
            /** @description Quién atendió el pedido. */
            taken_by?: Rest["Uuid"] | null;
            /** @description Motivo de un rechazo, una cancelación o un cambio de hora. */
            reason?: string;
            authorized_by?: Rest["Uuid"];
            promised_from?: Rest["Timestamp"];
            promised_to?: Rest["Timestamp"];
            delivery_fee_cents?: Rest["Cents"];
            /** @description Minutos de retraso o sin atender, en los eventos de condición (`order.late`, `order.unattended`). */
            minutes?: number;
        };
        ItemEventData: {
            item_id: Rest["Uuid"];
            order_id: Rest["Uuid"];
            status: Rest["OrderItemStatus"];
            station_id?: Rest["Uuid"];
            ticket_id?: Rest["Uuid"];
            quantity?: number;
            unit_price_cents?: Rest["Cents"];
            /** @description En `item.cancelled`, `true` si el artículo se sigue cobrando. */
            charged?: boolean;
            reason?: string;
            authorized_by?: Rest["Uuid"];
            to_table_id?: Rest["Uuid"];
        };
        TicketEventData: {
            ticket_id: Rest["Uuid"];
            order_id: Rest["Uuid"];
            station_id: Rest["Uuid"];
            status: Rest["TicketStatus"];
            number?: number;
            /** @description Comanda enviada mientras otra de la misma orden y estación seguía abierta («Agregado»). */
            addition?: boolean;
            /** @description Minutos de retraso (`ticket.late`). */
            minutes?: number;
        };
        CheckEventData: {
            check_id: Rest["Uuid"];
            order_id: Rest["Uuid"];
            status: Rest["CheckStatus"];
            due_cents?: Rest["Cents"];
            authorized_by?: Rest["Uuid"];
        };
        PaymentEventData: {
            payment_id: Rest["Uuid"];
            /** @description La cuenta que se paga. No viene en los pedidos en línea mientras no existan las cuentas (2.4). */
            check_id?: Rest["Uuid"];
            order_id: Rest["Uuid"];
            status: Rest["PaymentStatus"];
            /** @enum {string} */
            kind: "sale" | "refund";
            /** @enum {string} */
            method?: "cash" | "transfer" | "card" | "online";
            amount_cents?: Rest["Cents"];
            tip_cents?: Rest["Cents"];
            delivery_fee_cents?: Rest["Cents"];
            authorized_by?: Rest["Uuid"];
        };
        DeliveryEventData: {
            delivery_id: Rest["Uuid"];
            order_id: Rest["Uuid"];
            status: Rest["DeliveryStatus"];
            /** @description Número de intento (un reintento agrega uno). */
            attempt?: number;
            /** @description Motivo de una entrega fallida o cancelada. */
            reason?: string;
            /** @description Minutos de retraso (`delivery.late`). */
            minutes?: number;
        };
        ShiftEventData: {
            shift_id: Rest["Uuid"];
            register_id: Rest["Uuid"];
            status: Rest["ShiftStatus"];
            opening_float_cents?: Rest["Cents"];
            difference_cents?: Rest["SignedCents"];
            authorized_by?: Rest["Uuid"];
        };
        ApprovalEventData: {
            approval_id: Rest["Uuid"];
            status: Rest["ApprovalStatus"];
            action: Rest["ApprovalAction"];
            subject?: Rest["ApprovalSubject"];
            amount_cents?: Rest["Cents"];
            requested_by: Rest["Uuid"];
            decided_by?: Rest["Uuid"];
            reason?: string;
            expires_at?: Rest["Timestamp"];
        };
        OrderEvent: components["schemas"]["EventEnvelope"] & {
            /** @enum {unknown} */
            type?: "order.received" | "order.opened" | "order.confirmed" | "order.rejected" | "order.released" | "order.preparing" | "order.ready" | "order.reverted" | "order.delivered" | "order.held" | "order.cancelled" | "order.closed" | "order.reopened" | "order.promised_changed" | "order.fee_changed" | "order.tables_changed" | "order.bill_requested" | "order.late" | "order.unattended" | "order.unattended_escalated" | "order.notice_pending";
            /** @constant */
            aggregate_type?: "order";
            data?: components["schemas"]["OrderEventData"];
        };
        ItemEvent: components["schemas"]["EventEnvelope"] & {
            /** @enum {unknown} */
            type?: "item.sent" | "item.started" | "item.ready" | "item.reverted" | "item.delivered" | "item.cancelled" | "item.changed" | "item.moved";
            /** @constant */
            aggregate_type?: "item";
            data?: components["schemas"]["ItemEventData"];
        };
        TicketEvent: components["schemas"]["EventEnvelope"] & {
            /** @enum {unknown} */
            type?: "ticket.created" | "ticket.released" | "ticket.started" | "ticket.ready" | "ticket.reverted" | "ticket.completed" | "ticket.cancelled" | "ticket.late";
            /** @constant */
            aggregate_type?: "ticket";
            data?: components["schemas"]["TicketEventData"];
        };
        CheckEvent: components["schemas"]["EventEnvelope"] & {
            /** @enum {unknown} */
            type?: "check.opened" | "check.split" | "check.paid" | "check.reopened" | "check.voided";
            /** @constant */
            aggregate_type?: "check";
            data?: components["schemas"]["CheckEventData"];
        };
        PaymentEvent: components["schemas"]["EventEnvelope"] & {
            /** @enum {unknown} */
            type?: "payment.registered" | "payment.confirmed" | "payment.not_arrived" | "payment.cancelled" | "payment.voided" | "payment.refund_registered";
            /** @constant */
            aggregate_type?: "payment";
            data?: components["schemas"]["PaymentEventData"];
        };
        DeliveryEvent: components["schemas"]["EventEnvelope"] & {
            /** @enum {unknown} */
            type?: "delivery.created" | "delivery.requested" | "delivery.out" | "delivery.delivered" | "delivery.failed" | "delivery.cancelled" | "delivery.late";
            /** @constant */
            aggregate_type?: "delivery";
            data?: components["schemas"]["DeliveryEventData"];
        };
        ShiftEvent: components["schemas"]["EventEnvelope"] & {
            /** @enum {unknown} */
            type?: "shift.opened" | "shift.partial_cut" | "shift.closed" | "shift.reopened";
            /** @constant */
            aggregate_type?: "shift";
            data?: components["schemas"]["ShiftEventData"];
        };
        ApprovalEvent: components["schemas"]["EventEnvelope"] & {
            /** @enum {unknown} */
            type?: "approval.requested" | "approval.granted" | "approval.denied" | "approval.expired";
            /** @constant */
            aggregate_type?: "approval";
            data?: components["schemas"]["ApprovalEventData"];
        };
        TrackingEvent: {
            id: Rest["Uuid"];
            /** @constant */
            type: "tracking.updated";
            /**
             * @description Versión del formato de `data` (la app móvil la usa para no romperse cuando cambie).
             * @constant
             */
            version: 1;
            occurred_at: Rest["Timestamp"];
            data: {
                status: Rest["TrackingStatus"];
                /**
                 * @description La misma `revision` de `GET /v1/tracking/{tracking_token}`. Si no es mayor a la que ya se enseña, no hay nada
                 *     nuevo que pedir.
                 */
                revision: number;
            };
        };
    };
    responses: never;
    parameters: never;
    requestBodies: never;
    headers: never;
    pathItems: never;
}
export type $defs = Record<string, never>;
export type operations = Record<string, never>;
