/**
 * Las hojas de un envío del que no se sabe si llegó (CU-034, ADR-0031): mientras se puede repetir y cuando ya caducó.
 *
 * @packageDocumentation
 */

import type { UmamiClient } from '@umami/api-client';
import { useQuery } from '@tanstack/react-query';
import { Button, Card, ConfirmDialog, Notice, Sheet, SumRow } from '@umami/ui';
import { useState } from 'react';

import { isNotFound, trackingQuery, type Tracking } from '../tracking/api';
import { CallRestaurant } from '../tracking/parts';
import { inputTotal } from './checkout';
import type { ExpiredOrder, PendingOrder } from './sending';

/** Props de {@link PendingSheet}. */
export interface PendingSheetProps {
  readonly pending: PendingOrder;
  /** El teléfono de la sucursal. */
  readonly phone: string | null;
  readonly isSending: boolean;
  /** Si la página lo está repitiendo sola (`auto-retry.ts`). */
  readonly isAutomatic: boolean;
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
  isAutomatic,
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
          Si ya había llegado, no se duplica.
        </p>
        <p>
          {isAutomatic
            ? 'Lo volvemos a intentar solos mientras tengas esta página abierta.'
            : 'Ya no lo intentamos solos. Si todavía lo quieres, toca «Reintentar envío».'}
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

/** Props de {@link ExpiredSheet}. */
export interface ExpiredSheetProps {
  readonly api: UmamiClient;
  readonly expired: ExpiredOrder;
  readonly phone: string | null;
  /** Volver al menú sin decidir nada: el envío caducado se conserva, para volver a preguntar. */
  readonly onClose: () => void;
  /** Olvidarlo: el servidor dijo que no llegó, o el cliente ya no quiere saber. */
  readonly onForget: () => void;
  /** El pedido sí había llegado. `open` dice si el cliente quiere verlo ahora o solo volver al menú. */
  readonly onFound: (tracking: Tracking, open: boolean) => void;
}

/**
 * Un envío que caducó sin respuesta (3 horas, o la hora para la que era). Ya no se puede repetir: si el primero nunca llegó,
 * se crearía un pedido para ahora que nadie espera.
 *
 * Pero sí se puede saber qué pasó: su enlace de seguimiento lo generó el celular (ADR-0033), así que basta preguntar por él.
 * Si el servidor lo encuentra, el pedido llegó; si dice que no existe, no llegó.
 *
 * Cerrar la hoja nunca pierde un pedido: si llegó, queda como la última orden y sale del carrito; si todavía no se sabe, se
 * conserva y la barra lo sigue diciendo. Mientras no se sepa, el carrito no se puede enviar: podrían quedar dos pedidos.
 */
export function ExpiredSheet({
  api,
  expired,
  phone,
  onClose,
  onForget,
  onFound,
}: ExpiredSheetProps) {
  const { data, error, isError } = useQuery(trackingQuery(api, expired.trackingToken));
  const [asking, setAsking] = useState(false);
  const neverArrived = isNotFound(error);
  const close = () => {
    if (data !== undefined) onFound(data, false);
    else if (neverArrived) onForget();
    else onClose();
  };
  return (
    <Sheet
      isOpen
      title="Tu pedido anterior"
      backLabel="Volver al menú"
      onClose={close}
      footer={
        data !== undefined ? (
          <Button
            size="customer"
            className="w-full"
            onPress={() => {
              onFound(data, true);
            }}
          >
            Ver mi pedido
          </Button>
        ) : (
          <Button size="customer" className="w-full" onPress={close}>
            {neverArrived ? 'Entendido' : 'Volver al menú'}
          </Button>
        )
      }
    >
      {data !== undefined ? (
        <Notice tone="success" isLive>
          <p className="font-semibold">Tu pedido sí llegó.</p>
          <p>Tu folio es {data.folio}. No hace falta que lo envíes otra vez.</p>
        </Notice>
      ) : neverArrived ? (
        <Notice tone="warning" isLive>
          <p className="font-semibold">Tu pedido no llegó al restaurante.</p>
          <p>Si todavía lo quieres, envíalo otra vez: sigue en tu carrito.</p>
        </Notice>
      ) : (
        <Notice tone="warning" isLive={isError}>
          <p className="font-semibold">No sabemos si tu pedido llegó.</p>
          {isError ? (
            <p>
              Ya pasó demasiado tiempo para volver a enviarlo. En cuanto tengas señal, esta página
              te dice si llegó.
            </p>
          ) : (
            <p>Estamos preguntando…</p>
          )}
        </Notice>
      )}
      <Card className="grid gap-2 text-base">
        <p>{expired.when}</p>
        <SumRow label="Total" cents={expired.totalCents} strong />
      </Card>
      {data === undefined && !neverArrived && (
        <>
          <CallRestaurant phone={phone}>También puedes llamar al restaurante:</CallRestaurant>
          <Button
            variant="ghost"
            size="customer"
            className="w-fit"
            onPress={() => {
              setAsking(true);
            }}
          >
            Dejar de preguntar
          </Button>
        </>
      )}
      <ConfirmDialog
        // Si la respuesta llega con la pregunta abierta, ya no hay nada que decidir.
        isOpen={asking && data === undefined && !neverArrived}
        title="¿Dejar de preguntar?"
        confirmLabel="Dejar de preguntar"
        cancelLabel="Seguir preguntando"
        variant="danger"
        onConfirm={() => {
          setAsking(false);
          onForget();
        }}
        onCancel={() => {
          setAsking(false);
        }}
      >
        <p>
          El restaurante pudo haber recibido tu pedido, y ya no podremos decírtelo. Llámale antes de
          hacer otro, para que no te preparen dos.
        </p>
      </ConfirmDialog>
    </Sheet>
  );
}
