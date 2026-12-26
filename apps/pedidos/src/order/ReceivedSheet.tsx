/**
 * «Recibimos tu pedido» (CU-043, CU-003): el folio, lo que se pidió, a dónde transferir, el botón para mandárselo al
 * restaurante por WhatsApp y el enlace para seguirlo.
 *
 * De dónde sale cada cosa: el folio y el total están guardados en el dispositivo y se ven al instante, también sin señal.
 * Los artículos, la cuenta y el WhatsApp los da el servidor con el enlace de seguimiento, y se mantienen al día mientras la
 * hoja está abierta: si el restaurante rechaza el pedido, la cuenta desaparece. La CLABE nunca se guarda en el dispositivo:
 * una cuenta vieja mandaría el dinero a otro lado.
 *
 * @packageDocumentation
 */

import type { UmamiClient } from '@umami/api-client';
import { Button, Card, Notice, Sheet, StatusBadge, SumRow } from '@umami/ui';

import { isFinal, isNotFound } from '../tracking/api';
import { STATUS_VIEW, isOff, modeName, orderMessage, questionMessage } from '../tracking/describe';
import { useTracking } from '../tracking/live';
import {
  OrderSummary,
  StaleNotice,
  StatusText,
  TransferDetails,
  WhatsappButton,
} from '../tracking/parts';
import { RetryButton } from './checkout-parts';
import { paymentName } from './checkout';
import type { ReceivedOrder } from './sending';

/** Props de {@link ReceivedSheet}. */
export interface ReceivedSheetProps {
  readonly api: UmamiClient;
  readonly received: ReceivedOrder;
  readonly onClose: () => void;
  /** Abrir la página de seguimiento. */
  readonly onFollow: () => void;
}

/** La hoja de la última orden recibida. */
export function ReceivedSheet({ api, received, onClose, onFollow }: ReceivedSheetProps) {
  const result = useTracking(api, received.trackingToken);
  const tracking = result.data;
  const isGone = isNotFound(result.error); // Ya venció: queda lo guardado, sin nada que seguir.
  const { service_mode, payment, delivery_fee_cents: fee } = received;
  const view = tracking === undefined ? undefined : STATUS_VIEW[tracking.status];
  const isNew = tracking === undefined || tracking.status === 'received';
  const whatsapp = tracking?.branch.whatsapp_phone ?? null;
  return (
    <Sheet
      isOpen
      title={isNew ? 'Recibimos tu pedido' : 'Tu pedido'}
      backLabel="Volver al menú"
      onClose={onClose}
      footer={
        isGone ? undefined : (
          <>
            {tracking === undefined && !result.isError && (
              // Guarda el lugar del botón de WhatsApp mientras llega el número: si apareciera después, movería lo de abajo
              // justo cuando el cliente lo va a tocar.
              <Button size="customer" className="w-full" isPending>
                Mandar pedido por WhatsApp
              </Button>
            )}
            {tracking !== undefined && whatsapp !== null && (
              <WhatsappButton
                phone={whatsapp}
                message={
                  isFinal(tracking.status) ? questionMessage(tracking) : orderMessage(tracking)
                }
                variant="primary"
              >
                {isFinal(tracking.status) ? 'Escribir por WhatsApp' : 'Mandar pedido por WhatsApp'}
              </WhatsappButton>
            )}
            <Button variant="secondary" size="customer" className="w-full" onPress={onFollow}>
              Seguir mi pedido
            </Button>
          </>
        )
      }
    >
      <Card className="grid justify-items-center gap-1 text-center">
        <p className="text-sm text-ink-secondary">Tu folio</p>
        {/* `break-all`: un folio largo no se sale de la tarjeta en un celular angosto. */}
        <p className="text-2xl font-bold break-all tabular-nums">{received.folio}</p>
        {view !== undefined && !isNew && <StatusBadge {...view} size="lg" />}
        <p className="text-base text-ink-secondary">
          {modeName(service_mode)}
          {received.when !== '' && ` · ${received.when}`}
        </p>
      </Card>
      {/* Sin respuesta todavía se dice lo mismo que en `received`: el pedido llegó y falta que lo confirmen. */}
      {!isGone && (
        <Notice tone={tracking !== undefined && isOff(tracking.status) ? 'warning' : 'info'}>
          {tracking === undefined ? (
            'El restaurante va a confirmar tu pedido.'
          ) : (
            <StatusText tracking={tracking} />
          )}
        </Notice>
      )}
      {tracking !== undefined && result.isError && (
        <StaleNotice tracking={tracking} updatedAt={result.dataUpdatedAt} error={result.error} />
      )}
      {tracking === undefined && result.isError && !isGone && (
        <Notice tone="warning" isLive>
          <p>
            No pudimos cargar los detalles
            {payment.method === 'transfer' && ' ni los datos para transferir'}. Tu pedido sí llegó.
          </p>
          <RetryButton onPress={() => void result.refetch()} />
        </Notice>
      )}
      {tracking === undefined ? (
        <Card className="grid gap-2 text-base">
          {service_mode === 'delivery' && fee !== null && (
            <>
              <SumRow label="Subtotal" cents={received.items_total_cents} />
              <SumRow label="Envío" cents={fee} />
            </>
          )}
          <SumRow label="Total" cents={received.total_cents} strong />
          <p className="text-sm text-ink-secondary">{paymentName({ service_mode, ...payment })}</p>
          {fee === null && (
            <p className="text-sm text-ink-secondary">
              Más el envío, que te confirma el restaurante.
            </p>
          )}
        </Card>
      ) : (
        <>
          <TransferDetails tracking={tracking} />
          <OrderSummary tracking={tracking} />
        </>
      )}
    </Sheet>
  );
}
