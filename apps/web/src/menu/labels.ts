/**
 * Cómo se llama en pantalla cada valor del contrato del menú: las estaciones y las unidades de una presentación.
 *
 * @packageDocumentation
 */

import type { Schemas } from '@umami/api-client';

/** El tipo de estación donde se prepara un producto. */
export const stationKindLabels: Readonly<Record<Schemas['StationKind'], string>> = {
  cold: 'Fría',
  hot: 'Caliente',
  bar: 'Barra',
};

/** Cómo se vende una presentación. */
export const unitLabels: Readonly<Record<Schemas['VariantUnit'], string>> = {
  size: 'Tamaño (½ litro, litro, kilo)',
  piece: 'Pieza',
  unit: 'De uno en uno',
};

/** Las opciones de un `Select` a partir de uno de estos diccionarios, en su orden. */
export function optionsOf<K extends string>(labels: Readonly<Record<K, string>>) {
  // Object.entries pierde el tipo de la llave; `as` lo regresa (las llaves son exactamente las de `labels`).
  return (Object.entries(labels) as [K, string][]).map(([id, label]) => ({ id, label }));
}
