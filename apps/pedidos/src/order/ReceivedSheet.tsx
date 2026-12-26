/**
 * «Recibimos tu pedido» (CU-043): el folio y lo indispensable. El resumen completo, el mensaje de WhatsApp y el
 * seguimiento llegan en la 1.4.6.
 *
 * @packageDocumentation
 */

import { Button, Card, Notice, Sheet, SumRow } from '@umami/ui';

import { TRANSFER_NOTE } from './CheckoutSheet';
import { paymentName } from './checkout';
import type { ReceivedOrder } from './sending';

/** La hoja con el folio de la última orden recibida. */
export function ReceivedSheet({
  received,
  onClose,
}: {
  received: ReceivedOrder;
  onClose: () => void;
}) {
  const { service_mode, payment, delivery_fee_cents: fee } = received;
  return (
    <Sheet
      isOpen
      title="Recibimos tu pedido"
      backLabel="Volver al menú"
      onClose={onClose}
      footer={
        <Button size="customer" className="w-full" onPress={onClose}>
          Volver al menú
        </Button>
      }
    >
      <Card className="grid justify-items-center gap-1 text-center">
        <p className="text-sm text-ink-secondary">Tu folio</p>
        {/* `break-all`: un folio largo no se sale de la tarjeta en un celular angosto. */}
        <p className="text-2xl font-bold break-all tabular-nums">{received.folio}</p>
        <p className="text-base text-ink-secondary">
          Guárdalo: con él te ubican en el restaurante.
        </p>
      </Card>
      <Card className="grid gap-2 text-base">
        <p>{service_mode === 'pickup' ? 'Para recoger' : 'A domicilio'}</p>
        {received.when !== '' && <p>{received.when}</p>}
        <p>{paymentName({ service_mode, ...payment })}</p>
        {service_mode === 'delivery' && fee !== null && (
          <>
            <SumRow label="Subtotal" cents={received.items_total_cents} />
            <SumRow label="Envío" cents={fee} />
          </>
        )}
        <SumRow label="Total" cents={received.total_cents} strong />
        {fee === null && (
          <p className="text-sm text-ink-secondary">
            Más el envío, que te confirma el restaurante.
          </p>
        )}
      </Card>
      <Notice>
        {payment.timing === 'prepay'
          ? `${TRANSFER_NOTE} Lo prepara en cuanto la vea.`
          : 'El restaurante va a confirmar tu pedido.'}
      </Notice>
    </Sheet>
  );
}
