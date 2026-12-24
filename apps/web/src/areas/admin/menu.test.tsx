// Pruebas del menú y del editor de productos (sesión 1.3.5, CU-022) con la app completa y la API falsa: lo que ve el
// administrador, qué le manda a la API y cómo responde a sus errores (problemas del menú, datos inválidos, conflicto
// de edición). Todo se busca por su papel y su nombre accesible, como lo haría una persona.

import { newId, type Schemas } from '@umami/api-client';
import { screen, waitFor, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { describe, expect, it } from 'vitest';

import type { Session } from '../../access';
import {
  ids,
  idempotencyKeyOf,
  problem,
  sessionWith,
  type FakeCall,
  type FakeResponse,
} from '../../test/fake-api';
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

const tostadaIds = {
  product: '019350a4-8000-7000-8000-0000000000d3',
  variant: '019350a4-8000-7000-8000-0000000000e3',
  group: '019350a4-8000-7000-8000-0000000000b1',
  pescado: '019350a4-8000-7000-8000-0000000000b2',
  pulpo: '019350a4-8000-7000-8000-0000000000b3',
  rule: '019350a4-8000-7000-8000-0000000000a3',
} as const;

/** Una tostada con una pregunta (Proteína: Pescado o Pulpo) y precio solo para el pescado: falta la fila del pulpo. */
const tostada: Schemas['MenuProduct'] = {
  ...ceviche,
  id: tostadaIds.product,
  name: 'Tostada',
  sort: 1,
  variants: [{ id: tostadaIds.variant, name: 'Pieza', unit: 'unit' }],
  option_groups: [
    {
      id: tostadaIds.group,
      name: 'Proteína',
      min: 1,
      max: 1,
      default_option_id: null,
      allow_repeats: false,
      variant_ids: null,
      options: [
        { id: tostadaIds.pescado, name: 'Pescado', price_delta_cents: 0 },
        { id: tostadaIds.pulpo, name: 'Pulpo', price_delta_cents: 0 },
      ],
    },
  ],
  price_rules: [
    {
      id: tostadaIds.rule,
      variant_id: null,
      price_cents: 6000,
      conditions: [{ group_id: tostadaIds.group, kind: 'includes', option_id: tostadaIds.pescado }],
    },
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
  const products = [ceviche, tostada];
  let etag = 1;
  // Lo de la sucursal Centro: sus ajustes y lo agotado (cambian con las escrituras, como en el servidor).
  const branchProducts: Schemas['BranchProduct'][] = [];
  const overrides: Schemas['PriceOverride'][] = [];
  const blocks: Schemas['AvailabilityBlock'][] = [];
  const branchPath = `/v1/branches/${ids.centro}`;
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
    if (route === `GET ${branchPath}/menu/settings`) {
      const settings: Schemas['BranchMenuSettings'] = {
        branch_id: ids.centro,
        menu_version: 7,
        products: branchProducts,
        price_overrides: overrides,
      };
      return { status: 200, body: settings };
    }
    if (route === `GET ${branchPath}/stations`) {
      return {
        status: 200,
        body: { data: [frontStation], page: { next_cursor: null, has_more: false } },
      };
    }
    if (route === `GET ${branchPath}/availability-blocks`) {
      return { status: 200, body: { data: blocks, page: { next_cursor: null, has_more: false } } };
    }
    if (route.startsWith(`PUT ${branchPath}/menu/products/`)) {
      const productId = route.split('/').pop() ?? '';
      const saved = { product_id: productId, ...(body as Schemas['BranchProductInput']) };
      branchProducts.splice(0, branchProducts.length, saved);
      return { status: 200, body: { menu_version: 8, product: saved } };
    }
    if (route.startsWith(`PUT ${branchPath}/menu/price-overrides/`)) {
      const override = {
        rule_id: route.split('/').pop() ?? '',
        price_cents: (body as Schemas['PriceOverrideInput']).price_cents,
      };
      overrides.splice(0, overrides.length, override);
      return { status: 200, body: { menu_version: 8, price_override: override } };
    }
    if (route === `POST ${branchPath}/availability-blocks`) {
      const request = body as { product_ids: string[]; option_ids: string[] };
      const created = [
        ...request.product_ids.map((id) => block(id, null)),
        ...request.option_ids.map((id) => block(null, id)),
      ];
      blocks.push(...created);
      return { status: 201, body: { data: created } };
    }
    return undefined;
  };
}

/** Una estación de ejemplo de la sucursal Centro. */
const frontStation: Schemas['Station'] = {
  id: '019350a4-8000-7000-8000-0000000000f5',
  branch_id: ids.centro,
  name: 'Barra fría',
  kind: 'cold',
  late_enabled: true,
  late_after_minutes: 15,
  sort: 0,
  archived_at: null,
};

/** Un bloqueo de agotado de hoy, de un producto o de una opción. */
function block(productId: string | null, optionId: string | null): Schemas['AvailabilityBlock'] {
  return {
    id: newId(),
    branch_id: ids.centro,
    product_id: productId,
    option_id: optionId,
    from_date: '2026-12-24',
    to_date: '2026-12-24',
    reason: null,
    created_by: null,
    created_at: '2026-12-24T18:00:00Z',
    archived_at: null,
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

// ---------------------------------------------------------------------------------------------------------------
// La tabla completa, la vista previa y la sucursal (tramo C)
// ---------------------------------------------------------------------------------------------------------------

describe('la tabla de precios, la vista previa y la sucursal', () => {
  const tostadaPath = `${menuPath}/${tostadaIds.product}`;

  it('«Crear filas faltantes» agrega la fila del pulpo, vacía, y con precio ya se puede elegir', async () => {
    renderApp(tostadaPath, menuApi(admin));
    await screen.findByRole('textbox', { name: 'Precio de Pescado, Cualquier presentación' });
    expect(
      screen.queryByRole('textbox', { name: 'Precio de Pulpo, Cualquier presentación' }),
    ).not.toBeInTheDocument();

    await userEvent.click(screen.getByRole('button', { name: 'Crear filas faltantes' }));
    expect(screen.getByText(/Se agregó 1 fila/)).toBeInTheDocument();
    const pulpo = screen.getByRole('textbox', { name: 'Precio de Pulpo, Cualquier presentación' });
    expect(pulpo).toHaveValue('');
    // Otra vez: ya no falta nada.
    await userEvent.click(screen.getByRole('button', { name: 'Crear filas faltantes' }));
    expect(
      screen.getByText('No falta ninguna fila: cada opción ya tiene la suya.'),
    ).toBeInTheDocument();

    // En la vista previa, sin precio el pulpo no se puede elegir; con precio, sí.
    expect(screen.getByRole('radio', { name: /Pulpo/ })).toBeDisabled();
    await userEvent.type(pulpo, '75');
    expect(screen.getByRole('radio', { name: /Pulpo/ })).toBeEnabled();
    await userEvent.click(screen.getByRole('radio', { name: /Pulpo/ }));
    expect(screen.getByText('Precio para el cliente').parentElement).toHaveTextContent('$75.00');
  });

  it('«Agregar fila» no deja repetir una combinación que ya tiene su fila', async () => {
    renderApp(tostadaPath, menuApi(admin));
    await screen.findByRole('textbox', { name: 'Precio de Pescado, Cualquier presentación' });
    // «Cualquiera» en Proteína: la fila sin condiciones todavía no existe.
    await userEvent.click(screen.getByRole('button', { name: 'Agregar fila' }));
    expect(
      screen.getByRole('textbox', {
        name: 'Precio de Cualquier combinación, Cualquier presentación',
      }),
    ).toBeInTheDocument();
    expect(screen.getByRole('button', { name: 'Agregar fila' })).toBeDisabled();
    expect(screen.getByText('Esa combinación ya tiene su fila en la tabla.')).toBeInTheDocument();
  });

  it('la vista previa calcula el precio en vivo con lo que se está editando', async () => {
    renderApp(cevichePath, menuApi(admin));
    await screen.findByText('Así lo ve el cliente');
    const total = () => screen.getByText('Precio para el cliente').parentElement;
    // Empieza con la primera presentación (Medio).
    expect(total()).toHaveTextContent('$150.00');
    await userEvent.click(screen.getByRole('radio', { name: 'Litro' }));
    expect(total()).toHaveTextContent('$230.00');
    const litro = screen.getByRole('textbox', { name: 'Precio de Cualquier combinación, Litro' });
    await userEvent.clear(litro);
    await userEvent.type(litro, '245');
    expect(total()).toHaveTextContent('$245.00');
  });

  it('un precio propio de la sucursal se guarda al momento y la vista previa «como en Centro» lo usa', async () => {
    const { calls } = renderApp(cevichePath, menuApi(admin));
    const field = await screen.findByRole('textbox', { name: 'Precio de Litro en la sucursal' });
    expect(field).toHaveAccessibleDescription(/Empresa: \$230\.00/);
    await userEvent.type(field, '250');
    await userEvent.click(screen.getByRole('button', { name: 'Guardar el precio de Litro' }));
    await waitFor(() => {
      expect(
        callsTo(
          calls,
          'PUT',
          `/v1/branches/${ids.centro}/menu/price-overrides/${menuIds.ruleLitro}`,
        )[0]?.body,
      ).toEqual({ price_cents: 25000 });
    });
    expect(
      await screen.findByRole('button', { name: 'Usar el precio de la empresa en Litro' }),
    ).toBeInTheDocument();

    await userEvent.click(screen.getByRole('radio', { name: 'Litro' }));
    const total = () => screen.getByText('Precio para el cliente').parentElement;
    expect(total()).toHaveTextContent('$230.00');
    await userEvent.click(screen.getByRole('switch', { name: 'Como en Centro' }));
    expect(total()).toHaveTextContent('$250.00');
    // Guardar un precio de la sucursal no toca el producto: no hay cambios pendientes.
    expect(screen.getByText('Sin cambios.')).toBeInTheDocument();
  });

  it('dejar de venderlo en la sucursal y agotarlo por hoy son escrituras de la sucursal', async () => {
    const { calls } = renderApp(cevichePath, menuApi(admin));
    const enabled = await screen.findByRole('switch', { name: 'Se vende en Centro' });
    await userEvent.click(enabled);
    await waitFor(() => {
      expect(
        callsTo(calls, 'PUT', `/v1/branches/${ids.centro}/menu/products/${menuIds.ceviche}`)[0]
          ?.body,
      ).toEqual({ enabled: false, station_id: null, sort: null });
    });

    await userEvent.click(
      await screen.findByRole('button', { name: 'Agotar «Ceviche de pescado» por hoy' }),
    );
    expect(
      await screen.findByRole('button', { name: 'Volver a ofrecer «Ceviche de pescado»' }),
    ).toBeInTheDocument();
    expect(
      callsTo(calls, 'POST', `/v1/branches/${ids.centro}/availability-blocks`)[0]?.body,
    ).toEqual({
      until: 'end_of_day',
      product_ids: [menuIds.ceviche],
      option_ids: [],
    });
  });
});

// ---------------------------------------------------------------------------------------------------------------
// Lo que encontró la revisión de la 1.3.5: no perder lo escrito, llaves al reintentar y la estación de la sucursal
// ---------------------------------------------------------------------------------------------------------------

describe('el editor no pierde lo escrito', () => {
  it('si falla una actualización de fondo del menú, el formulario se queda con lo escrito', async () => {
    let menuDown = false;
    const { router } = renderApp(
      cevichePath,
      menuApi(admin, (route) =>
        menuDown && route === 'GET /v1/menu'
          ? { status: 503, body: problem(503, 'SERVICE_UNAVAILABLE') }
          : undefined,
      ),
    );
    const name = await screen.findByRole('textbox', { name: 'Nombre' });
    await userEvent.type(name, ' fresco');
    menuDown = true;
    await router.options.context.queryClient.invalidateQueries({ queryKey: ['menu', 'admin'] });
    expect(screen.queryByText('Algo salió mal')).not.toBeInTheDocument();
    expect(screen.getByRole('textbox', { name: 'Nombre' })).toHaveValue(
      'Ceviche de pescado fresco',
    );
  });

  it('si «Volver a abrir» no puede leer lo guardado, lo dice y deja lo escrito', async () => {
    let reads = 0;
    renderApp(
      cevichePath,
      menuApi(admin, (route) => {
        if (route === `PUT /v1/menu/products/${menuIds.ceviche}`)
          return { status: 412, body: problem(412, 'EDIT_CONFLICT') };
        if (route === `GET /v1/menu/products/${menuIds.ceviche}` && ++reads > 1)
          return { status: 503, body: problem(503, 'SERVICE_UNAVAILABLE') };
        return undefined;
      }),
    );
    const name = await screen.findByRole('textbox', { name: 'Nombre' });
    await userEvent.type(name, ' fresco');
    await userEvent.click(screen.getByRole('button', { name: 'Guardar cambios' }));
    await userEvent.click(await screen.findByRole('button', { name: 'Guardar y publicar' }));
    await userEvent.click(await screen.findByRole('button', { name: 'Volver a abrir' }));
    expect(await screen.findByText(/No pudimos leer lo guardado/)).toBeInTheDocument();
    expect(screen.getByRole('textbox', { name: 'Nombre' })).toHaveValue(
      'Ceviche de pescado fresco',
    );
  });

  it('con el nombre vacío no se quedan los problemas de una revisión anterior', async () => {
    renderApp(
      cevichePath,
      menuApi(admin, (route) =>
        route === 'POST /v1/menu/products/validate'
          ? {
              status: 200,
              body: {
                valid: false,
                problems: [variantProblem(menuIds.litro, 'El litro tiene un problema.')],
              } satisfies Schemas['MenuValidation'],
            }
          : undefined,
      ),
    );
    expect(
      await screen.findByText('Para guardar, corrige esto:', {}, { timeout: 2000 }),
    ).toBeInTheDocument();
    await userEvent.clear(screen.getByRole('textbox', { name: 'Nombre' }));
    await waitFor(
      () => {
        expect(screen.queryByText('Para guardar, corrige esto:')).not.toBeInTheDocument();
      },
      { timeout: 2000 },
    );
    // Sin nombre tampoco se guarda.
    expect(screen.getByRole('button', { name: 'Guardar cambios' })).toBeDisabled();
  });

  it('«Producto creado» sale de la dirección (recargar no lo repite) y otro producto empieza sin aviso', async () => {
    const { router } = renderApp(`${cevichePath}?creado=true`, menuApi(admin));
    expect(await screen.findByText('Producto creado y publicado.')).toBeInTheDocument();
    await waitFor(() => {
      expect(router.state.location.search).toEqual({});
    });
    router.history.push(`${menuPath}/${tostadaIds.product}`);
    expect(await screen.findByRole('heading', { name: 'Tostada' })).toBeInTheDocument();
    expect(screen.queryByText('Producto creado y publicado.')).not.toBeInTheDocument();
  });
});

describe('llaves de idempotencia al reintentar', () => {
  it('después de una respuesta definitiva (400), el siguiente intento lleva otra llave', async () => {
    let attempts = 0;
    const { calls } = renderApp(
      menuPath,
      menuApi(admin, (route) =>
        route === 'POST /v1/menu/categories' && ++attempts === 1
          ? {
              status: 400,
              body: {
                ...problem(400, 'VALIDATION_FAILED'),
                errors: [
                  { pointer: '/name', code: 'NAME_IN_USE', message: 'Ese nombre ya existe.' },
                ],
              },
            }
          : undefined,
      ),
    );
    const field = await screen.findByRole('textbox', { name: 'Sección nueva' });
    await userEvent.type(field, 'Postres');
    await userEvent.click(screen.getByRole('button', { name: 'Agregar sección' }));
    expect(await screen.findByText('Ese nombre ya existe.')).toBeInTheDocument();
    await userEvent.click(screen.getByRole('button', { name: 'Agregar sección' }));
    await waitFor(() => {
      expect(field).toHaveValue('');
    });
    const keys = callsTo(calls, 'POST', '/v1/menu/categories').map(idempotencyKeyOf);
    expect(keys).toHaveLength(2);
    expect(keys[1]).not.toBe(keys[0]);
  });
});

describe('la estación de la sucursal', () => {
  it('si la estación elegida ya no sirve, lo dice y dejar de venderlo manda «la de siempre»', async () => {
    const gone = '019350a4-8000-7000-8000-0000000000f9';
    const { calls } = renderApp(
      cevichePath,
      menuApi(admin, (route) =>
        route === `GET /v1/branches/${ids.centro}/menu/settings`
          ? {
              status: 200,
              body: {
                branch_id: ids.centro,
                menu_version: 7,
                products: [
                  { product_id: menuIds.ceviche, enabled: true, station_id: gone, sort: null },
                ],
                price_overrides: [],
              } satisfies Schemas['BranchMenuSettings'],
            }
          : undefined,
      ),
    );
    expect(await screen.findByText(/La estación que tenía ya no está/)).toBeInTheDocument();
    await userEvent.click(screen.getByRole('switch', { name: 'Se vende en Centro' }));
    await waitFor(() => {
      expect(
        callsTo(calls, 'PUT', `/v1/branches/${ids.centro}/menu/products/${menuIds.ceviche}`)[0]
          ?.body,
      ).toEqual({ enabled: false, station_id: null, sort: null });
    });
  });
});
