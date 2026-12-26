/**
 * Las hojas de un envío del que no se sabe si llegó (CU-034, ADR-0031): mientras se puede repetir y cuando ya caducó.
 *
 * @packageDocumentation
 */

import { Button, Card, ConfirmDialog, Notice, Sheet, SumRow } from '@umami/ui';
import { useState } from 'react';

import { inputTotal } from './checkout';
import type { ExpiredOrder, PendingOrder } from './sending';

/** El teléfono del restaurante, para tocarlo y llamar; nada si no lo publicó. */
function CallRestaurant({ phone, children }: { phone: string | null; children: string }) {
  if (phone === null) return null;
  return (
    <p className="text-base text-ink-secondary">
      {children}{' '}
      <a href={`tel:${phone}`} className="font-semibold underline">
        {phone}
      </a>
    </p>
  );
}

/** Props de {@link PendingSheet}. */
export interface PendingSheetProps {
  readonly pending: PendingOrder;
  /** El teléfono de la sucursal. */
  readonly phone: string | null;
  readonly isSending: boolean;
  /** Cuántas veces se repitió sin respuesta. */
  readonly failedRetries: number;
  readonly onRetry: () => void;
  readonly onGiveUp: () => void;
  readonly onClose: () => void;
}

/**
 * Un envío sin respuesta. Dice qué era, para que nadie repita un pedido de otra persona o de hace rato sin darse cuenta, y
 * lo único que ofrece es repetirlo: con la misma llave no se duplica.
 *
 * «Dejar de intentar» existe para no atrapar al cliente si el restaurante no responde; antes le advierte que su pedido pudo
 * haber llegado. También borra sus datos del dispositivo.
 */
export function PendingSheet({
  pending,
  phone,
  isSending,
  failedRetries,
  onRetry,
  onGiveUp,
  onClose,
}: PendingSheetProps) {
  const [asking, setAsking] = useState(false);
  const { input, when } = pending;
  return (
    <Sheet
      isOpen
      title="Confirmar pedido"
      backLabel="Volver al menú"
      onClose={onClose}
      footer={
        <Button
          size="customer"
          icon="send"
          className="w-full"
          isPending={isSending}
          onPress={onRetry}
        >
          {isSending ? 'Enviando pedido…' : 'Reintentar envío'}
        </Button>
      }
    >
      <Notice tone="warning" isLive>
        <p className="font-semibold">No sabemos si tu pedido llegó.</p>
        <p>
          {/* El texto cambia tras un reintento fallido; si no, el lector de pantalla no diría nada. */}
          {failedRetries === 0
            ? 'Se cortó la conexión antes de tener respuesta.'
            : `Todavía no hay respuesta (intento ${String(failedRetries + 1)}). Revisa tu conexión.`}{' '}
          Vuelve a intentarlo: si ya había llegado, no se duplica.
        </p>
      </Notice>
      <Card className="grid gap-2 text-base">
        <p>{input.service_mode === 'pickup' ? 'Para recoger' : 'A domicilio'}</p>
        <p>{when}</p>
        <p>A nombre de {input.customer.name}</p>
        <SumRow label="Total" cents={inputTotal(input)} strong />
      </Card>
      <CallRestaurant phone={phone}>Si sigue sin funcionar, llama al restaurante:</CallRestaurant>
      <Button
        variant="ghost"
        size="customer"
        className="w-fit"
        isDisabled={isSending}
        onPress={() => {
          setAsking(true);
        }}
      >
        Dejar de intentar
      </Button>
      <ConfirmDialog
        isOpen={asking}
        title="¿Dejar de intentar?"
        confirmLabel="Dejar de intentar"
        cancelLabel="Seguir intentando"
        variant="danger"
        onConfirm={() => {
          setAsking(false);
          onGiveUp();
        }}
        onCancel={() => {
          setAsking(false);
        }}
      >
        <p>
          El restaurante pudo haber recibido tu pedido. Llámale antes de hacer otro, para que no te
          preparen dos.
        </p>
      </ConfirmDialog>
    </Sheet>
  );
}

/**
 * Un envío que caducó sin respuesta (3 horas, o la hora para la que era). Ya no se puede repetir: si el primero nunca llegó,
 * se crearía un pedido para ahora que nadie espera.
 */
export function ExpiredSheet({
  expired,
  phone,
  onDismiss,
}: {
  expired: ExpiredOrder;
  phone: string | null;
  onDismiss: () => void;
}) {
  return (
    <Sheet
      isOpen
      title="Tu pedido anterior"
      backLabel="Volver al menú"
      onClose={onDismiss}
      footer={
        <Button size="customer" className="w-full" onPress={onDismiss}>
          Entendido
        </Button>
      }
    >
      <Notice tone="warning" isLive>
        <p className="font-semibold">Nunca supimos si tu pedido llegó.</p>
        <p>Ya pasó demasiado tiempo para volver a enviarlo.</p>
        <p>Si vas a pedir otra vez, pregunta antes al restaurante, para que no te preparen dos.</p>
      </Notice>
      <Card className="grid gap-2 text-base">
        <p>{expired.when}</p>
        <SumRow label="Total" cents={expired.totalCents} strong />
      </Card>
      <CallRestaurant phone={phone}>Llama al restaurante:</CallRestaurant>
    </Sheet>
  );
}
