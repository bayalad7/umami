/**
 * «Marca tu domicilio»: el mapa con el marcador al centro (CU-044, ADR-0032).
 *
 * Cómo funciona:
 * - El marcador está quieto y el cliente mueve el mapa debajo, con un dedo o con las flechas del teclado.
 * - El mapa se abre en el restaurante, en el punto que ya tenía o donde cree estar el celular. Nada se acepta solo: el punto
 *   vale hasta que el cliente toca «Usar este punto», y si el marcador sigue en el restaurante, se le pide moverlo.
 * - Si el mapa no se puede ver (sin red, sin WebGL, proveedor caído), se dice y el pedido sigue sin él.
 *
 * @packageDocumentation
 */

import { Button, Icon, IconButton, Notice, Sheet } from '@umami/ui';
import { useEffect, useRef, useState } from 'react';

import { isNear, roundPoint, type GeoPoint } from './location';
import type { DeliveryMap } from './map-engine';

/** Dónde se abre el mapa. */
export interface MapStart {
  readonly center: GeoPoint;
  /** Si el centro es solo el restaurante, o de verdad se acerca al domicilio. */
  readonly from: 'restaurant' | 'saved' | 'device';
  /** El margen de error del celular en metros, si el centro salió de él. */
  readonly accuracyM?: number;
}

/** Cuánto se espera al mapa antes de decir que no se pudo. */
export const MAP_TIMEOUT_MS = 20_000;
/** A menos de esto del restaurante, el marcador es que no se movió. */
const RESTAURANT_RADIUS_M = 25;
/** El acercamiento: la colonia si no se sabe dónde vive; la calle si ya se sabe. */
const ZOOM = { restaurant: 14, saved: 17, device: 16 } as const;

/** El margen de error en palabras: «200 m» o «3 km». */
function accuracyText(meters: number): string {
  return meters < 1000
    ? `${String(Math.ceil(meters / 50) * 50)} m`
    : `${String(Math.ceil(meters / 1000))} km`;
}

/** El recuadro donde MapLibre dibuja. Avisa cuando se ve o cuando no se va a poder. */
function MapView({
  start,
  onReady,
  onMove,
  onFail,
}: {
  start: MapStart;
  onReady: (map: DeliveryMap) => void;
  onMove: () => void;
  onFail: () => void;
}) {
  const container = useRef<HTMLDivElement>(null);
  // El mapa se crea una sola vez, con lo que había al abrir; las funciones cambian en cada pintada y se leen al usarlas.
  const latest = useRef({ start, onReady, onMove, onFail });
  useEffect(() => {
    latest.current = { start, onReady, onMove, onFail };
  });
  useEffect(() => {
    const { center, from } = latest.current.start;
    let map: DeliveryMap | undefined;
    // `isOver`: ya se vio, ya falló o ya se cerró la hoja. Lo que llegue después no cuenta.
    let isOver = false;
    const settle = (then: () => void) => {
      if (isOver) return;
      isOver = true;
      clearTimeout(timer);
      then();
    };
    const fail = () => {
      settle(() => {
        latest.current.onFail();
      });
    };
    const timer = setTimeout(fail, MAP_TIMEOUT_MS);
    // Concepto — `import()`: descarga un archivo en ese momento, no al abrir la página.
    import('./map-engine')
      .then(({ createDeliveryMap }) => {
        if (isOver || container.current === null) return;
        map = createDeliveryMap({
          container: container.current,
          center,
          zoom: ZOOM[from],
          onReady: (ready) => {
            settle(() => {
              latest.current.onReady(ready);
            });
          },
          onMove: () => {
            latest.current.onMove();
          },
          onFail: fail,
        });
      })
      .catch(fail);
    return () => {
      isOver = true;
      clearTimeout(timer);
      map?.destroy();
    };
  }, []);
  return <div ref={container} className="h-full w-full" />;
}

/** Props de {@link MapSheet}. */
export interface MapSheetProps {
  readonly start: MapStart;
  /** Dónde está la sucursal. */
  readonly restaurant: GeoPoint;
  /** El cliente aceptó un punto. */
  readonly onConfirm: (point: GeoPoint) => void;
  /** Volver sin cambiar nada. */
  readonly onClose: () => void;
}

/** La hoja del mapa. */
export function MapSheet({ start, restaurant, onConfirm, onClose }: MapSheetProps) {
  const [status, setStatus] = useState<'loading' | 'ready' | 'failed'>('loading');
  const [isUnmoved, setIsUnmoved] = useState(false);
  const map = useRef<DeliveryMap | null>(null);

  const confirm = () => {
    if (map.current === null) return;
    const point = roundPoint(map.current.center());
    // Si el marcador se quedó en el restaurante, aceptarlo cobraría un kilómetro por un domicilio que nadie marcó.
    if (isNear(point, restaurant, RESTAURANT_RADIUS_M)) setIsUnmoved(true);
    else onConfirm(point);
  };

  const failed = status === 'failed';
  return (
    <Sheet
      isOpen
      title="Marca tu domicilio"
      backLabel="Volver sin marcar"
      onClose={onClose}
      footer={
        failed ? (
          <Button size="customer" className="w-full" onPress={onClose}>
            Seguir sin el mapa
          </Button>
        ) : (
          <>
            {isUnmoved && (
              <Notice tone="warning" isLive>
                El marcador sigue en el restaurante. Mueve el mapa hasta tu domicilio.
              </Notice>
            )}
            <Button
              size="customer"
              icon="location"
              className="w-full"
              isPending={status === 'loading'}
              onPress={confirm}
            >
              Usar este punto
            </Button>
          </>
        )
      }
    >
      {failed ? (
        <Notice tone="error" isLive>
          <p className="font-semibold">No pudimos mostrar el mapa.</p>
          <p>Puedes pedir sin él: el restaurante te confirma cuánto cuesta el envío.</p>
          <Button
            variant="secondary"
            size="customer"
            className="w-fit"
            onPress={() => {
              setStatus('loading');
            }}
          >
            Reintentar
          </Button>
        </Notice>
      ) : (
        <>
          <p className="text-base text-ink-secondary">
            {start.accuracyM === undefined
              ? 'Mueve el mapa hasta que el marcador quede en tu domicilio.'
              : `Tu celular no está seguro de dónde estás: puede fallar por ${accuracyText(start.accuracyM)}. Mueve el mapa hasta que el marcador quede en tu domicilio.`}
          </p>
          <div className="relative h-[60dvh] min-h-64 overflow-hidden rounded-md border border-border-strong bg-surface-sunken">
            <MapView
              start={start}
              onReady={(ready) => {
                map.current = ready;
                setStatus('ready');
              }}
              onMove={() => {
                setIsUnmoved(false); // El aviso ya se atendió.
              }}
              onFail={() => {
                map.current = null;
                setStatus('failed');
              }}
            />
            {status === 'loading' ? (
              <p
                role="status"
                className="absolute inset-0 grid place-content-center text-lg text-ink-secondary"
              >
                Cargando el mapa…
              </p>
            ) : (
              <>
                {/* La punta del marcador, no su centro, es la que señala: por eso sube toda su altura. No estorba al mapa
                    (`pointer-events-none`). */}
                <span className="pointer-events-none absolute top-1/2 left-1/2 -translate-x-1/2 -translate-y-full text-accent">
                  {/* Relleno: con el puro contorno se perdía entre las calles. */}
                  <Icon name="location" size={48} className="fill-surface-raised" />
                </span>
                {/* El fondo: el botón secundario es transparente y las calles se verían a través. */}
                <div className="absolute top-2 right-2 grid gap-2">
                  <span className="rounded-md bg-surface-raised">
                    <IconButton
                      icon="add"
                      label="Acercar el mapa"
                      variant="secondary"
                      onPress={() => map.current?.zoomBy(1)}
                    />
                  </span>
                  <span className="rounded-md bg-surface-raised">
                    <IconButton
                      icon="subtract"
                      label="Alejar el mapa"
                      variant="secondary"
                      onPress={() => map.current?.zoomBy(-1)}
                    />
                  </span>
                </div>
              </>
            )}
          </div>
        </>
      )}
    </Sheet>
  );
}
