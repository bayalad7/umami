/**
 * El mapa: lo único de Umami que conoce MapLibre (ADR-0032). Cambiar de librería o de proveedor es cambiar este archivo.
 *
 * Pesa más que el resto de la página, así que nadie lo importa directo: `MapSheet.tsx` lo pide con `import()` cuando el
 * cliente abre el mapa. Quien pasa a recoger nunca lo descarga.
 *
 * @packageDocumentation
 */

import { Map as MapLibre, setWorkerUrl, type ExpressionSpecification } from 'maplibre-gl';
// Concepto — «worker»: un hilo aparte del navegador. MapLibre dibuja ahí las calles para no trabar la pantalla. `?worker&url`
// es de Vite: compila ese archivo y regresa su dirección.
import workerUrl from 'maplibre-gl/dist/maplibre-gl-worker.mjs?worker&url';
import 'maplibre-gl/dist/maplibre-gl.css';

import type { GeoPoint } from './location';

setWorkerUrl(workerUrl);

const configuredStyle = import.meta.env.VITE_MAP_STYLE_URL;
/**
 * El estilo del mapa: qué se dibuja, con qué colores y de dónde salen las calles. Se cambia con `VITE_MAP_STYLE_URL` al
 * compilar (`.env.example`); vacía o sin ella, OpenFreeMap.
 */
const STYLE_URL =
  configuredStyle === undefined || configuredStyle === ''
    ? 'https://tiles.openfreemap.org/styles/liberty'
    : configuredStyle;

/** Un mapa ya dibujado. */
export interface DeliveryMap {
  /** El punto que está en el centro, debajo del marcador. */
  readonly center: () => GeoPoint;
  /** Acerca (`1`) o aleja (`-1`) sin mover el centro. */
  readonly zoomBy: (delta: number) => void;
  /** Quita el mapa y libera su memoria. */
  readonly destroy: () => void;
}

/** Cómo se abre un mapa. */
export interface DeliveryMapOptions {
  readonly container: HTMLElement;
  readonly center: GeoPoint;
  readonly zoom: number;
  /** Ya se ve completo. */
  readonly onReady: (map: DeliveryMap) => void;
  /** El cliente empezó a moverlo. */
  readonly onMove: () => void;
  /** No se va a poder ver: el proveedor no responde, o mandó el estilo pero ninguna calle. */
  readonly onFail: () => void;
}

/**
 * Cambia los nombres en inglés por los de español: OpenFreeMap escribe «Mexico City» donde aquí se lee «Ciudad de México».
 * Un lugar sin nombre en español se queda con el suyo. Un estilo de otro proveedor que no use `name_en` no cambia.
 */
function writeInSpanish(map: MapLibre): void {
  for (const layer of map.getStyle().layers) {
    if (layer.type !== 'symbol') continue;
    const text = JSON.stringify(layer.layout?.['text-field'] ?? null);
    if (!text.includes('"name_en"')) continue;
    // La regla es una lista de listas (`["get", "name_en"]`): se cambia como texto y se vuelve a leer.
    const spanish = JSON.parse(
      text.replaceAll('"name_en"', '"name:es"'),
    ) as ExpressionSpecification;
    map.setLayoutProperty(layer.id, 'text-field', spanish);
  }
}

/**
 * Dibuja un mapa. Lanza un error si el navegador no puede (sin WebGL 2).
 *
 * El marcador no es del mapa: está fijo en el centro de la pantalla y lo que se mueve es el mapa debajo. Así se usa con un
 * dedo, sin atinarle a un marcador chico, y también con las flechas del teclado, que MapLibre ya entiende.
 */
export function createDeliveryMap(options: DeliveryMapOptions): DeliveryMap {
  const map = new MapLibre({
    container: options.container,
    style: STYLE_URL,
    center: options.center,
    zoom: options.zoom,
    maxZoom: 19,
    // Siempre con el norte arriba y visto desde arriba: girarlo sin querer solo confunde.
    dragRotate: false,
    pitchWithRotate: false,
    touchPitch: false,
    // `compact: false`: los créditos de OpenStreetMap siempre a la vista, como pide su licencia, y no detrás de un botón.
    attributionControl: { compact: false },
    locale: { 'Map.Title': 'Mapa. Muévelo con las flechas del teclado y acércalo con + y -' },
  });
  map.touchZoomRotate.disableRotation();
  map.keyboard.disableRotation();

  const handle: DeliveryMap = {
    center: () => {
      const { lat, lng } = map.getCenter().wrap(); // `wrap`: tras darle la vuelta al mundo, la longitud sigue entre ±180.
      return { lat, lng };
    },
    zoomBy: (delta) => {
      map.zoomTo(map.getZoom() + delta);
    },
    destroy: () => {
      map.remove();
    },
  };

  let hasStyle = false;
  // Si ya llegó algún pedazo del mapa. MapLibre avisa `load` cuando no le queda nada por pedir, también si todo falló: sin
  // esto, el cliente marcaría su domicilio en un recuadro vacío.
  let hasTile = false;
  map.on('sourcedata', ({ tile }) => {
    // MapLibre no dice el tipo de `tile` (es `any`); solo interesa su estado, que es «errored» si el pedazo no existe.
    if ((tile as { state?: string } | undefined)?.state === 'loaded') hasTile = true;
  });
  map.once('style.load', () => {
    hasStyle = true;
    writeInSpanish(map);
  });
  map.once('load', () => {
    if (hasTile) options.onReady(handle);
    else options.onFail();
  });
  map.on('movestart', options.onMove);
  map.on('error', () => {
    // Sin el estilo no hay mapa. Ya con él, un error es de un pedazo del mapa; si no llega ninguno, lo dice `load`.
    if (!hasStyle) options.onFail();
  });
  return handle;
}
