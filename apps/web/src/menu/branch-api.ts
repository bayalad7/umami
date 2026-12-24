/**
 * Cómo habla el editor con la API para lo de **una sucursal** (contrato 0.6.2, CU-022 y CU-011): si vende un producto
 * y en qué estación se prepara, sus precios propios, lo agotado del día y sus estaciones.
 *
 * Cómo funciona: como `api.ts`, cada consulta guarda su respuesta en la caché de TanStack Query (las listas, con todas
 * sus páginas: {@link allPages}) y cada escritura lleva su `Idempotency-Key`. Las llaves de la caché van bajo `['menu', 'branch', <id>]` ({@link branchMenuKey}): después de
 * un cambio de la sucursal se marca vieja solo esa parte, nunca el producto que se está editando (volver a pedirlo
 * rehace el formulario y perdería lo que no se ha guardado).
 *
 * @packageDocumentation
 */

import type { Schemas, UmamiClient } from '@umami/api-client';
import { withIdempotencyKey } from '@umami/api-client';
import type { BranchAdjustments } from '@umami/domain';
import { queryOptions, type QueryClient } from '@tanstack/react-query';

import { menuKey, unwrap } from './api';

/** Los ajustes del menú en una sucursal: qué productos tienen ajuste y qué reglas tienen otro precio. */
export type BranchMenuSettings = Schemas['BranchMenuSettings'];
/** El ajuste de un producto en una sucursal. */
export type BranchProduct = Schemas['BranchProduct'];
/** Una estación de preparación de la sucursal (fría, caliente o barra). */
export type Station = Schemas['Station'];
/** Un bloqueo de lo agotado: un producto o una opción que no se ofrece en la sucursal. */
export type AvailabilityBlock = Schemas['AvailabilityBlock'];

/** Lo que pide el contrato como máximo por página (`Limit`). */
const PAGE_LIMIT = 100;

/** Una página de una lista del contrato: sus elementos y si hay más. */
interface Page<T> {
  readonly data: readonly T[];
  readonly page: { readonly next_cursor: string | null; readonly has_more: boolean };
}

/**
 * Pide todas las páginas de una lista, una tras otra, y las junta. Una sucursal suele tener pocas estaciones y pocos
 * agotados, pero si un día pasan de una página (`PAGE_LIMIT`), la lista no se corta sin avisar.
 *
 * @param fetchPage Pide una página con el cursor de la anterior (`undefined` en la primera).
 */
export async function allPages<T>(
  fetchPage: (cursor: string | undefined) => Promise<Page<T>>,
): Promise<T[]> {
  const out: T[] = [];
  let cursor: string | undefined;
  // Concepto — `for (;;)` con `break`: repetir hasta que la API diga que ya no hay más.
  for (;;) {
    const page = await fetchPage(cursor);
    out.push(...page.data);
    if (!page.page.has_more || page.page.next_cursor === null) break;
    cursor = page.page.next_cursor;
  }
  return out;
}

/** La raíz de las llaves de una sucursal en la caché. */
export function branchMenuKey(branchId: string) {
  return [...menuKey, 'branch', branchId] as const;
}

/** Marca viejo todo lo de la sucursal (sus ajustes, estaciones y agotados). */
export function invalidateBranchMenu(queryClient: QueryClient, branchId: string): Promise<void> {
  return queryClient.invalidateQueries({ queryKey: branchMenuKey(branchId) });
}

/** Los ajustes del menú en la sucursal (`GET …/menu/settings`). */
export function branchSettingsQuery(api: UmamiClient, branchId: string) {
  return queryOptions({
    queryKey: [...branchMenuKey(branchId), 'settings'],
    queryFn: async () =>
      unwrap(
        await api.GET('/v1/branches/{branch_id}/menu/settings', {
          params: { path: { branch_id: branchId } },
        }),
      ),
  });
}

/** Las estaciones de la sucursal, con o sin las archivadas. */
export function stationsQuery(api: UmamiClient, branchId: string, includeArchived: boolean) {
  return queryOptions({
    queryKey: [...branchMenuKey(branchId), 'stations', { includeArchived }],
    queryFn: () =>
      allPages(async (cursor) =>
        unwrap(
          await api.GET('/v1/branches/{branch_id}/stations', {
            params: {
              path: { branch_id: branchId },
              query: {
                include_archived: includeArchived,
                limit: PAGE_LIMIT,
                ...(cursor === undefined ? {} : { cursor }),
              },
            },
          }),
        ),
      ),
  });
}

/** Lo agotado hoy en la sucursal (el día de operación lo decide el servidor). */
export function availabilityQuery(api: UmamiClient, branchId: string) {
  return queryOptions({
    queryKey: [...branchMenuKey(branchId), 'availability'],
    queryFn: () =>
      allPages(async (cursor) =>
        unwrap(
          await api.GET('/v1/branches/{branch_id}/availability-blocks', {
            params: {
              path: { branch_id: branchId },
              query: { limit: PAGE_LIMIT, ...(cursor === undefined ? {} : { cursor }) },
            },
          }),
        ),
      ),
  });
}

/**
 * Los ajustes de la sucursal como los usa la vista previa del precio (`@umami/domain`): qué no vende, sus precios
 * propios y lo agotado. Un bloqueo ya quitado (`archived_at`) no cuenta.
 */
export function adjustmentsOf(
  settings: BranchMenuSettings,
  blocks: readonly AvailabilityBlock[],
): BranchAdjustments {
  const active = blocks.filter((b) => b.archived_at === null);
  return {
    disabledProducts: new Set(settings.products.filter((p) => !p.enabled).map((p) => p.product_id)),
    priceOverrides: new Map(settings.price_overrides.map((o) => [o.rule_id, o.price_cents])),
    soldOutProducts: new Set(active.flatMap((b) => (b.product_id === null ? [] : [b.product_id]))),
    soldOutOptions: new Set(active.flatMap((b) => (b.option_id === null ? [] : [b.option_id]))),
  };
}

// ---------------------------------------------------------------------------------------------------------------
// Escrituras
// ---------------------------------------------------------------------------------------------------------------

/** Si la sucursal vende un producto, en qué estación y en qué lugar (`PUT …/menu/products/{id}`). */
export async function setBranchProduct(
  api: UmamiClient,
  key: string,
  branchId: string,
  productId: string,
  input: Schemas['BranchProductInput'],
) {
  return unwrap(
    await api.PUT('/v1/branches/{branch_id}/menu/products/{product_id}', {
      params: {
        header: withIdempotencyKey(key),
        path: { branch_id: branchId, product_id: productId },
      },
      body: input,
    }),
  );
}

/** Otro precio para una regla en la sucursal (solo el importe; las condiciones son las de la empresa). */
export async function setPriceOverride(
  api: UmamiClient,
  key: string,
  branchId: string,
  ruleId: string,
  priceCents: number,
) {
  return unwrap(
    await api.PUT('/v1/branches/{branch_id}/menu/price-overrides/{rule_id}', {
      params: { header: withIdempotencyKey(key), path: { branch_id: branchId, rule_id: ruleId } },
      body: { price_cents: priceCents },
    }),
  );
}

/** Quita el precio propio: la regla vuelve al precio de la empresa. */
export async function removePriceOverride(
  api: UmamiClient,
  key: string,
  branchId: string,
  ruleId: string,
) {
  return unwrap(
    await api.DELETE('/v1/branches/{branch_id}/menu/price-overrides/{rule_id}', {
      params: { header: withIdempotencyKey(key), path: { branch_id: branchId, rule_id: ruleId } },
    }),
  );
}

/** Lo que se agota de un solo toque: productos, opciones o los dos. */
export interface SoldOutTargets {
  readonly productIds?: readonly string[];
  readonly optionIds?: readonly string[];
}

/** Agota por hoy (`until: end_of_day`) productos u opciones en la sucursal (CU-011). */
export async function soldOutForToday(
  api: UmamiClient,
  key: string,
  branchId: string,
  targets: SoldOutTargets,
) {
  return unwrap(
    await api.POST('/v1/branches/{branch_id}/availability-blocks', {
      params: { header: withIdempotencyKey(key), path: { branch_id: branchId } },
      body: {
        until: 'end_of_day',
        product_ids: [...(targets.productIds ?? [])],
        option_ids: [...(targets.optionIds ?? [])],
      },
    }),
  ).data;
}

/** Vuelve a ofrecer algo agotado: quita el bloqueo desde ya. */
export async function releaseBlock(
  api: UmamiClient,
  key: string,
  branchId: string,
  blockId: string,
) {
  return unwrap(
    await api.POST('/v1/branches/{branch_id}/availability-blocks/{block_id}/release', {
      params: { header: withIdempotencyKey(key), path: { branch_id: branchId, block_id: blockId } },
    }),
  );
}

/** Crea una estación. */
export async function createStation(
  api: UmamiClient,
  key: string,
  branchId: string,
  input: Schemas['StationInput'],
) {
  return unwrap(
    await api.POST('/v1/branches/{branch_id}/stations', {
      params: { header: withIdempotencyKey(key), path: { branch_id: branchId } },
      body: input,
    }),
  );
}

/** Cambia el nombre o el aviso de retraso de una estación (su tipo no cambia). */
export async function updateStation(
  api: UmamiClient,
  key: string,
  branchId: string,
  stationId: string,
  patch: Schemas['StationUpdate'],
) {
  return unwrap(
    await api.PATCH('/v1/branches/{branch_id}/stations/{station_id}', {
      params: {
        header: withIdempotencyKey(key),
        path: { branch_id: branchId, station_id: stationId },
      },
      body: patch,
    }),
  );
}

/** Archiva una estación. Si está en uso, la API responde `409 STATION_IN_USE`. */
export async function archiveStation(
  api: UmamiClient,
  key: string,
  branchId: string,
  stationId: string,
) {
  return unwrap(
    await api.POST('/v1/branches/{branch_id}/stations/{station_id}/archive', {
      params: {
        header: withIdempotencyKey(key),
        path: { branch_id: branchId, station_id: stationId },
      },
    }),
  );
}
