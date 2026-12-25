// El pedido guardado en el dispositivo (CU-043): se conserva al recargar, cada sucursal tiene el suyo, dos pestañas ven lo
// mismo y nada de lo que haya guardado puede romper la página.

import { describe, expect, it, vi } from 'vitest';

import {
  MAX_LINES,
  createOrderStore,
  orderStorageKey,
  parseLines,
  type NewOrderLine,
} from './store';

const ceviche: NewOrderLine = {
  productId: 'ceviche',
  productName: 'Ceviche',
  variantId: 'litro',
  selections: { marisco: ['pescado'] },
  notes: '',
  quantity: 1,
};

describe('createOrderStore', () => {
  it('conserva el pedido al volver a abrir la página, sin decir que alguien acaba de agregar algo', () => {
    createOrderStore(localStorage).add('Centro', ceviche);
    const reopened = createOrderStore(localStorage).get('centro'); // La dirección no distingue mayúsculas.
    expect(reopened.lines).toMatchObject([ceviche]);
    expect(reopened.added).toBeNull();
  });

  it('cada sucursal tiene su pedido', () => {
    const store = createOrderStore(localStorage);
    store.add('centro', ceviche);
    expect(store.get('norte').lines).toEqual([]);
  });

  it('suma la cantidad de un platillo igual; con otra nota u otras opciones es otra línea', () => {
    const store = createOrderStore(localStorage);
    store.add('centro', ceviche);
    store.add('centro', { ...ceviche, quantity: 2 });
    store.add('centro', { ...ceviche, notes: 'Sin cebolla' });
    store.add('centro', { ...ceviche, selections: { marisco: ['camaron'] } });
    // Pasaría de 99: va en otra línea, en lugar de perder platillos.
    store.add('centro', { ...ceviche, quantity: 98 });
    expect(store.get('centro').lines.map((l) => l.quantity)).toEqual([3, 1, 1, 98]);
  });

  it('cambia, reemplaza y quita por línea; sin platillos no deja nada guardado', () => {
    const store = createOrderStore(localStorage);
    store.add('centro', ceviche);
    store.add('centro', { ...ceviche, notes: 'Sin cebolla' });
    const [first, second] = store.get('centro').lines;
    if (first === undefined || second === undefined) throw new Error('faltan líneas');
    store.setQuantity('centro', first.id, 5);
    store.replace('centro', second.id, { ...ceviche, variantId: 'kilo' });
    expect(store.get('centro')).toMatchObject({
      added: null,
      lines: [
        { id: first.id, quantity: 5 },
        { id: second.id, variantId: 'kilo', notes: '' },
      ],
    });
    store.remove('centro', first.id);
    store.remove('centro', second.id);
    expect(localStorage.getItem(orderStorageKey('centro'))).toBeNull();
  });

  it('no pasa de 100 platillos distintos: lo dice y no lo agrega, pero sí suma a uno que ya está', () => {
    const store = createOrderStore(localStorage);
    for (let i = 0; i < MAX_LINES; i++)
      expect(store.add('centro', { ...ceviche, notes: String(i) })).toBe(true);
    expect(store.add('centro', { ...ceviche, notes: 'otro' })).toBe(false);
    expect(store.add('centro', { ...ceviche, notes: '0' })).toBe(true);
    expect(store.get('centro').lines).toHaveLength(MAX_LINES);
    expect(store.get('centro').lines[0]?.quantity).toBe(2);
  });

  it('al enviarse quita lo enviado y deja lo que se agregó después', () => {
    const store = createOrderStore(localStorage);
    store.add('centro', ceviche);
    store.add('centro', { ...ceviche, notes: 'Sin cebolla' });
    const sent = store.get('centro').lines;
    store.add('centro', { ...ceviche, quantity: 2 }); // Se suma al primero, que ya se había enviado con uno.
    store.add('centro', { ...ceviche, variantId: 'kilo' });
    store.removeSent('centro', sent);
    expect(store.get('centro').lines).toMatchObject([
      { variantId: 'litro', notes: '', quantity: 2 },
      { variantId: 'kilo', quantity: 1 },
    ]);
  });

  it('se entera de lo que cambia en otra pestaña mientras alguien mira el pedido', () => {
    const store = createOrderStore(localStorage);
    const listener = vi.fn();
    const stop = store.subscribe(listener);
    expect(store.get('centro').lines).toEqual([]);
    // Otra pestaña guarda; el navegador avisa a esta con el evento `storage` (jsdom no lo manda solo).
    createOrderStore(localStorage).add('centro', ceviche);
    window.dispatchEvent(new StorageEvent('storage', { key: orderStorageKey('centro') }));
    expect(listener).toHaveBeenCalledTimes(1);
    expect(store.get('centro').lines).toHaveLength(1);
    stop();
    window.dispatchEvent(new StorageEvent('storage', { key: orderStorageKey('centro') }));
    expect(listener).toHaveBeenCalledTimes(1);
  });

  it('funciona en memoria si el navegador no deja guardar', () => {
    const refuse = () => {
      throw new Error('bloqueado');
    };
    const blocked = { getItem: refuse, setItem: refuse, removeItem: refuse } as unknown as Storage;
    for (const storage of [undefined, blocked]) {
      const store = createOrderStore(storage);
      store.add('centro', ceviche);
      expect(store.get('centro').lines).toHaveLength(1);
    }
  });

  it('regresa el mismo objeto mientras nada cambie (si no, React pintaría sin fin)', () => {
    const store = createOrderStore(localStorage);
    store.add('centro', ceviche);
    expect(store.get('centro')).toBe(store.get('centro'));
    expect(store.get('norte')).toBe(store.get('norte'));
  });
});

describe('parseLines', () => {
  const good = { ...ceviche, id: 'uno' };
  const saved = (lines: unknown, version: unknown = 1) => JSON.stringify({ version, lines });

  it('descarta lo que no se entiende y conserva los platillos buenos', () => {
    const bad = [
      null,
      'texto',
      { ...good, quantity: 0 },
      { ...good, quantity: 1.5 },
      { ...good, quantity: 100 },
      { ...good, notes: undefined },
      { ...good, selections: { marisco: 'pescado' } },
      { ...good, selections: [] },
    ];
    expect(parseLines(saved([...bad, good]))).toEqual([good]);
  });

  it('un texto roto, de otra versión o con otra forma es un pedido vacío', () => {
    for (const text of [null, '', '{', 'null', '[]', '7', saved('no'), saved([good], 2)])
      expect(parseLines(text)).toEqual([]);
  });
});
