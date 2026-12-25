// El carrito (CU-043) con los menús de verdad que guarda el servidor: El Machín y la taquería de ejemplo.

import { screen, waitFor, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { describe, expect, it } from 'vitest';

import type { Storefront } from '../storefront/api';
import { elMachin, productNamed, taqueria, withChanges } from '../test/fixtures';
import { problem, renderApp } from '../test/render-app';
import { suggestedExtras } from './cart';
import { orderStorageKey, type OrderLine } from './store';

/** La API falsa: responde la página por su dirección. */
function serve(page: Storefront) {
  return (path: string) =>
    path === `/v1/storefronts/${page.slug}`
      ? { status: 200, body: page }
      : { status: 404, body: problem(404, 'NOT_FOUND') };
}

/** Un platillo guardado: las opciones se dicen por su nombre en cada pregunta. */
function saved(
  page: Storefront,
  name: string,
  { variant, options = {}, notes = '', quantity = 1 }: SavedOptions = {},
): OrderLine {
  const product = productNamed(page, name);
  const selections: Record<string, string[]> = {};
  for (const [groupName, names] of Object.entries(options)) {
    const group = product.option_groups.find((g) => g.name === groupName);
    if (group === undefined) throw new Error(`«${name}» no pregunta «${groupName}»`);
    selections[group.id] = names.map((n) => {
      const option = group.options.find((o) => o.name === n);
      if (option === undefined) throw new Error(`«${groupName}» no tiene «${n}»`);
      return option.id;
    });
  }
  const chosen =
    variant === undefined ? undefined : product.variants.find((v) => v.name === variant);
  return {
    id: `linea-${name}-${notes}`,
    productId: product.id,
    productName: name,
    variantId: (chosen ?? product.variants[0])?.id ?? '',
    selections,
    notes,
    quantity,
  };
}

interface SavedOptions {
  readonly variant?: string;
  readonly options?: Readonly<Record<string, readonly string[]>>;
  readonly notes?: string;
  readonly quantity?: number;
}

/** Abre el carrito de una página con esos platillos guardados de antes; `menu` es el menú de ahora, si ya cambió. */
async function openCart(page: Storefront, lines: OrderLine[], menu: Storefront = page) {
  localStorage.setItem(orderStorageKey(page.slug), JSON.stringify({ version: 1, lines }));
  const app = renderApp(`/${page.slug}`, serve(menu));
  await userEvent.click(await screen.findByRole('button', { name: /^Ver pedido/ }));
  return { ...app, cart: await screen.findByRole('dialog', { name: 'Tu pedido' }) };
}

const combo = (options: SavedOptions = {}) =>
  saved(taqueria, 'Combo taquero', {
    options: { 'Tacos (3)': ['Pastor', 'Bistec', 'Pastor'], Bebida: ['Refresco'] },
    ...options,
  });

describe('Tu pedido', () => {
  it('conserva el pedido guardado: detalle, nota, importe y subtotal', async () => {
    const { cart } = await openCart(taqueria, [
      combo({ notes: 'Sin cebolla' }),
      saved(taqueria, 'Refresco', { quantity: 2 }),
    ]);
    // $120.00 más $10.00 del bistec; dos refrescos de $35.00.
    expect(within(cart).getByText('2 Pastor, Bistec · Refresco')).toBeInTheDocument();
    expect(within(cart).getByText('Nota: Sin cebolla')).toBeInTheDocument();
    expect(within(cart).getByText('$130.00')).toBeInTheDocument();
    expect(within(cart).getByText('Subtotal').parentElement).toHaveTextContent('$200.00');
  });

  it('cambia la cantidad y el subtotal, y queda guardado', async () => {
    const { cart } = await openCart(taqueria, [saved(taqueria, 'Refresco')]);
    await userEvent.click(
      within(cart).getByRole('button', { name: 'Agregar uno Cantidad de Refresco' }),
    );
    expect(within(cart).getByText('Subtotal').parentElement).toHaveTextContent('$70.00');
    expect(localStorage.getItem(orderStorageKey(taqueria.slug))).toContain('"quantity":2');
  });

  it('quitar lleva el foco a la lista y lo dice; al quitar el último, el carrito queda vacío', async () => {
    const { cart } = await openCart(taqueria, [combo(), saved(taqueria, 'Refresco')]);
    await userEvent.click(within(cart).getByRole('button', { name: 'Quitar Combo taquero' }));
    expect(within(cart).getByRole('status')).toHaveTextContent('Quitaste Combo taquero.');
    expect(within(cart).getByRole('group', { name: 'Platillos de tu pedido' })).toHaveFocus();
    await userEvent.click(within(cart).getByRole('button', { name: 'Quitar Refresco' }));
    expect(within(cart).getByText('Tu pedido está vacío.')).toBeInTheDocument();
    await userEvent.click(within(cart).getByRole('button', { name: 'Ver el menú' }));
    await waitFor(() => {
      expect(screen.queryByRole('dialog')).not.toBeInTheDocument();
    });
    expect(screen.queryByRole('button', { name: /^Ver pedido/ })).not.toBeInTheDocument();
  });

  it('cambiar abre la hoja con lo elegido, guarda en el mismo lugar y regresa al carrito', async () => {
    const { cart, router } = await openCart(taqueria, [
      combo({ notes: 'Sin cebolla' }),
      saved(taqueria, 'Refresco'),
    ]);
    await userEvent.click(within(cart).getByRole('button', { name: 'Cambiar Combo taquero' }));
    const sheet = await screen.findByRole('dialog', { name: 'Combo taquero' });
    expect(within(sheet).getByRole('button', { name: 'Volver a tu pedido' })).toBeInTheDocument();
    expect(within(sheet).getByRole('textbox', { name: 'Nota para la cocina' })).toHaveValue(
      'Sin cebolla',
    );
    const save = within(sheet).getByRole('button', { name: /^Guardar cambios/ });
    expect(save).toHaveTextContent('Guardar cambios · $130.00');
    await userEvent.click(within(sheet).getByRole('radio', { name: /^Agua fresca/ }));
    await userEvent.click(save);

    const back = await screen.findByRole('dialog', { name: 'Tu pedido' });
    expect(within(back).getByText('2 Pastor, Bistec · Agua fresca')).toBeInTheDocument();
    // Dos platillos, en el mismo orden: el cambio no agregó otro.
    const list = within(back).getByRole('group', { name: 'Platillos de tu pedido' });
    expect(
      within(list)
        .getAllByRole('heading')
        .map((h) => h.textContent),
    ).toEqual(['Combo taquero', 'Refresco']);
    // Al cerrar el carrito queda el menú, y la barra no dice que se acaba de agregar algo.
    await userEvent.click(within(back).getByRole('button', { name: 'Volver al menú' }));
    await waitFor(() => {
      expect(router.state.location.search).toEqual({});
    });
    expect(screen.queryByText(/^Agregaste/)).not.toBeInTheDocument();
  });

  it('con el enlace directo, cerrar no saca de la página', async () => {
    const { router } = renderApp(`/${taqueria.slug}?paso=pedido`, serve(taqueria));
    await userEvent.click(await screen.findByRole('button', { name: 'Volver al menú' }));
    await waitFor(() => {
      expect(router.state.location.href).toBe(`/${taqueria.slug}`);
    });
  });
});

describe('el menú cambió desde que se guardó el pedido', () => {
  it('dice qué pasó con cada platillo, no los cuenta y deja quitarlos', async () => {
    const lines = [
      saved(taqueria, 'Refresco'),
      combo(),
      saved(taqueria, 'Taco', { options: { Proteína: ['Pastor'] } }),
      saved(taqueria, 'Torta', { variant: 'Chica', options: { Proteína: ['Pastor'] } }),
    ];
    const now = withChanges(taqueria, (copy) => {
      for (const c of copy.menu.categories)
        c.products = c.products.filter((p) => p.name !== 'Combo taquero');
      productNamed(copy, 'Taco').sold_out = true;
      const protein = productNamed(copy, 'Torta').option_groups[0];
      if (protein !== undefined)
        protein.options = protein.options.filter((o) => o.name !== 'Pastor');
    });
    const { cart } = await openCart(taqueria, lines, now);
    expect(
      within(cart).getByText('Ya no está en el menú. Quítalo para seguir.'),
    ).toBeInTheDocument();
    expect(within(cart).getByText('Se agotó por hoy.')).toBeInTheDocument();
    expect(
      within(cart).getByText('El menú cambió: vuelve a elegir tus opciones.'),
    ).toBeInTheDocument();
    expect(within(cart).getByText('Subtotal').parentElement).toHaveTextContent('$35.00');
    // Lo que ya no está o se agotó completo no se puede cambiar; la torta sí, y su hoja pide elegir otra vez.
    expect(within(cart).queryByRole('button', { name: 'Cambiar Combo taquero' })).toBeNull();
    expect(within(cart).queryByRole('button', { name: 'Cambiar Taco' })).toBeNull();
    await userEvent.click(within(cart).getByRole('button', { name: 'Cambiar Torta' }));
    const sheet = await screen.findByRole('dialog', { name: 'Torta' });
    await userEvent.click(within(sheet).getByRole('button', { name: /^Guardar cambios/ }));
    expect(within(sheet).getByRole('alert')).toHaveTextContent('Falta elegir Proteína.');
  });
});

describe('continuar', () => {
  it('no deja seguir con un platillo que ya no está; con todo agotado hoy sí, sin decir $0.00', async () => {
    const lines = [saved(taqueria, 'Refresco')];
    const gone = withChanges(taqueria, (copy) => {
      for (const c of copy.menu.categories)
        c.products = c.products.filter((p) => p.name !== 'Refresco');
    });
    const first = await openCart(taqueria, lines, gone);
    await userEvent.click(within(first.cart).getByRole('button', { name: /^Continuar/ }));
    expect(within(first.cart).getByRole('alert')).toHaveTextContent(
      'Cambia o quita los platillos marcados para continuar.',
    );
    first.unmount();

    const soldOut = withChanges(taqueria, (copy) => {
      productNamed(copy, 'Refresco').sold_out = true;
    });
    const { cart } = await openCart(taqueria, lines, soldOut);
    expect(within(cart).getByRole('button', { name: /^Continuar/ })).toHaveTextContent(
      /^Continuar$/,
    );
  });
});

describe('extras sugeridos', () => {
  it('salen del menú, por sección: solo lo de un precio, sin preguntas y que no lleva', () => {
    const names = (page: Storefront, lines: OrderLine[] = []) =>
      suggestedExtras(page, lines).map((s) => [s.name, s.products.map((p) => p.product.name)]);
    expect(names(elMachin)).toEqual([
      [
        'Complementos',
        ['Paquete de tostadas', 'Tostitos', 'Salsa picosa', 'Vaso con hielo', 'Plato desechable'],
      ],
      ['Refrescos 600ml', ['Coca Cola', 'Fanta', 'Sprite', 'Sidral Aga']],
    ]);
    expect(names(taqueria)).toEqual([['Bebidas', ['Refresco']]]);
    expect(names(taqueria, [saved(taqueria, 'Refresco')])).toEqual([]);
  });

  it('se agregan con un toque, dejan de sugerirse y el foco no se pierde', async () => {
    const { cart } = await openCart(elMachin, [saved(elMachin, 'Coca Cola')]);
    await userEvent.click(within(cart).getByRole('button', { name: 'Agregar Tostitos' }));
    expect(within(cart).getByRole('status')).toHaveTextContent('Agregaste Tostitos.');
    expect(within(cart).getByRole('button', { name: 'Quitar Tostitos' })).toBeInTheDocument();
    expect(within(cart).queryByRole('button', { name: 'Agregar Tostitos' })).toBeNull();
    expect(within(cart).getByRole('group', { name: 'Platillos de tu pedido' })).toHaveFocus();
  });
});
