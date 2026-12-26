/**
 * La página de seguimiento de un pedido, `/seguimiento/<enlace>` (CU-003, ADR-0033; boceto
 * `ux/bocetos/cliente-seguimiento.png`): el folio, en qué va, los pasos, a dónde transferir y cómo hablar con el restaurante.
 *
 * Se actualiza sola mientras está abierta ({@link useTracking}). No trae datos de la persona: el enlace se puede
 * reenviar. «Pedir factura», que está en el boceto, llega con la facturación (3.1).
 *
 * @packageDocumentation
 */

import type { UmamiClient } from '@umami/api-client';
import { Link } from '@tanstack/react-router';
import { Button, Card, Icon, StatusBadge, cx, focusRingNative, restaurantTheme } from '@umami/ui';
import { useEffect, type ReactNode } from 'react';

import { POWERED_BY, RestaurantLogo } from '../storefront/StorefrontPage';
import { isNotFound, type Tracking } from './api';
import {
  STATUS_VIEW,
  modeName,
  promiseText,
  questionMessage,
  stepsOf,
  trackingTitle,
  whenOf,
} from './describe';
import { useTracking } from './live';
import {
  CallRestaurant,
  OrderSummary,
  StaleNotice,
  StatusText,
  TransferDetails,
  WhatsappButton,
} from './parts';

/** La página de seguimiento: busca el pedido por su enlace y lo mantiene al día. */
export function TrackingPage({ api, token }: { api: UmamiClient; token: string }) {
  const { data, error, isError, dataUpdatedAt, isFetching, refetch } = useTracking(api, token);
  useEffect(() => {
    document.title = data === undefined ? 'Tu pedido' : trackingTitle(data);
  }, [data]);

  if (data !== undefined)
    return (
      <TrackedOrder tracking={data} stale={isError ? { updatedAt: dataUpdatedAt, error } : null} />
    );
  if (isNotFound(error))
    return (
      <Message title="No encontramos este pedido">
        <p className="text-lg text-ink-secondary">
          Revisa que el enlace esté completo. También puede ser que ya venció: sirve hasta 7 días
          después de la entrega.
        </p>
      </Message>
    );
  if (isError)
    return (
      <Message title="No pudimos cargar tu pedido">
        <p className="text-lg text-ink-secondary">Revisa tu conexión e inténtalo otra vez.</p>
        <Button size="customer" isPending={isFetching} onPress={() => void refetch()}>
          Reintentar
        </Button>
      </Message>
    );
  return (
    <Message title="Tu pedido">
      <p role="status" className="text-lg text-ink-secondary">
        Buscando tu pedido…
      </p>
    </Message>
  );
}

/** El marco sin restaurante: todavía no se sabe cuál es, o no se pudo saber. */
function Message({ title, children }: { title: string; children: ReactNode }) {
  return (
    <div className="flex min-h-dvh flex-col bg-surface-canvas text-ink">
      <main className="mx-auto grid w-full max-w-md flex-1 content-center gap-4 px-4 py-8">
        <h1 className="text-2xl font-bold">{title}</h1>
        {children}
      </main>
      <footer className="px-4 py-6 text-center text-xs text-ink-muted">{POWERED_BY}</footer>
    </div>
  );
}

/** El pedido encontrado. `stale` es de cuándo es lo que se ve y por qué no se pudo actualizar; `null` si está al día. */
function TrackedOrder({
  tracking,
  stale,
}: {
  tracking: Tracking;
  stale: { readonly updatedAt: number; readonly error: unknown } | null;
}) {
  const { restaurant, branch } = tracking;
  const theme = restaurantTheme(restaurant.brand_color);
  const view = STATUS_VIEW[tracking.status];
  const steps = stepsOf(tracking);
  return (
    <div style={theme.style} className="flex min-h-dvh flex-col bg-surface-canvas text-ink">
      <header
        className={
          theme.mode === 'solid'
            ? 'bg-brand text-on-brand'
            : 'border-b border-border-subtle bg-surface-raised text-ink'
        }
      >
        {theme.mode === 'decorative' && (
          <div aria-hidden="true" className="h-1.5 bg-brand-stripe" />
        )}
        <div className="mx-auto flex w-full max-w-md items-center gap-4 px-4 py-4">
          <div className="min-w-0 flex-1">
            {/* No es el título de la página (ese es el pedido), así que no es un encabezado. */}
            <p className="text-xl font-bold">{restaurant.name}</p>
            <p className="text-base">
              {branch.name}
              {branch.address !== null && ` · ${branch.address}`}
            </p>
          </div>
          {restaurant.logo_url !== null && (
            <RestaurantLogo key={restaurant.logo_url} src={restaurant.logo_url} />
          )}
        </div>
      </header>
      <main className="mx-auto grid w-full max-w-md flex-1 content-start gap-5 px-4 py-4">
        {stale !== null && <StaleNotice tracking={tracking} {...stale} />}
        <Card className="grid justify-items-center gap-2 text-center">
          <h1 className="grid gap-1">
            <span className="text-sm text-ink-secondary">Tu pedido</span>
            {/* `break-all`: un folio largo no se sale de la tarjeta en un celular angosto. */}
            <span className="text-2xl font-bold break-all tabular-nums">{tracking.folio}</span>
          </h1>
          {/* `status`: cuando el estado cambia solo, el lector de pantalla lo dice sin mover el foco. */}
          <div role="status" className="grid justify-items-center gap-2">
            <StatusBadge status={view.status} label={view.label} icon={view.icon} size="lg" />
            <div className="grid gap-1 text-lg">
              <StatusText tracking={tracking} />
            </div>
          </div>
          <p className="text-base text-ink-secondary">
            {modeName(tracking.service_mode)}
            {/* Con la hora estimada a la vista, la que pidió sobra: dos horas distintas confunden. */}
            {promiseText(tracking, false) === null && ` · ${whenOf(tracking)}`}
          </p>
        </Card>
        {steps.length > 0 && (
          <ol className="grid gap-3" aria-label="Pasos de tu pedido">
            {steps.map(({ label, done, time }) => (
              <li key={label} className="flex items-center gap-3">
                <span
                  className={cx(
                    'grid size-8 shrink-0 place-items-center rounded-full',
                    done
                      ? 'bg-status-ready text-status-ready-on'
                      : 'border border-border-strong text-ink-muted',
                  )}
                >
                  <Icon
                    name={done ? 'ready' : 'pending'}
                    label={done ? 'Hecho:' : 'Falta:'}
                    size={18}
                  />
                </span>
                <span className={done ? 'font-semibold' : 'text-ink-muted'}>{label}</span>
                {time !== null && (
                  <span className="ml-auto text-sm text-ink-muted tabular-nums">{time}</span>
                )}
              </li>
            ))}
          </ol>
        )}
        <TransferDetails tracking={tracking} />
        <OrderSummary tracking={tracking} />
        {branch.whatsapp_phone === null ? (
          <CallRestaurant phone={branch.phone}>¿Dudas? Llama al restaurante:</CallRestaurant>
        ) : (
          <WhatsappButton
            phone={branch.whatsapp_phone}
            message={questionMessage(tracking)}
            variant="secondary"
          >
            Escribir por WhatsApp
          </WhatsappButton>
        )}
        {branch.slug !== null && (
          <Link
            to="/$slug"
            params={{ slug: branch.slug }}
            className={cx(
              'flex min-h-touch-customer items-center justify-self-center font-semibold underline',
              focusRingNative,
            )}
          >
            Ver el menú
          </Link>
        )}
      </main>
      <footer className="px-4 py-6 text-center text-xs text-ink-muted">{POWERED_BY}</footer>
    </div>
  );
}
