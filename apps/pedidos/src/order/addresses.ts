/**
 * Los domicilios que el cliente pidió recordar en su dispositivo (ADR-0031 §7, cambiado en la 1.4.5).
 *
 * Son datos personales, así que se guardan solo si el cliente lo pide («Recordar este domicilio en este dispositivo»,
 * apagado de fábrica), son pocos y se pueden borrar ahí mismo. No llevan nombre ni teléfono, y no salen del dispositivo
 * hasta que se manda un pedido.
 *
 * Son del dispositivo y no de una sucursal: la casa del cliente es la misma pida donde pida.
 *
 * @packageDocumentation
 */

import { samePoint, type GeoPoint } from './location';
import { createPersistedStore, isRecord, parseJson, type PersistedStore } from './persisted';

/** Un domicilio recordado. */
export interface SavedAddress {
  readonly address: string;
  /** Las señas; vacío si no hay. */
  readonly references: string;
  /** El punto del mapa; `null` si no lo marcó. */
  readonly location: GeoPoint | null;
}

/** Cuántos se recuerdan. Al guardar otro, se olvida el que hace más que no se usa. */
export const MAX_ADDRESSES = 3;
/** Dónde se guardan. */
export const ADDRESSES_KEY = 'umami.domicilios';

const VERSION = 1;
const NONE: readonly SavedAddress[] = [];

/** Si un valor guardado es un punto del mapa. */
function isPoint(value: unknown): value is GeoPoint {
  return (
    isRecord(value) &&
    typeof value.lat === 'number' &&
    typeof value.lng === 'number' &&
    Math.abs(value.lat) <= 90 &&
    Math.abs(value.lng) <= 180
  );
}

/** Si un valor guardado es un domicilio. */
function isSavedAddress(value: unknown): value is SavedAddress {
  return (
    isRecord(value) &&
    typeof value.address === 'string' &&
    value.address !== '' &&
    typeof value.references === 'string' &&
    (value.location === null || isPoint(value.location))
  );
}

/** Crea el almacén. Hay una sola lista: la «sucursal» de {@link PersistedStore} se ignora. */
export function createAddressBook(
  storage: Storage | undefined,
): PersistedStore<readonly SavedAddress[]> {
  return createPersistedStore<readonly SavedAddress[]>({
    storage,
    keyOf: () => ADDRESSES_KEY,
    parse: (text) => {
      const saved = parseJson(text);
      if (!isRecord(saved) || saved.version !== VERSION || !Array.isArray(saved.addresses))
        return NONE;
      return saved.addresses.filter(isSavedAddress).slice(0, MAX_ADDRESSES);
    },
    serialize: (addresses) =>
      addresses.length === 0 ? null : JSON.stringify({ version: VERSION, addresses }),
  });
}

/** Si dos domicilios son el mismo, con sus señas y su punto. */
export function sameAddress(a: SavedAddress, b: SavedAddress): boolean {
  return (
    a.address === b.address && a.references === b.references && samePoint(a.location, b.location)
  );
}

/**
 * La lista después de pedir a un domicilio: queda al principio si el cliente pidió recordarlo o si ya estaba guardado. Así el
 * que se olvida es el que hace más que no se usa, y no el que se guardó primero.
 */
export function afterOrder(
  addresses: readonly SavedAddress[],
  used: SavedAddress,
  remember: boolean,
): readonly SavedAddress[] {
  return remember || addresses.some((a) => sameAddress(a, used))
    ? withAddress(addresses, used)
    : addresses;
}

/**
 * Agrega un domicilio al principio. Si ya estaba escrito igual, se queda el nuevo: el cliente pudo corregir las señas o el
 * punto.
 */
export function withAddress(
  addresses: readonly SavedAddress[],
  added: SavedAddress,
): readonly SavedAddress[] {
  const text = added.address.toLowerCase();
  return [added, ...addresses.filter((a) => a.address.toLowerCase() !== text)].slice(
    0,
    MAX_ADDRESSES,
  );
}
