// La primera vista que escribe Go y lo que pinta React tienen que ser la misma página (ADR-0029 §4, P-095).
//
// Por qué: la API manda el menú ya escrito en HTML para que se vea antes de que llegue el JavaScript; cuando llega,
// React borra esa vista y pinta la suya. Si las dos no fueran iguales, el cliente vería saltar la página. Esta prueba
// pinta con React las tres páginas que Go guarda en contracts/fixtures/pages/ y compara las dos versiones.
//
// Cómo se compara: las dos se convierten a una lista de líneas (una por elemento, con sus atributos en orden, y una por
// texto). Se ignora solo lo que no se ve ni cambia el significado: los atributos `data-*` que agrega el router, el
// orden de las clases y de los estilos, cómo se escapa una dirección (`%20` o espacio) y el valor del id que une cada
// tarjeta con su título (React lo inventa con `useId`, Go con el id del producto).

import { screen } from '@testing-library/react';
import { describe, expect, it } from 'vitest';

import type { Storefront } from './storefront/api';
import { completa, elMachin, firstView, taqueria } from './test/fixtures';
import { problem, renderApp } from './test/render-app';

/** Los atributos que nombran el título de una tarjeta: su valor depende de quién pinta. */
function isTitleLink(element: Element, name: string): boolean {
  return (
    (element.tagName === 'ARTICLE' && name === 'aria-labelledby') ||
    (element.tagName === 'H3' && name === 'id')
  );
}

/** El valor de un atributo, escrito igual venga de donde venga. */
function attributeValue(element: Element, name: string, value: string): string {
  if (isTitleLink(element, name)) return '(título de la tarjeta)';
  if (name === 'class') return value.split(/\s+/).filter(Boolean).sort().join(' ');
  if (name === 'style') {
    // «--a: #fff; --b:#000» → «--a:#fff;--b:#000», en orden.
    return value
      .split(';')
      .map((rule) => rule.split(':').map((part) => part.trim()))
      .filter(([property]) => property !== undefined && property !== '')
      .map(([property, ...rest]) => `${property ?? ''}:${rest.join(':')}`)
      .sort()
      .join(';');
  }
  if (name === 'href' || name === 'src') return decodeURI(value);
  return value;
}

/**
 * La página como lista de líneas. `normalize()` junta los textos seguidos (React deja «␣·␣» y el domicilio como dos
 * textos; Go, como uno): en la pantalla son el mismo texto.
 */
function describeTree(root: Element): string[] {
  const copy = root.cloneNode(true) as Element;
  copy.normalize();
  const lines: string[] = [];
  const walk = (node: Node, depth: number) => {
    const indent = '  '.repeat(depth);
    if (node.nodeType === Node.TEXT_NODE) {
      if (node.textContent !== '') lines.push(`${indent}"${node.textContent ?? ''}"`);
      return;
    }
    if (!(node instanceof Element)) return; // Comentarios: no se ven.
    const attributes = [...node.attributes]
      .filter((a) => !a.name.startsWith('data-'))
      .map((a) => `${a.name}="${attributeValue(node, a.name, a.value)}"`)
      .sort();
    lines.push(`${indent}<${node.tagName.toLowerCase()} ${attributes.join(' ')}>`);
    node.childNodes.forEach((child) => {
      walk(child, depth + 1);
    });
  };
  walk(copy, 0);
  return lines;
}

/** La API falsa: responde la página por su dirección. */
function serve(page: Storefront) {
  return (path: string) =>
    path === `/v1/storefronts/${page.slug}`
      ? { status: 200, body: page }
      : { status: 404, body: problem(404, 'NOT_FOUND') };
}

describe('la primera vista de Go es la misma página que pinta React', () => {
  it.each([
    { name: 'taqueria', page: taqueria, why: 'color que se lee con blanco encima y otra sucursal' },
    { name: 'el-machin', page: elMachin, why: 'amarillo solo de adorno y un producto agotado' },
    {
      name: 'completa',
      page: completa,
      why: 'logo, domicilio, teléfono, fotos, los cuatro precios y tinta sobre el color',
    },
  ] as const)('$name ($why)', async ({ name, page }) => {
    renderApp(`/${page.slug}`, serve(page));
    const title = await screen.findByRole('heading', { level: 1 });
    // La raíz de StorefrontPage: el elemento que envuelve al encabezado.
    const react = title.closest('header')?.parentElement;
    // `<template>`: el HTML de Go se lee sin agregarlo a la página (no descarga imágenes ni corre nada).
    const template = document.createElement('template');
    template.innerHTML = firstView(name);
    const go = template.content.firstElementChild;
    // Si falta alguna de las dos, la prueba falla aquí con un mensaje claro (y TypeScript sabe que ya no son null).
    if (!(react instanceof Element) || go === null) {
      throw new Error('No se encontró la página de React o la primera vista de Go');
    }
    expect(describeTree(go)).toEqual(describeTree(react));
  });
});
