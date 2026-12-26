// Cuándo el mapa está listo y cuándo no se va a poder ver. MapLibre es falso: jsdom no dibuja. Los avisos que manda son los
// que se vieron en un navegador real con las calles bloqueadas (revisión de la 1.4.5).

import { describe, expect, it, vi } from 'vitest';

import { createDeliveryMap } from './map-engine';

/** Las funciones que el mapa registró, por aviso. */
const listeners = vi.hoisted(() => new Map<string, (event: unknown) => void>());
vi.mock('maplibre-gl', () => ({
  setWorkerUrl: () => undefined,
  Map: class {
    touchZoomRotate = { disableRotation: () => undefined };
    keyboard = { disableRotation: () => undefined };
    on = (name: string, listener: (event: unknown) => void) => listeners.set(name, listener);
    once = this.on;
    getStyle = () => ({ layers: [] });
  },
}));
vi.mock('maplibre-gl/dist/maplibre-gl-worker.mjs?worker&url', () => ({ default: 'worker.js' }));

/** Abre un mapa y le manda esos avisos en orden. Devuelve qué contestó. */
function openAndFire(events: readonly (readonly [string, unknown?])[]) {
  listeners.clear();
  const answers: string[] = [];
  createDeliveryMap({
    container: document.createElement('div'),
    center: { lat: 20, lng: -104 },
    zoom: 14,
    onReady: () => answers.push('listo'),
    onMove: () => undefined,
    onFail: () => answers.push('falla'),
  });
  for (const [name, event = {}] of events) listeners.get(name)?.(event);
  return answers;
}

const style = ['style.load'] as const;
const loaded = ['sourcedata', { tile: { state: 'loaded' } }] as const;
const missing = ['sourcedata', { tile: { state: 'errored' } }] as const;

describe('el mapa', () => {
  it('está listo cuando llegaron calles, aunque falte algún pedazo', () => {
    expect(openAndFire([style, loaded, ['error'], ['load']])).toEqual(['listo']);
  });

  it.each([
    ['el estilo no llegó', [['error']]],
    ['el estilo llegó y las calles no', [style, ['error'], ['sourcedata'], ['load']]],
    ['el proveedor no tiene ese pedazo', [style, missing, ['load']]],
  ] as const)('no se puede ver si %s', (_, events) => {
    expect(openAndFire(events)).toEqual(['falla']);
  });
});
