/**
 * Las piezas que comparten la confirmación (`ReceivedSheet.tsx`) y la página de seguimiento (`TrackingPage.tsx`): qué se
 * pidió, a dónde transferir y cómo hablar con el restaurante.
 *
 * @packageDocumentation
 */

import { formatMoney } from '@umami/domain';
import { Button, Card, LinkButton, Money, Notice, SumRow } from '@umami/ui';
import { useEffect, useState } from 'react';

import { paymentName } from '../order/checkout';
import { isFinal, isNotFound, type Tracking } from './api';
import { describeItem, momentText, totalLabel, whatsappLink } from './describe';

/** El teléfono del restaurante, para tocarlo y llamar; nada si no lo publicó. */
export function CallRestaurant({ phone, children }: { phone: string | null; children: string }) {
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

/** El enlace que abre WhatsApp con un mensaje escrito para el restaurante. */
export function WhatsappButton({
  phone,
  message,
  variant,
  children,
}: {
  phone: string;
  message: string;
  variant: 'primary' | 'secondary';
  children: string;
}) {
  return (
    <LinkButton
      href={whatsappLink(phone, message)}
      // Se abre aparte: al volver, el pedido sigue en pantalla. `noreferrer`: el otro sitio no se entera de qué página viene.
      target="_blank"
      rel="noreferrer"
      variant={variant}
      size="customer"
      icon="message"
      className="w-full"
    >
      {children}
    </LinkButton>
  );
}

/** Lo que se pidió, con cada importe, el envío y el total. */
export function OrderSummary({ tracking }: { tracking: Tracking }) {
  const { items, service_mode, payment, delivery_fee_cents: fee } = tracking;
  return (
    <Card className="grid gap-3 text-base">
      <ul className="grid gap-3">
        {items.map((item, i) => (
          // Un pedido ya hecho no cambia de orden: la posición sirve de llave.
          <li key={i} className="flex justify-between gap-3">
            <div className="min-w-0">
              <p className="font-semibold">
                {item.quantity} × {item.product_name}
              </p>
              <p className="text-sm text-ink-secondary">{describeItem(item)}</p>
            </div>
            <Money cents={item.line_total_cents} />
          </li>
        ))}
      </ul>
      <div className="grid gap-2 border-t border-border-subtle pt-3">
        {service_mode === 'delivery' && (
          <>
            <SumRow label="Subtotal" cents={tracking.items_total_cents} />
            {fee === null ? (
              <div className="flex justify-between gap-3">
                <span>Envío</span>
                <span>Por confirmar</span>
              </div>
            ) : (
              <SumRow label="Envío" cents={fee} />
            )}
          </>
        )}
        <SumRow label={totalLabel(tracking)} cents={tracking.total_cents} strong />
        <p className="text-sm text-ink-secondary">{paymentName({ service_mode, ...payment })}</p>
      </div>
    </Card>
  );
}

/** Cuánto se queda «CLABE copiada» antes de volver a «Copiar CLABE». */
const COPIED_MS = 3_000;

/** El botón que copia la CLABE y dice si pudo. */
function CopyClabe({ clabe }: { clabe: string }) {
  const [result, setResult] = useState<'copied' | 'failed' | null>(null);
  useEffect(() => {
    if (result !== 'copied') return;
    const timer = setTimeout(() => {
      setResult(null);
    }, COPIED_MS);
    return () => {
      clearTimeout(timer);
    };
  }, [result]);
  const copy = async () => {
    try {
      // El navegador puede negarlo, o no tener `clipboard` (una página sin HTTPS): los dos caen en `catch`.
      await navigator.clipboard.writeText(clabe);
      setResult('copied');
    } catch {
      setResult('failed');
    }
  };
  return (
    <>
      <Button
        variant="secondary"
        size="customer"
        icon={result === 'copied' ? 'ready' : 'copy'}
        className="w-fit"
        onPress={() => void copy()}
      >
        {result === 'copied' ? 'CLABE copiada' : 'Copiar CLABE'}
      </Button>
      {/* La región existe desde el principio y solo cambia su texto: así el lector de pantalla lo dice. */}
      <p role="status" className={result === 'failed' ? 'text-sm' : 'sr-only'}>
        {result === 'copied' && 'CLABE copiada'}
        {result === 'failed' && 'No pudimos copiarla. Mantén presionado el número para copiarlo.'}
      </p>
    </>
  );
}

/**
 * A dónde transferir, solo si paga así. El servidor decide cuándo se enseña la cuenta (`transfer_account`): si el pedido se
 * rechaza o se cancela, deja de mandarla y aquí desaparece en la siguiente vuelta.
 */
export function TransferDetails({ tracking }: { tracking: Tracking }) {
  const { payment, status, transfer_account: account, delivery_fee_cents: fee } = tracking;
  if (payment.method !== 'transfer' || isFinal(status)) return null;
  const isPrepay = payment.timing === 'prepay';
  if (account === null) {
    // Sin cuenta puede ser que la sucursal no la haya puesto o que ya no toque pagar: solo lo primero se dice.
    return isPrepay && (status === 'received' || status === 'awaiting_transfer') ? (
      <Notice>El restaurante te manda los datos para transferir al confirmar tu pedido.</Notice>
    ) : null;
  }
  return (
    <Card className="grid gap-3 text-base">
      <h2 className="text-lg font-bold">Datos para transferir</h2>
      {fee === null ? (
        <Notice tone="warning">
          Todavía no transfieras: falta sumar el envío. El restaurante te confirma el total.
        </Notice>
      ) : (
        <p>
          {isPrepay
            ? `Transfiere ${formatMoney(tracking.total_cents)}. El restaurante empieza a prepararlo en cuanto la vea.`
            : `Son ${formatMoney(tracking.total_cents)}. Puedes transferir cuando tengas tu pedido.`}
        </p>
      )}
      {/* `<dl>`: una lista de datos con su nombre; el lector de pantalla los lee juntos. */}
      <dl className="grid gap-2">
        <div>
          <dt className="text-sm text-ink-secondary">Banco</dt>
          <dd className="font-semibold">{account.bank_name}</dd>
        </div>
        <div>
          <dt className="text-sm text-ink-secondary">A nombre de</dt>
          <dd className="font-semibold">{account.holder_name}</dd>
        </div>
        <div>
          <dt className="text-sm text-ink-secondary">CLABE</dt>
          {/* En grupos de 4 para leerla, con un margen y no con espacios: al copiarla a mano salen solo los números. */}
          <dd className="text-lg font-bold tabular-nums">
            {account.clabe.match(/.{1,4}/g)?.map((group, i) => (
              <span key={i} className="mr-2 inline-block">
                {group}
              </span>
            ))}
          </dd>
        </div>
      </dl>
      <CopyClabe clabe={account.clabe} />
      <p className="text-sm text-ink-secondary">
        En el concepto escribe tu folio, {tracking.folio}, para que ubiquen tu pago.
      </p>
    </Card>
  );
}

/**
 * Lo que se dice cuando no se pudo actualizar: lo que se ve puede ser de hace rato. `error` dice por qué: si el enlace venció
 * con la página abierta, ya no se vuelve a preguntar, y prometerlo sería falso.
 */
export function StaleNotice({
  tracking,
  updatedAt,
  error,
}: {
  tracking: Tracking;
  updatedAt: number;
  error: unknown;
}) {
  if (isNotFound(error))
    return <Notice>El enlace de este pedido ya venció. Esto es lo último que supimos.</Notice>;
  return (
    <Notice tone="warning">
      No pudimos actualizar tu pedido. Esto es de las{' '}
      {momentText(tracking, new Date(updatedAt).toISOString())}; lo volvemos a intentar solos.
    </Notice>
  );
}
