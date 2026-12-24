// Los datos de la página que la API escribe dentro del HTML (ADR-0029 §4).

import { afterEach, describe, expect, it } from 'vitest';

import { elMachin } from '../test/fixtures';
import { EMBEDDED_STOREFRONT_ID, readEmbeddedStorefront } from './embedded';

/** Pone en el documento el `<script>` con los datos, como lo hará la API. */
function embed(text: string) {
  const script = document.createElement('script');
  script.id = EMBEDDED_STOREFRONT_ID;
  script.type = 'application/json';
  script.textContent = text;
  document.body.append(script);
}

afterEach(() => {
  document.getElementById(EMBEDDED_STOREFRONT_ID)?.remove();
});

describe('readEmbeddedStorefront', () => {
  it('usa los datos si son de la misma dirección, sin importar las mayúsculas', () => {
    embed(JSON.stringify(elMachin));
    expect(readEmbeddedStorefront(document, 'mariscos-ficticios')).toEqual(elMachin);
    expect(readEmbeddedStorefront(document, 'Mariscos-Ficticios')).toEqual(elMachin);
  });

  it('no los usa si son de otra dirección (el cliente pasó a otra sucursal)', () => {
    embed(JSON.stringify(elMachin));
    expect(readEmbeddedStorefront(document, 'tacos-norte')).toBeUndefined();
  });

  it.each([
    ['vacío', ''],
    ['texto que no es JSON', '{ esto no es JSON'],
    ['JSON sin dirección', '{"menu": {}}'],
    ['null', 'null'],
  ])('con un contenido %s, se pide a la API', (_name, text) => {
    embed(text);
    expect(readEmbeddedStorefront(document, 'mariscos-ficticios')).toBeUndefined();
  });

  it('sin el <script> (en desarrollo, con Vite), se pide a la API', () => {
    expect(readEmbeddedStorefront(document, 'mariscos-ficticios')).toBeUndefined();
  });
});
