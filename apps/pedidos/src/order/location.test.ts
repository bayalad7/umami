// Los puntos del mapa y los domicilios recordados, sin pantalla.

import { describe, expect, it } from 'vitest';

import { ADDRESSES_KEY, createAddressBook, withAddress, type SavedAddress } from './addresses';
import { isNear, roundPoint, samePoint } from './location';

const home: SavedAddress = {
  address: 'Calle Inventada 123',
  references: '',
  location: { lat: 32.55, lng: -117 },
};

describe('puntos', () => {
  it('se redondean a seis decimales, como en el servidor', () => {
    expect(roundPoint({ lat: 32.12345678, lng: -117.00000049 })).toEqual({
      lat: 32.123457,
      lng: -117,
    });
  });

  it('isNear mide en metros, también a lo ancho', () => {
    const origin = { lat: 60, lng: 10 };
    // A 60° un grado de longitud mide la mitad: 0.0004° son unos 22 m, no 44.
    expect(isNear(origin, { lat: 60, lng: 10.0004 }, 25)).toBe(true);
    expect(isNear(origin, { lat: 60, lng: 10.0005 }, 25)).toBe(false);
    expect(isNear(origin, { lat: 60.0003, lng: 10 }, 25)).toBe(false);
  });

  it('no tener punto solo es igual a no tener punto', () => {
    expect(samePoint(null, null)).toBe(true);
    expect(samePoint(null, { lat: 0, lng: 0 })).toBe(false);
  });
});

describe('domicilios recordados', () => {
  it('quedan los tres últimos, y el mismo domicilio se corrige en lugar de repetirse', () => {
    let saved: readonly SavedAddress[] = [];
    for (const address of ['Uno', 'Dos', 'Tres', 'Cuatro'])
      saved = withAddress(saved, { ...home, address });
    expect(saved.map((a) => a.address)).toEqual(['Cuatro', 'Tres', 'Dos']);
    saved = withAddress(saved, { ...home, address: 'tres', references: 'Portón azul' });
    expect(saved.map((a) => a.address)).toEqual(['tres', 'Cuatro', 'Dos']);
    expect(saved[0]?.references).toBe('Portón azul');
  });

  it('lo guardado que no se entiende se descarta sin quejarse', () => {
    const bad = [{ ...home, location: { lat: 200, lng: 0 } }, { address: '' }, 7];
    localStorage.setItem(ADDRESSES_KEY, JSON.stringify({ version: 1, addresses: [home, ...bad] }));
    expect(createAddressBook(localStorage).get('')).toEqual([home]);
    localStorage.setItem(ADDRESSES_KEY, '{"version":9}');
    expect(createAddressBook(localStorage).get('')).toEqual([]);
  });

  it('borrarlos no deja nada en el dispositivo', () => {
    const book = createAddressBook(localStorage);
    book.set('', [home]);
    expect(localStorage.getItem(ADDRESSES_KEY)).toContain('Calle Inventada');
    book.set('', []);
    expect(localStorage.getItem(ADDRESSES_KEY)).toBeNull();
  });
});
