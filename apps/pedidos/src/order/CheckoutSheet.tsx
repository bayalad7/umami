/**
 * La hoja «Confirmar pedido» (CU-043, boceto `ux/bocetos/cliente-pago.png`): cómo y para cuándo lo quiere el cliente, sus
 * datos, cómo paga y el total; y el envío, que se puede repetir sin duplicar el pedido.
 *
 * Cómo funciona:
 * - Los días, las horas y las formas de pago salen de `GET …/order-slots` y se actualizan solos: si una hora se pasa
 *   mientras el cliente escribe, deja de estar elegida ({@link settle}).
 * - El total lo calcula el servidor para el día elegido (`quote.ts`). Si no es el que decía el carrito, o si cambia al
 *   enviar, se avisa y el cliente vuelve a confirmar.
 * - El envío lo calcula el servidor con el punto que el cliente marca en el mapa (`delivery-quote.ts`). Marcarlo es opcional:
 *   sin él, sin tarifario o demasiado lejos, el pedido se manda con el envío por confirmar.
 * - Si falta algo, el botón no se apaga: dice qué falta en cada campo y lleva el foco al primero.
 * - Mandar no es de esta hoja (`useSending`, `order.tsx`): si el cliente la cierra mientras se envía, el resultado no se
 *   pierde. Sin respuesta, en su lugar se abre `PendingSheet.tsx`.
 *
 * Se abre con `?paso=confirmar`; «Atrás» regresa al carrito con lo escrito intacto.
 *
 * @packageDocumentation
 */

import type { UmamiClient } from '@umami/api-client';
import { formatMoney, fromPublicMenu } from '@umami/domain';
import { useQuery } from '@tanstack/react-query';
import {
  Button,
  Card,
  Choice,
  ChoiceGroup,
  Money,
  Notice,
  Sheet,
  SumRow,
  Switch,
  TextArea,
  TextField,
} from '@umami/ui';
import { useEffect, useMemo, useRef, useState, type ReactNode } from 'react';

import type { Storefront } from '../storefront/api';
import { MAX_ADDRESSES, sameAddress } from './addresses';
import { buildCart } from './cart';
import {
  ASAP,
  MAX_ADDRESS,
  MAX_NAME,
  MAX_NOTES,
  MAX_REFERENCES,
  addressOf,
  deliveryDate,
  itemIssuesOf,
  orderInput,
  paymentId,
  paymentName,
  settle,
  validate,
  type CheckoutForm,
  type Field,
  type FieldErrors,
} from './checkout';
import { FormField, Issues, MissingDays, RetryButton } from './checkout-parts';
import { deliveryQuoteQuery, feeLabel } from './delivery-quote';
import { DeliveryPoint } from './DeliveryPoint';
import type { MapStart } from './MapSheet';
import { useAddresses, useCheckoutForm, useOrder, useSending } from './order';
import { QuoteError, quoteQuery } from './quote';
import { newPending, type PendingOrder } from './sending';
import {
  SLOTS_REFRESH_MS,
  capitalize,
  dayName,
  explainMissingDays,
  localTime,
  orderingNotice,
  slotName,
  slotsQuery,
  whenText,
  type OrderSlots,
} from './slots';

/** Props de {@link CheckoutSheet}. */
export interface CheckoutSheetProps {
  readonly api: UmamiClient;
  readonly page: Storefront;
  /** Volver al carrito (o cerrar): la flecha, Esc o el botón «Atrás» del celular. */
  readonly onClose: () => void;
  /** Abrir el mapa para marcar el domicilio. El punto elegido queda en lo escrito (`useCheckoutForm`). */
  readonly onOpenMap: (start: MapStart) => void;
  /** Mandar el pedido ya revisado. */
  readonly onSend: (pending: PendingOrder) => void;
}

/** Lo que se dice al pagar por transferencia antes. Los datos de la cuenta en la página llegan en la 1.4.6 (P-109). */
export const TRANSFER_NOTE =
  'El restaurante te manda los datos para transferir al confirmar tu pedido.';

/** Lo que se dice cuando lo elegido se acaba de pasar mientras el cliente escribía. */
function lostText(slots: OrderSlots, lost: string): string {
  if (lost === ASAP) return 'Ya no se puede pedir para lo antes posible. Elige una hora.';
  return `Las ${localTime(lost, slots.timezone)} ya no están disponibles. Elige otra hora.`;
}

/** Un envío en palabras: «$45.00» o «por confirmar». */
function feeText(cents: number | null): string {
  return cents === null ? 'por confirmar' : formatMoney(cents);
}

/** La opción de escribir un domicilio que no está entre los recordados. */
const OTHER_ADDRESS = 'otro';

/** La hoja «Confirmar pedido». */
export function CheckoutSheet({ api, page, onClose, onOpenMap, onSend }: CheckoutSheetProps) {
  const order = useOrder(page.slug);
  const sending = useSending(page.slug);
  const [form, setForm] = useCheckoutForm(page.slug);
  const { addresses, forget } = useAddresses();
  // Sube al elegir un domicilio guardado y al enviar. Concepto — `key`: cuando cambia, React quita `DeliveryPoint` y pone
  // uno nuevo; si el celular todavía buscaba la ubicación, su respuesta ya no llega a nadie.
  const [pointKey, setPointKey] = useState(0);
  const branchId = page.branch.id;
  const slotsResult = useQuery({
    ...slotsQuery(api, branchId),
    refetchInterval: SLOTS_REFRESH_MS,
  });
  const slots = slotsResult.data;

  // Si ya tocó «Enviar» con algo pendiente: desde entonces se dice qué falta en cada campo.
  const [tried, setTried] = useState(false);
  // Cuántas veces se quiso enviar y no se pudo: al subir, el efecto de abajo lleva el foco a lo que hay que corregir.
  const [attempts, setAttempts] = useState(0);
  const formRef = useRef<HTMLDivElement>(null);
  const issuesRef = useRef<HTMLDivElement>(null);
  // Lo que respondió el servidor vive en `useSending`: sigue ahí aunque el cliente haya cerrado la hoja mientras se enviaba.
  const { rejection } = sending;

  const menu = useMemo(() => fromPublicMenu(page.menu), [page.menu]);
  const cart = buildCart(page, menu, order.lines);
  const settled = slots === undefined ? undefined : settle(form, slots);
  const date =
    settled === undefined || slots === undefined ? undefined : deliveryDate(settled.form, slots);
  const quote = useQuery(quoteQuery(api, branchId, date, order.lines));
  // El envío: solo a domicilio y con un punto marcado. Si no se pudo calcular, queda por confirmar y el pedido sigue: al
  // enviarlo, el servidor dice cuánto es si ya puede (`DELIVERY_FEE_CHANGED`).
  const isDelivery = settled?.form.mode === 'delivery';
  const point = isDelivery ? settled.form.location : null;
  const deliveryQuote = useQuery(deliveryQuoteQuery(api, branchId, date, point));
  const feeCents = (point === null ? undefined : deliveryQuote.data?.fee_cents) ?? null;
  const issues = quote.data?.ok === false ? itemIssuesOf(quote.data.problem, order.lines) : [];
  // `null` mientras no se sabe: antes de elegir el día, con todo agotado hoy. «$0.00» sería falso.
  const total =
    quote.data?.ok === true ? quote.data.totalCents : cart.count > 0 ? cart.totalCents : null;

  const totalWithFee = total === null ? null : total + (feeCents ?? 0);

  // De menos a más importante: lo que falta, lo que se acaba de pasar y lo que dijo el servidor. «Las 13:00 ya no están
  // disponibles» explica más que «Elige una hora».
  const lost = settled?.choices.lost;
  const lostErrors: FieldErrors =
    lost === undefined || slots === undefined
      ? {}
      : { [settled?.choices.day === undefined ? 'day' : 'slot']: lostText(slots, lost) };
  const errors: FieldErrors = {
    ...(tried && settled !== undefined && validate(settled.form)),
    ...lostErrors,
    ...rejection?.errors,
  };

  const rejectionId = rejection?.id;
  useEffect(() => {
    if (attempts === 0 && rejectionId === undefined) return;
    // El primer campo con error, de arriba abajo (`FormField` los marca con `data-invalid`). Un campo de texto recibe el
    // foco él mismo; un grupo de opciones, su contenedor.
    const invalid = formRef.current?.querySelector<HTMLElement>('[data-invalid="true"]');
    if (invalid != null) {
      const input = invalid.querySelector<HTMLElement>(
        'input[type="text"], input[type="tel"], textarea',
      );
      (input ?? invalid).focus();
      return;
    }
    // Sin campos por corregir: los platillos que no se pueden pedir, si los hay (están arriba, lejos del botón).
    issuesRef.current?.focus();
    // Se repite con cada intento, con cada rechazo y cuando la cotización encuentra platillos con problema; no cuando el
    // cliente va corrigiendo campos: el foco se le iría de las manos.
  }, [attempts, rejectionId, issues.length]);

  // Con la hoja abierta el rechazo ya se está viendo: la barra no tiene que repetirlo. Sin lista de dependencias, el efecto
  // corre después de cada pintada, y la condición hace que solo haga algo una vez por rechazo.
  useEffect(() => {
    if (rejection?.seen === false) sending.markRejectionSeen();
  });

  const change = (patch: Partial<CheckoutForm>) => {
    // Se parte de lo ya acomodado: así cambiar un campo conserva lo que se eligió solo. Pero si se acaba de pasar la hora,
    // se deja escrita: es lo que mantiene el aviso hasta que elija otra.
    const base = settled?.form ?? form;
    setForm({ ...base, ...(lost !== undefined && { day: form.day, slot: form.slot }), ...patch });
    // Lo que dijo el servidor de un campo deja de valer cuando el cliente lo cambia. Elegir otra hora también contesta lo
    // que dijo del día.
    const changed = new Set(Object.keys(patch) as Field[]);
    if (changed.has('slot')) changed.add('day');
    sending.clearRejection(changed);
  };

  const submit = () => {
    if (settled === undefined || slots === undefined) return;
    setTried(true);
    const { payment } = settled.choices;
    const missing = Object.keys(validate(settled.form)).length > 0;
    if (missing || payment === undefined || quote.data?.ok !== true) {
      setAttempts((n) => n + 1);
      return;
    }
    const input = orderInput(settled.form, payment, order.lines, quote.data.totalCents, feeCents);
    const when = whenText(slots, input.scheduled_for);
    const { remember: rememberAddress } = settled.form;
    setPointKey((n) => n + 1);
    onSend(newPending({ branchId, input, lines: order.lines, when, rememberAddress }, slots.now));
  };

  const isSending = sending.sendingFrom !== null;
  const frame = (children: ReactNode, footer?: ReactNode) => (
    <Sheet
      isOpen
      title="Confirmar pedido"
      // Mientras se envía, el carrito está cerrado: se regresa al menú, y la barra dice en qué va.
      backLabel={isSending ? 'Volver al menú' : 'Volver a tu pedido'}
      onClose={onClose}
      footer={footer}
    >
      {children}
    </Sheet>
  );
  if (order.lines.length === 0)
    return frame(
      <p className="text-lg text-ink-secondary">
        {isSending ? 'Enviando pedido…' : 'Tu pedido está vacío.'}
      </p>,
    );
  if (slots === undefined || settled === undefined)
    return frame(
      slotsResult.isError ? (
        <Notice tone="error" isLive>
          <p>No pudimos ver los horarios del restaurante. Revisa tu conexión.</p>
          <RetryButton onPress={() => void slotsResult.refetch()} />
        </Notice>
      ) : (
        <p role="status" className="text-lg text-ink-secondary">
          Viendo los horarios del restaurante…
        </p>
      ),
    );
  const notice = orderingNotice(slots);
  if (notice?.canOrder === false)
    return frame(
      <>
        <Notice tone="warning" isLive>
          {notice.message}
        </Notice>
        {slots.modes.map((m) => (
          <MissingDays key={m.service_mode} reasons={explainMissingDays(slots, m)} />
        ))}
      </>,
    );

  const { choices } = settled;
  const current = settled.form;
  // El total de antes: el que rechazó el servidor o, si no, el del carrito (que solo se compara si todo se puede pedir).
  const cartTotal = cart.lines.every((l) => l.status.kind === 'ok') ? cart.totalCents : null;
  const before = rejection?.previousTotal ?? cartTotal;
  // Mientras se recalcula no se compara: el total todavía es el de antes.
  const priceChanged =
    quote.data?.ok === true && !quote.isFetching && before !== null && before !== total;

  const previousFee = rejection?.previousFee ?? null;
  const feeChanged =
    previousFee !== null && !deliveryQuote.isFetching && previousFee.cents !== feeCents;

  // Los domicilios recordados y cuál es el que está escrito, si es uno de ellos.
  const written = addressOf(current);
  const savedIndex = addresses.findIndex((a) => sameAddress(a, written));

  const footer = (
    <>
      {feeChanged && (
        <Notice tone="warning" isLive>
          El envío cambió: era {previousFee.cents === null ? '' : 'de '}
          {feeText(previousFee.cents)} y ahora es {feeCents === null ? '' : 'de '}
          {feeText(feeCents)}. Revísalo antes de enviar tu pedido.
        </Notice>
      )}
      {priceChanged && (
        <Notice tone="warning" isLive>
          El precio cambió: tu pedido era de {formatMoney(before)} y ahora es de{' '}
          {formatMoney(total ?? 0)}. Revísalo antes de enviarlo.
        </Notice>
      )}
      {rejection?.failure != null && (
        <Notice tone="error" isLive>
          {rejection.failure}
        </Notice>
      )}
      {quote.isError && (
        <Notice tone="error" isLive>
          <p>
            {/* Si el servidor respondió con un error, la conexión del cliente no tiene la culpa. */}
            {quote.error instanceof QuoteError
              ? 'No pudimos calcular el total. Inténtalo en un momento.'
              : 'No pudimos calcular el total. Revisa tu conexión.'}
          </p>
          <RetryButton onPress={() => void quote.refetch()} />
        </Notice>
      )}
      <Button
        size="customer"
        icon="send"
        className="w-full"
        // Mientras envía o calcula el total, el botón espera e ignora más toques (CU-034).
        isPending={isSending || quote.isFetching || deliveryQuote.isFetching}
        onPress={submit}
      >
        {isSending ? (
          'Enviando pedido…'
        ) : totalWithFee === null ? (
          'Enviar pedido'
        ) : (
          <>
            Enviar pedido · <Money cents={totalWithFee} />
          </>
        )}
      </Button>
    </>
  );

  return frame(
    // `gap-6`: el mismo espacio que pone la hoja entre sus partes.
    <div ref={formRef} className="grid gap-6">
      {notice !== null && <Notice>{notice.message}</Notice>}
      {issues.length > 0 && (
        <div ref={issuesRef} tabIndex={-1} className="scroll-mt-4 outline-none">
          <Issues issues={issues} onFix={onClose} />
        </div>
      )}
      <FormField error={errors.mode} showError>
        <ChoiceGroup
          label="¿Cómo lo quieres?"
          size="customer"
          value={current.mode === '' ? [] : [current.mode]}
          onChange={([mode]) => {
            // Las horas y las formas de pago son de cada modalidad: al cambiarla, se vuelven a elegir.
            change({
              mode: mode === 'delivery' ? 'delivery' : 'pickup',
              day: '',
              slot: '',
              payment: '',
            });
          }}
        >
          {choices.modes.map((m) => (
            <Choice
              key={m.service_mode}
              value={m.service_mode}
              label={m.service_mode === 'pickup' ? 'Paso a recogerlo' : 'A domicilio'}
            />
          ))}
        </ChoiceGroup>
      </FormField>

      {current.mode === 'pickup' && (
        <p className="text-base text-ink-secondary">
          Lo recoges en {page.branch.name}
          {page.branch.address !== null && `, ${page.branch.address}`}.
        </p>
      )}

      {choices.mode !== undefined && (
        <>
          <FormField error={errors.day} showError>
            <ChoiceGroup
              label="¿Para cuándo?"
              size="customer"
              value={current.day === '' ? [] : [current.day]}
              onChange={([day]) => {
                change({ day: day ?? '', slot: '' });
              }}
            >
              {[
                // Una lista con `null` para lo que no va: React no lo pinta.
                choices.mode.asap_available ? (
                  <Choice key={ASAP} value={ASAP} label="Lo antes posible" />
                ) : null,
                ...choices.mode.days.map((d) => (
                  <Choice key={d.date} value={d.date} label={capitalize(dayName(slots, d.date))} />
                )),
              ]}
            </ChoiceGroup>
            <MissingDays reasons={explainMissingDays(slots, choices.mode)} />
          </FormField>
          {choices.day !== undefined && (
            <FormField error={errors.slot} showError>
              <ChoiceGroup
                label="¿A qué hora?"
                size="customer"
                value={current.slot === '' ? [] : [current.slot]}
                onChange={([slot]) => {
                  change({ slot: slot ?? '' });
                }}
              >
                {choices.day.slots.map((s) => (
                  <Choice
                    key={s.starts_at}
                    value={s.starts_at}
                    label={slotName(slots, choices.day?.date ?? '', s)}
                  />
                ))}
              </ChoiceGroup>
            </FormField>
          )}
        </>
      )}

      <FormField error={errors.name}>
        <TextField
          label="Tu nombre"
          icon="user"
          size="customer"
          // `autoComplete`: el celular ofrece los datos que ya tiene guardados, sin que Umami los guarde.
          autoComplete="name"
          maxLength={MAX_NAME}
          value={current.name}
          onChange={(name) => {
            change({ name });
          }}
          errorMessage={errors.name}
        />
      </FormField>
      <FormField error={errors.phone}>
        <TextField
          label="Teléfono (WhatsApp)"
          type="tel"
          icon="phone"
          size="customer"
          autoComplete="tel"
          description="Para avisarte de tu pedido."
          value={current.phone}
          onChange={(phone) => {
            change({ phone });
          }}
          errorMessage={errors.phone}
        />
      </FormField>
      {current.mode === 'delivery' && (
        <>
          {addresses.length > 0 && (
            <div className="grid justify-items-start gap-2">
              <ChoiceGroup
                label="¿A dónde lo llevamos?"
                size="customer"
                value={[savedIndex === -1 ? OTHER_ADDRESS : String(savedIndex)]}
                onChange={([choice]) => {
                  const saved = addresses[Number(choice)]; // «otro» no es un número: `undefined`.
                  setPointKey((n) => n + 1);
                  change(saved ?? { address: '', references: '', location: null });
                }}
              >
                {[
                  ...addresses.map((a, i) => (
                    <Choice key={a.address} value={String(i)} label={a.address} />
                  )),
                  <Choice key={OTHER_ADDRESS} value={OTHER_ADDRESS} label="Otro domicilio" />,
                ]}
              </ChoiceGroup>
              <Button variant="ghost" size="customer" icon="delete" onPress={forget}>
                Borrar domicilios guardados
              </Button>
            </div>
          )}
          <FormField error={errors.address}>
            <TextField
              label="Dirección"
              icon="location"
              size="customer"
              autoComplete="street-address"
              description="Calle, número y colonia."
              maxLength={MAX_ADDRESS}
              value={current.address}
              onChange={(address) => {
                change({ address });
              }}
              errorMessage={errors.address}
            />
          </FormField>
          <FormField error={errors.references}>
            <TextField
              label="Señas para encontrarla (opcional)"
              placeholder="Por ejemplo: portón azul"
              size="customer"
              maxLength={MAX_REFERENCES}
              value={current.references}
              onChange={(references) => {
                change({ references });
              }}
              errorMessage={errors.references}
            />
          </FormField>
          {/* Sin la ubicación del restaurante no hay mapa que abrir ni envío que calcular. */}
          {page.branch.location !== null && (
            <FormField error={errors.location} showError>
              <DeliveryPoint
                key={pointKey}
                value={current.location}
                restaurant={page.branch.location}
                onChange={(location) => {
                  change({ location });
                }}
                onOpenMap={onOpenMap}
              />
            </FormField>
          )}
          {savedIndex === -1 && (
            <Switch
              label="Recordar este domicilio en este dispositivo"
              description={`Para tu próximo pedido. Guardamos hasta ${String(MAX_ADDRESSES)}, solo aquí; actívalo si el dispositivo es tuyo.`}
              isSelected={current.remember}
              onChange={(remember) => {
                change({ remember });
              }}
            />
          )}
        </>
      )}

      {choices.mode !== undefined && (
        <FormField error={errors.payment} showError>
          <ChoiceGroup
            label="¿Cómo vas a pagar?"
            size="customer"
            value={current.payment === '' ? [] : [current.payment]}
            onChange={([payment]) => {
              change({ payment: payment ?? '' });
            }}
          >
            {choices.payments.map((p) => (
              <Choice key={paymentId(p)} value={paymentId(p)} label={paymentName(p)} />
            ))}
          </ChoiceGroup>
          {choices.payment?.timing === 'prepay' && (
            <p className="text-sm text-ink-secondary">{TRANSFER_NOTE}</p>
          )}
        </FormField>
      )}

      <FormField error={errors.notes}>
        <TextArea
          label="Nota para el restaurante (opcional)"
          rows={2}
          maxLength={MAX_NOTES}
          value={current.notes}
          onChange={(notes) => {
            change({ notes });
          }}
          errorMessage={errors.notes}
        />
      </FormField>

      {total !== null && totalWithFee !== null && (
        <Card className="grid gap-2">
          {isDelivery && (
            <>
              <SumRow label="Subtotal" cents={total} />
              {deliveryQuote.data !== undefined && feeCents !== null ? (
                <SumRow label={feeLabel(deliveryQuote.data)} cents={feeCents} />
              ) : (
                <div className="flex justify-between gap-3 text-base">
                  <span>Envío</span>
                  <span>{deliveryQuote.isFetching ? 'Calculando…' : 'Por confirmar'}</span>
                </div>
              )}
            </>
          )}
          <SumRow label="Total" cents={totalWithFee} strong />
          {isDelivery && feeCents === null && !deliveryQuote.isFetching && (
            <p className="text-sm text-ink-secondary">
              {point !== null && deliveryQuote.data?.pending_reason === 'beyond_max_distance'
                ? 'Tu domicilio está más lejos de lo que normalmente llevamos: el restaurante te dice si puede y cuánto cuesta el envío.'
                : point !== null && date === undefined
                  ? 'Elige para cuándo lo quieres y te decimos cuánto cuesta el envío.'
                  : 'Falta sumar el envío: el restaurante te dice cuánto es al confirmar tu pedido.'}
            </p>
          )}
          {point !== null && deliveryQuote.isError && !deliveryQuote.isFetching && (
            <Notice tone="warning" isLive>
              <p>No pudimos calcular el envío. Puedes pedir así o volver a intentarlo.</p>
              <RetryButton onPress={() => void deliveryQuote.refetch()} />
            </Notice>
          )}
        </Card>
      )}
    </div>,
    footer,
  );
}
