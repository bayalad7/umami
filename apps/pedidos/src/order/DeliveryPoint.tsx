/**
 * La parte del checkout que pregunta en qué punto del mapa se entrega (CU-044, ADR-0032): con la ubicación del celular o
 * marcándolo a mano. Es opcional: sin punto, el restaurante confirma el envío.
 *
 * @packageDocumentation
 */

import { Button, Icon, Notice } from '@umami/ui';
import { useEffect, useId, useRef, useState } from 'react';

import { MAX_ACCURACY_M, canLocate, locate, type GeoPoint } from './location';
import type { MapStart } from './MapSheet';

/** Props de {@link DeliveryPoint}. */
export interface DeliveryPointProps {
  /** El punto marcado; `null` si no hay. */
  readonly value: GeoPoint | null;
  /** Dónde está la sucursal: ahí se abre el mapa la primera vez. */
  readonly restaurant: GeoPoint;
  readonly onChange: (point: GeoPoint | null) => void;
  readonly onOpenMap: (start: MapStart) => void;
}

/**
 * El punto de entrega: marcarlo, cambiarlo o quitarlo.
 *
 * Quien lo usa le cambia su `key` cuando el cliente elige otro domicilio o envía: así una ubicación que el celular todavía
 * estaba buscando no reemplaza lo que ya eligió.
 */
export function DeliveryPoint({ value, restaurant, onChange, onOpenMap }: DeliveryPointProps) {
  const [isLocating, setIsLocating] = useState(false);
  const [problem, setProblem] = useState<string | null>(null);
  const titleId = useId();

  // El celular tarda segundos en responder y el cliente sigue escribiendo: al terminar se usan las funciones de entonces, no
  // las de cuando tocó el botón, que borrarían lo escrito. `null`: la hoja ya se cerró.
  const latest = useRef<Pick<DeliveryPointProps, 'onChange' | 'onOpenMap'> | null>(null);
  useEffect(() => {
    latest.current = { onChange, onOpenMap };
    return () => {
      latest.current = null;
    };
  });

  // Qué búsqueda sigue valiendo. El celular tarda hasta 10 segundos y no se le puede decir «ya no»: si mientras tanto el
  // cliente abre el mapa, el número cambia y la respuesta que llegue tarde se ignora.
  const search = useRef(0);

  const askDevice = async () => {
    search.current += 1;
    const mine = search.current;
    setIsLocating(true);
    setProblem(null);
    const result = await locate();
    if (latest.current === null || search.current !== mine) return;
    setIsLocating(false);
    if (result.kind === 'found') {
      if (result.accuracyM <= MAX_ACCURACY_M) latest.current.onChange(result.point);
      else
        latest.current.onOpenMap({
          center: result.point,
          from: 'device',
          accuracyM: result.accuracyM,
        });
      return;
    }
    setProblem(
      result.kind === 'denied'
        ? 'Tu navegador no nos dejó ver tu ubicación. Puedes marcarla en el mapa.'
        : 'No pudimos encontrar tu ubicación. Puedes marcarla en el mapa.',
    );
  };

  const openMap = () => {
    search.current += 1;
    setIsLocating(false);
    setProblem(null);
    onOpenMap(
      value === null
        ? { center: restaurant, from: 'restaurant' }
        : { center: value, from: 'saved' },
    );
  };

  return (
    <div role="group" aria-labelledby={titleId} className="grid gap-2">
      <p id={titleId} className="text-lg font-bold">
        Tu domicilio en el mapa (opcional)
      </p>
      {/* `role="status"`: el lector de pantalla dice que ya quedó marcado, sin moverle el foco. */}
      <p role="status" className="flex items-start gap-1 text-sm text-ink-secondary">
        {value === null ? (
          'Márcalo para ver cuánto cuesta el envío. Si no, el restaurante te lo dice al confirmar tu pedido.'
        ) : (
          <>
            <Icon name="success" size={16} className="mt-0.5 shrink-0" />
            <span>Ya está marcado. Revisa que sea el de este pedido.</span>
          </>
        )}
      </p>
      {problem !== null && (
        <Notice tone="warning" isLive>
          {problem}
        </Notice>
      )}
      <div className="flex flex-wrap gap-2">
        {value === null && canLocate() && (
          <Button
            variant="secondary"
            size="customer"
            icon="location"
            isPending={isLocating}
            onPress={() => void askDevice()}
          >
            {isLocating ? 'Buscando tu ubicación…' : 'Usar mi ubicación actual'}
          </Button>
        )}
        <Button variant="secondary" size="customer" onPress={openMap}>
          {value === null ? 'Marcar en el mapa' : 'Cambiar en el mapa'}
        </Button>
        {value !== null && (
          <Button
            variant="ghost"
            size="customer"
            onPress={() => {
              onChange(null);
            }}
          >
            Quitar el punto
          </Button>
        )}
      </div>
    </div>
  );
}
