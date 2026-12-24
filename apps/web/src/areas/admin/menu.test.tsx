// Pruebas del menú y del editor de productos (sesión 1.3.5, CU-022) con la app completa y la API falsa: lo que ve el
// administrador, qué le manda a la API y cómo responde a sus errores (problemas del menú, datos inválidos, conflicto
// de edición). Todo se busca por su papel y su nombre accesible, como lo haría una persona.

import type { Schemas } from '@umami/api-client';
import { screen, waitFor, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { describe, expect, it } from 'vitest';

import type { Session } from '../../access';
import { ids, problem, sessionWith, type FakeCall, type FakeResponse } from '../../test/fake-api';
import { renderApp } from '../../test/render-app';

// ---------------------------------------------------------------------------------------------------------------
// Un menú de ejemplo (inventado): dos secciones y un ceviche con dos presentaciones
// ---------------------------------------------------------------------------------------------------------------

const menuIds = {
  ceviches: '019350a4-8000-7000-8000-0000000000c1',
  bebidas: '019350a4-8000-7000-8000-0000000000c2',
  tax: '019350a4-8000-7000-8000-0000000000f1',
  ceviche: '019350a4-8000-7000-8000-0000000000d1',
  medio: '019350a4-8000-7000-8000-0000000000e1',
  litro: '019350a4-8000-7000-8000-0000000000e2',
  ruleMedio: '019350a4-8000-7000-8000-0000000000a1',
  ruleLitro: '019350a4-8000-7000-8000-0000000000a2',
} as const;

const ceviches: Schemas['MenuCategory'] = {
  id: menuIds.ceviches,
  name: 'Ceviches',
  sort: 0,
  archived_at: null,
};
const bebidas: Schemas['MenuCategory'] = {
  id: menuIds.bebidas,
  name: 'Bebidas',
  sort: 1,
  archived_at: null,
};

const ceviche: Schemas['MenuProduct'] = {
  id: menuIds.ceviche,
  category_id: menuIds.ceviches,
  name: 'Ceviche de pescado',
  description: null,
  station_kind: 'cold',
  tax_profile_id: menuIds.tax,
  image_url: null,
  active: true,
  sort: 0,
  archived_at: null,
  updated_at: '2026-12-23T18:00:00Z',
  variants: [
    { id: menuIds.medio, name: 'Medio', unit: 'size' },
    { id: menuIds.litro, name: 'Litro', unit: 'size' },
  ],
  option_groups: [],
  price_rules: [
    { id: menuIds.ruleMedio, variant_id: menuIds.medio, price_cents: 15000, conditions: [] },
    { id: menuIds.ruleLitro, variant_id: menuIds.litro, price_cents: 23000, conditions: [] },
  ],
};

const taxProfile: Schemas['TaxProfile'] = {
  id: menuIds.tax,
  name: 'IVA 16 % incluido',
  tax_object_code: '02',
  included_in_price: true,
  lines: [],
};

/** Un problema del menú de ejemplo, de una presentación. */
function variantProblem(variantId: string, message: string): Schemas['MenuProblem'] {
  return {
    severity: 'error',
    code: 'VARIANT_NOT_OFFERED',
    message,
    product_id: null,
    variant_id: variantId,
    group_id: null,
    option_id: null,
    branch_id: null,
    rule_ids: [],
  };
}

/**
 * Una API falsa del menú con estado: guarda las secciones y los productos, y responde como el servidor a lo que el
 * editor usa. `override` responde antes que todo (para simular errores).
 */
function menuApi(
  session: Session,
  override: (route: string, body: unknown) => FakeResponse | undefined = () => undefined,
) {
  const categories = [ceviches, bebidas];
  const products = [ceviche];
  let etag = 1;
  return (route: string, body: unknown): FakeResponse | undefined => {
    const forced = override(route, body);
    if (forced !== undefined) return forced;
    if (route === 'GET /v1/auth/session') return { status: 200, body: session };
    if (route === 'GET /v1/menu') {
      return {
        status: 200,
        body: { menu_version: 7, categories, products } satisfies Schemas['AdminMenu'],
      };
    }
    if (route === 'GET /v1/menu/tax-profiles') return { status: 200, body: { data: [taxProfile] } };
    if (route === 'POST /v1/menu/products/validate') {
      return {
        status: 200,
        body: { valid: true, problems: [] } satisfies Schemas['MenuValidation'],
      };
    }
    if (route === 'POST /v1/menu/categories') {
      const created = {
        id: '019350a4-8000-7000-8000-0000000000c3',
        name: (body as { name: string }).name,
        sort: 2,
        archived_at: null,
      };
      categories.push(created);
      return { status: 201, body: created };
    }
    if (route === 'PUT /v1/menu/categories/order')
      return { status: 200, body: { menu_version: 8 } };
    const product = products.find((p) => route.endsWith(`/v1/menu/products/${p.id}`));
    if (product !== undefined && route.startsWith('GET ')) {
      return { status: 200, body: product, headers: { ETag: `"${String(etag)}"` } };
    }
    if (product !== undefined && route.startsWith('PUT ')) {
      etag++;
      const updated = { ...product, ...(body as object) };
      products.splice(products.indexOf(product), 1, updated);
      const saved: Schemas['ProductSaved'] = { menu_version: 8, product: updated, problems: [] };
      return { status: 200, body: saved, headers: { ETag: `"${String(etag)}"` } };
    }
    if (route === 'POST /v1/menu/products') {
      const created = {
        ...ceviche,
        ...(body as object),
        id: '019350a4-8000-7000-8000-0000000000d2',
      };
      products.push(created);
      const saved: Schemas['ProductSaved'] = { menu_version: 8, product: created, problems: [] };
      return { status: 201, body: saved, headers: { ETag: '"1"' } };
    }
    return undefined;
  };
}

/** Las peticiones de una ruta. */
function callsTo(calls: readonly FakeCall[], method: string, path: string): FakeCall[] {
  return calls.filter((c) => c.method === method && c.path === path);
}

const admin = sessionWith(['ADM']);
const menuPath = `/s/${ids.centro}/admin/menu`;
const cevichePath = `${menuPath}/${menuIds.ceviche}`;

// ---------------------------------------------------------------------------------------------------------------
// El menú
// ---------------------------------------------------------------------------------------------------------------

describe('el menú de la empresa', () => {
  it('muestra las secciones en orden con sus productos, presentaciones y precio desde', async () => {
    renderApp(menuPath, menuApi(admin));
    expect(await screen.findByRole('heading', { name: 'Menú' })).toBeInTheDocument();
    expect(screen.getByText(/Versión 7 del menú/)).toBeInTheDocument();
    const link = screen.getByRole('link', { name: /Ceviche de pescado/ });
    expect(link).toHaveTextContent('2 presentaciones · desde $150.00');
    expect(link).toHaveAttribute('href', cevichePath);
  });

  it('crea una sección y la lista se vuelve a pedir', async () => {
    const { calls } = renderApp(menuPath, menuApi(admin));
    const field = await screen.findByRole('textbox', { name: 'Sección nueva' });
    await userEvent.type(field, '  Postres ');
    await userEvent.click(screen.getByRole('button', { name: 'Agregar sección' }));
    expect(await screen.findByText('Postres')).toBeInTheDocument();
    // Se manda el nombre sin espacios de más (el servidor también los quita).
    expect(callsTo(calls, 'POST', '/v1/menu/categories')[0]?.body).toEqual({ name: 'Postres' });
    expect(field).toHaveValue('');
  });

  it('bajar una sección manda el orden completo de las secciones vigentes', async () => {
    const { calls } = renderApp(menuPath, menuApi(admin));
    await userEvent.click(await screen.findByRole('button', { name: 'Bajar «Ceviches»' }));
    await waitFor(() => {
      expect(callsTo(calls, 'PUT', '/v1/menu/categories/order')[0]?.body).toEqual({
        category_ids: [menuIds.bebidas, menuIds.ceviches],
      });
    });
  });

  it('quien no es administrador en todas sus sucursales ve por qué no puede editar el menú', async () => {
    const session = sessionWith(['ADM'], {
      branches: [
        { id: ids.centro, name: 'Centro', roles: ['ADM'], can_take_orders: false },
        { id: ids.playa, name: 'Playa', roles: ['CAJ'], can_take_orders: false },
      ],
    });
    const { calls } = renderApp(menuPath, menuApi(session));
    expect(
      await screen.findByRole('heading', { name: 'El menú es de toda la empresa' }),
    ).toBeInTheDocument();
    expect(screen.getByText(/Tú no eres administrador en Playa\./)).toBeInTheDocument();
    // Ni siquiera se pide el menú: la API respondería 403.
    expect(callsTo(calls, 'GET', '/v1/menu')).toHaveLength(0);
  });
});

// ---------------------------------------------------------------------------------------------------------------
// El editor
// ---------------------------------------------------------------------------------------------------------------

describe('el editor de un producto', () => {
  it('cambia un precio, confirma con el resumen y guarda con el ETag leído', async () => {
    const { calls } = renderApp(cevichePath, menuApi(admin));
    const litro = await screen.findByRole('textbox', {
      name: 'Precio de Cualquier combinación, Litro',
    });
    expect(litro).toHaveValue('230.00');
    expect(screen.getByRole('button', { name: 'Guardar cambios' })).toBeDisabled();

    await userEvent.clear(litro);
    await userEvent.type(litro, '245');
    expect(screen.getByText('Hay cambios sin guardar.')).toBeInTheDocument();
    await userEvent.click(screen.getByRole('button', { name: 'Guardar cambios' }));

    const dialog = await screen.findByRole('alertdialog', {
      name: '¿Guardar los cambios de «Ceviche de pescado»?',
    });
    expect(within(dialog).getByText('1 precio cambia')).toBeInTheDocument();
    expect(within(dialog).getByText(/lo ya pedido conserva su precio/)).toBeInTheDocument();
    await userEvent.click(within(dialog).getByRole('button', { name: 'Guardar y publicar' }));

    expect(await screen.findByText('Cambios guardados y publicados.')).toBeInTheDocument();
    const put = callsTo(calls, 'PUT', `/v1/menu/products/${menuIds.ceviche}`);
    expect(put).toHaveLength(1);
    const sent = put[0]?.body as Schemas['ProductInput'];
    expect(sent.price_rules).toContainEqual({
      id: menuIds.ruleLitro,
      variant_id: menuIds.litro,
      price_cents: 24500,
      conditions: [],
    });
    // Lo guardado es el punto de partida nuevo: ya no hay cambios.
    expect(screen.getByRole('button', { name: 'Guardar cambios' })).toBeDisabled();
  });

  it('si alguien más lo guardó antes (412), pide volver a abrirlo y lo vuelve a leer', async () => {
    const { calls } = renderApp(
      cevichePath,
      menuApi(admin, (route) =>
        route === `PUT /v1/menu/products/${menuIds.ceviche}`
          ? { status: 412, body: problem(412, 'EDIT_CONFLICT') }
          : undefined,
      ),
    );
    const name = await screen.findByRole('textbox', { name: 'Nombre' });
    await userEvent.type(name, ' fresco');
    await userEvent.click(screen.getByRole('button', { name: 'Guardar cambios' }));
    await userEvent.click(await screen.findByRole('button', { name: 'Guardar y publicar' }));

    expect(
      await screen.findByText('Alguien más guardó este producto mientras lo editabas.'),
    ).toBeInTheDocument();
    const reads = callsTo(calls, 'GET', `/v1/menu/products/${menuIds.ceviche}`).length;
    await userEvent.click(screen.getByRole('button', { name: 'Volver a abrir' }));
    await waitFor(() => {
      expect(callsTo(calls, 'GET', `/v1/menu/products/${menuIds.ceviche}`).length).toBe(reads + 1);
    });
    // Con lo guardado de nuevo, el nombre vuelve a como está en el servidor.
    expect(await screen.findByRole('textbox', { name: 'Nombre' })).toHaveValue(
      'Ceviche de pescado',
    );
  });

  it('la revisión en vivo marca el problema junto a su presentación y no deja guardar', async () => {
    renderApp(
      cevichePath,
      menuApi(admin, (route, body) => {
        if (route !== 'POST /v1/menu/products/validate') return undefined;
        const doc = body as Schemas['ProductInput'];
        const sinPrecio = doc.price_rules.every((r) => r.variant_id !== menuIds.litro);
        return {
          status: 200,
          body: {
            valid: !sinPrecio,
            problems: sinPrecio
              ? [variantProblem(menuIds.litro, 'El litro no tiene precio: nadie lo puede pedir.')]
              : [],
          } satisfies Schemas['MenuValidation'],
        };
      }),
    );
    const litro = await screen.findByRole('textbox', {
      name: 'Precio de Cualquier combinación, Litro',
    });
    await userEvent.clear(litro);
    // La revisión llega medio segundo después de la última tecla.
    const notes = await screen.findAllByText(
      'El litro no tiene precio: nadie lo puede pedir.',
      {},
      { timeout: 2000 },
    );
    // Una vez en el resumen de arriba y otra junto a la presentación.
    expect(notes.length).toBeGreaterThanOrEqual(2);
    expect(screen.getByText('Para guardar, corrige esto:')).toBeInTheDocument();
    expect(screen.getByRole('button', { name: 'Guardar cambios' })).toBeDisabled();
  });

  it('un nombre ocupado (400) se marca en el campo al guardar', async () => {
    renderApp(
      cevichePath,
      menuApi(admin, (route) =>
        route === `PUT /v1/menu/products/${menuIds.ceviche}`
          ? {
              status: 400,
              body: {
                ...problem(400, 'VALIDATION_FAILED'),
                errors: [
                  {
                    pointer: '/name',
                    code: 'NAME_IN_USE',
                    message: 'Ya hay un producto con ese nombre.',
                  },
                ],
              },
            }
          : undefined,
      ),
    );
    const name = await screen.findByRole('textbox', { name: 'Nombre' });
    await userEvent.clear(name);
    await userEvent.type(name, 'Agua de horchata');
    await userEvent.click(screen.getByRole('button', { name: 'Guardar cambios' }));
    await userEvent.click(await screen.findByRole('button', { name: 'Guardar y publicar' }));
    await waitFor(() => {
      expect(name).toHaveAccessibleDescription(/Ya hay un producto con ese nombre\./);
    });
  });

  it('descartar los cambios regresa a lo guardado', async () => {
    renderApp(cevichePath, menuApi(admin));
    const name = await screen.findByRole('textbox', { name: 'Nombre' });
    await userEvent.type(name, ' fresco');
    await userEvent.click(screen.getByRole('button', { name: 'Descartar cambios' }));
    const dialog = await screen.findByRole('alertdialog', { name: '¿Descartar los cambios?' });
    await userEvent.click(within(dialog).getByRole('button', { name: 'Descartar cambios' }));
    expect(name).toHaveValue('Ceviche de pescado');
    expect(screen.getByText('Sin cambios.')).toBeInTheDocument();
  });

  it('salir con cambios sin guardar pregunta antes', async () => {
    const { router } = renderApp(cevichePath, menuApi(admin));
    const name = await screen.findByRole('textbox', { name: 'Nombre' });
    await userEvent.type(name, ' fresco');
    await userEvent.click(screen.getByRole('link', { name: 'Menú' }));
    const dialog = await screen.findByRole('alertdialog', { name: '¿Salir sin guardar?' });
    await userEvent.click(within(dialog).getByRole('button', { name: 'Seguir editando' }));
    expect(router.state.location.pathname).toBe(cevichePath);
    expect(name).toHaveValue('Ceviche de pescado fresco');
  });

  it('crea un producto en la sección pedida y abre su editor', async () => {
    const { router, calls } = renderApp(
      `${menuPath}/nuevo?seccion=${menuIds.bebidas}`,
      menuApi(admin),
    );
    expect(await screen.findByRole('heading', { name: 'Producto nuevo' })).toBeInTheDocument();
    await userEvent.type(screen.getByRole('textbox', { name: 'Nombre' }), 'Agua de jamaica');
    await userEvent.type(
      screen.getByRole('textbox', { name: 'Precio de Cualquier combinación, Normal' }),
      '35',
    );
    await userEvent.click(screen.getByRole('button', { name: 'Crear producto' }));
    const dialog = await screen.findByRole('alertdialog', { name: '¿Crear «Agua de jamaica»?' });
    expect(
      within(dialog).getByText('Producto nuevo con 1 presentación y 1 precio'),
    ).toBeInTheDocument();
    await userEvent.click(within(dialog).getByRole('button', { name: 'Crear y publicar' }));

    expect(await screen.findByText('Producto creado y publicado.')).toBeInTheDocument();
    expect(router.state.location.pathname).toBe(`${menuPath}/019350a4-8000-7000-8000-0000000000d2`);
    const sent = callsTo(calls, 'POST', '/v1/menu/products')[0]?.body as Schemas['ProductInput'];
    expect(sent).toMatchObject({
      category_id: menuIds.bebidas,
      name: 'Agua de jamaica',
      tax_profile_id: menuIds.tax,
    });
    expect(sent.price_rules).toHaveLength(1);
    expect(sent.price_rules[0]?.price_cents).toBe(3500);
  });
});
