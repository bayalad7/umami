/**
 * La ubicación a donde se lleva un pedido, sin pantalla: qué es un punto y cómo pedírselo al celular (CU-044, ADR-0032).
 *
 * @packageDocumentation
 */

import type { Schemas } from '@umami/api-client';

/** Un punto del mapa: latitud y longitud. */
export type GeoPoint = Schemas['GeoPoint'];

/**
 * El margen de error más grande con el que se acepta la ubicación del celular sin revisarla en el mapa, en metros. Dentro de
 * un edificio o con el GPS apagado, el celular puede equivocarse por kilómetros: con eso no se cobra.
 */
export const MAX_ACCURACY_M = 100;

/** Cuánto se espera al GPS. */
const LOCATE_TIMEOUT_MS = 10_000;

/** Lo que respondió el celular. */
export type LocateResult =
  | { readonly kind: 'found'; readonly point: GeoPoint; readonly accuracyM: number }
  /** El cliente (o su navegador) no dio permiso. */
  | { readonly kind: 'denied' }
  /** Dio permiso, pero no hubo respuesta a tiempo. */
  | { readonly kind: 'failed' };

/** Un punto con seis decimales (unos 11 cm), los mismos que guarda el servidor. */
export function roundPoint({ lat, lng }: GeoPoint): GeoPoint {
  return { lat: Number(lat.toFixed(6)), lng: Number(lng.toFixed(6)) };
}

/** Si dos puntos son el mismo. `null` es no tener punto. */
export function samePoint(a: GeoPoint | null, b: GeoPoint | null): boolean {
  return a === null || b === null ? a === b : a.lat === b.lat && a.lng === b.lng;
}

/** Los metros que mide un grado de latitud. */
const METERS_PER_DEGREE = 111_195;

/**
 * Si dos puntos están a menos de `meters` metros. Solo sirve de cerca (trata el suelo como plano) y no se usa para cobrar: la
 * distancia del envío la calcula el servidor.
 */
export function isNear(a: GeoPoint, b: GeoPoint, meters: number): boolean {
  const north = (a.lat - b.lat) * METERS_PER_DEGREE;
  // Un grado de longitud mide menos mientras más lejos del ecuador.
  const east = (a.lng - b.lng) * METERS_PER_DEGREE * Math.cos((a.lat * Math.PI) / 180);
  return Math.hypot(north, east) < meters;
}

/**
 * Si este navegador puede dar la ubicación. Sin HTTPS (`isSecureContext`) no la da nunca y contesta como si el cliente hubiera
 * dicho que no, así que no se ofrece. `localhost` cuenta como seguro.
 */
export function canLocate(): boolean {
  return window.isSecureContext && 'geolocation' in navigator;
}

/**
 * Le pregunta al celular dónde está. El navegador pide permiso la primera vez. Nunca lanza un error.
 *
 * Concepto — `new Promise`: `getCurrentPosition` es de las funciones viejas que avisan llamando a otra función. Envolverla
 * en una promesa deja usarla con `await`, como las demás.
 */
export function locate(): Promise<LocateResult> {
  return new Promise((resolve) => {
    navigator.geolocation.getCurrentPosition(
      ({ coords }) => {
        resolve({
          kind: 'found',
          point: roundPoint({ lat: coords.latitude, lng: coords.longitude }),
          accuracyM: coords.accuracy,
        });
      },
      (error) => {
        resolve({ kind: error.code === error.PERMISSION_DENIED ? 'denied' : 'failed' });
      },
      // `enableHighAccuracy`: usa el GPS y no solo la red. `maximumAge: 0`: una ubicación de ahora, no una guardada.
      { enableHighAccuracy: true, timeout: LOCATE_TIMEOUT_MS, maximumAge: 0 },
    );
  });
}
