/**
 * Cómo habla el editor del menú con la API (contrato 0.6.2, CU-022): las consultas de TanStack Query y las escrituras.
 * Las pantallas no llaman a `api.GET`/`api.POST` directamente: usan estas funciones, que dicen qué llave de la caché
 * guarda cada respuesta y convierten un error de la API en un {@link ApiError}.
 *
 * Cómo funciona:
 * - **Leer:** `adminMenuQuery` (las secciones y los productos), `productQuery` (un producto con su `ETag`) y
 *   `taxProfilesQuery` (los perfiles de impuestos). Las tres guardan su respuesta en la caché bajo `['menu', …]`.
 * - **Escribir:** cada escritura lleva una `Idempotency-Key` (ADR-0013). Las pantallas la toman de `useWrite`, que la
 *   repite si se reintenta la misma escritura sin haber recibido una respuesta definitiva; así un reintento después de
 *   que se cortó la red no crea dos secciones.
 * - **Ediciones simultáneas:** guardar un producto manda en `If-Match` el `ETag` que se leyó. Si alguien más lo guardó
 *   después, la API responde `412 EDIT_CONFLICT` y no guarda nada.
 * - Después de cada escritura se marca vieja la caché del menú (`invalidateMenu`), para que la lista se vuelva a pedir;
 *   nunca el producto que se está editando ni sus revisiones (ver `invalidateMenu`).
 *
 * @packageDocumentation
 */

import type { Schemas, UmamiClient } from '@umami/api-client';
import { withIdempotencyKey } from '@umami/api-client';
import type { EditorProduct } from '@umami/domain';
import { infiniteQueryOptions, queryOptions, type QueryClient } from '@tanstack/react-query';

import { ApiError } from '../messages';

/** El menú de la empresa como lo ve el editor (`GET /v1/menu`). */
export type AdminMenu = Schemas['AdminMenu'];
/** Una sección del menú. */
export type MenuCategory = Schemas['MenuCategory'];
/** Un producto del menú tal como está guardado. */
export type MenuProduct = Schemas['MenuProduct'];
/** Un perfil de impuestos de la empresa. */
export type TaxProfile = Schemas['TaxProfile'];
/** Un problema del menú que encontró la validación del servidor. */
export type MenuProblem = Schemas['MenuProblem'];
/** Lo que responde guardar o crear un producto: la versión del menú, el producto guardado y sus avisos. */
export type ProductSaved = Schemas['ProductSaved'];
/** Una versión del historial del menú, sin su contenido. */
export type MenuVersionSummary = Schemas['MenuVersionSummary'];

/** La raíz de las llaves del menú en la caché: invalidarla marca viejo todo lo del menú. */
export const menuKey = ['menu'] as const;

/**
 * Lanza un {@link ApiError} si la respuesta no fue buena; si fue buena, regresa sus datos. También la usan las
 * consultas de la sucursal (`branch-api.ts`).
 *
 * Concepto — genérico `<T>`: la función sirve para cualquier respuesta; TypeScript sabe que regresa el mismo tipo `T`
 * que traía `data`.
 */
export function unwrap<T>(result: { data?: T; error?: unknown; response: Response }): T {
  if (result.data === undefined) {
    throw new ApiError(result.error, result.response.headers.get('Retry-After'));
  }
  return result.data;
}

/** El menú de la empresa, con o sin lo archivado. */
export function adminMenuQuery(api: UmamiClient, includeArchived: boolean) {
  return queryOptions({
    queryKey: [...menuKey, 'admin', { includeArchived }],
    queryFn: async () =>
      unwrap(
        await api.GET('/v1/menu', { params: { query: { include_archived: includeArchived } } }),
      ),
  });
}

/** Un producto leído para editarlo: el producto y su `ETag` (lo que va en `If-Match` al guardar). */
export interface LoadedProduct {
  readonly product: MenuProduct;
  readonly etag: string;
}

/**
 * Un producto con su `ETag`. `staleTime: Infinity` y sin volver a pedir al regresar a la pestaña: mientras alguien
 * edita, el producto no se cambia solo bajo sus manos; se vuelve a leer a propósito («Volver a abrir»).
 *
 * `gcTime: 0`: al salir del editor, el producto sale de la caché. Abrirlo después lo lee fresco, con el `ETag` de
 * ahora; si se quedara en la caché, se editaría lo de hace rato y guardar respondería «alguien más lo guardó».
 */
export function productQuery(api: UmamiClient, productId: string) {
  return queryOptions({
    queryKey: [...menuKey, 'product', productId],
    queryFn: async (): Promise<LoadedProduct> => {
      const result = await api.GET('/v1/menu/products/{product_id}', {
        params: { path: { product_id: productId } },
      });
      const product = unwrap(result);
      const etag = result.response.headers.get('ETag');
      if (etag === null) {
        throw new Error('El producto llegó sin ETag');
      }
      return { product, etag };
    },
    staleTime: Number.POSITIVE_INFINITY,
    gcTime: 0,
    refetchOnWindowFocus: false,
  });
}

/** Los perfiles de impuestos de la empresa (para elegir el de un producto). Cambian muy poco. */
export function taxProfilesQuery(api: UmamiClient) {
  return queryOptions({
    queryKey: [...menuKey, 'tax-profiles'],
    queryFn: async () => unwrap(await api.GET('/v1/menu/tax-profiles')).data,
    staleTime: 5 * 60_000,
  });
}

/**
 * Marca viejo lo del menú en la caché (la lista, el historial y lo de las sucursales se vuelven a pedir), salvo dos
 * cosas:
 * - **los productos** (`['menu','product',id]`): volver a pedir el que está abierto rehace el formulario si llega otro
 *   `ETag`, y se perdería lo que no se ha guardado. Al guardar, el producto nuevo ya viene en la respuesta; al abrir
 *   otra vez un producto se lee fresco (`gcTime: 0` en {@link productQuery});
 * - **las revisiones** (`['menu','validate',…]`): dependen solo del documento revisado, no de lo guardado.
 *
 * Concepto — `predicate`: TanStack Query llama a esta función con cada consulta bajo `menuKey` e invalida las que
 * responden `true`.
 */
export function invalidateMenu(queryClient: QueryClient): Promise<void> {
  return queryClient.invalidateQueries({
    queryKey: menuKey,
    predicate: (query) => query.queryKey[1] !== 'product' && query.queryKey[1] !== 'validate',
  });
}

// ---------------------------------------------------------------------------------------------------------------
// Secciones
// ---------------------------------------------------------------------------------------------------------------

/** Crea una sección (`POST /v1/menu/categories`). */
export async function createCategory(api: UmamiClient, key: string, name: string) {
  return unwrap(
    await api.POST('/v1/menu/categories', {
      params: { header: withIdempotencyKey(key) },
      body: { name },
    }),
  );
}

/** Cambia el nombre de una sección. */
export async function renameCategory(api: UmamiClient, key: string, id: string, name: string) {
  return unwrap(
    await api.PATCH('/v1/menu/categories/{category_id}', {
      params: { header: withIdempotencyKey(key), path: { category_id: id } },
      body: { name },
    }),
  );
}

/** Ordena las secciones: manda los ids de las secciones vigentes en el orden nuevo. */
export async function reorderCategories(api: UmamiClient, key: string, ids: readonly string[]) {
  return unwrap(
    await api.PUT('/v1/menu/categories/order', {
      params: { header: withIdempotencyKey(key) },
      body: { category_ids: [...ids] },
    }),
  );
}

/** Archiva una sección (`archive`) o la regresa (`unarchive`). Una sección con productos no se archiva (`409`). */
export async function setCategoryArchived(
  api: UmamiClient,
  key: string,
  id: string,
  archived: boolean,
) {
  const params = { header: withIdempotencyKey(key), path: { category_id: id } };
  return unwrap(
    archived
      ? await api.POST('/v1/menu/categories/{category_id}/archive', { params })
      : await api.POST('/v1/menu/categories/{category_id}/unarchive', { params }),
  );
}

// ---------------------------------------------------------------------------------------------------------------
// Productos
// ---------------------------------------------------------------------------------------------------------------

/** Lo que responde guardar o crear: lo guardado y el `ETag` nuevo. */
export interface SavedProduct {
  readonly saved: ProductSaved;
  readonly etag: string;
}

/** Saca el `ETag` de una respuesta que lo debe traer. */
function etagOf(response: Response): string {
  const etag = response.headers.get('ETag');
  if (etag === null) {
    throw new Error('La respuesta llegó sin ETag');
  }
  return etag;
}

/** Crea un producto (`POST /v1/menu/products`). */
export async function createProduct(
  api: UmamiClient,
  key: string,
  doc: EditorProduct,
): Promise<SavedProduct> {
  const result = await api.POST('/v1/menu/products', {
    params: { header: withIdempotencyKey(key) },
    body: doc,
  });
  return { saved: unwrap(result), etag: etagOf(result.response) };
}

/** Guarda un producto completo (`PUT …/{product_id}`) con el `ETag` que se leyó en `If-Match`. */
export async function saveProduct(
  api: UmamiClient,
  key: string,
  productId: string,
  etag: string,
  doc: EditorProduct,
): Promise<SavedProduct> {
  const result = await api.PUT('/v1/menu/products/{product_id}', {
    params: {
      header: { ...withIdempotencyKey(key), 'If-Match': etag },
      path: { product_id: productId },
    },
    body: doc,
  });
  return { saved: unwrap(result), etag: etagOf(result.response) };
}

/** Archiva un producto (sale del menú de todas las sucursales) o lo regresa. */
export async function setProductArchived(
  api: UmamiClient,
  key: string,
  productId: string,
  archived: boolean,
): Promise<SavedProduct> {
  const params = { header: withIdempotencyKey(key), path: { product_id: productId } };
  const result = archived
    ? await api.POST('/v1/menu/products/{product_id}/archive', { params })
    : await api.POST('/v1/menu/products/{product_id}/unarchive', { params });
  return { saved: unwrap(result), etag: etagOf(result.response) };
}

/**
 * Revisa un producto sin guardarlo (`POST /v1/menu/products/validate`): los problemas que tendría. No revisa que el
 * nombre esté libre (eso solo se sabe al guardar). `signal` cancela una revisión vieja cuando se escribe otra vez.
 */
export async function validateProduct(
  api: UmamiClient,
  doc: EditorProduct,
  signal?: AbortSignal,
): Promise<Schemas['MenuValidation']> {
  return unwrap(
    await api.POST('/v1/menu/products/validate', { body: doc, ...(signal ? { signal } : {}) }),
  );
}

// ---------------------------------------------------------------------------------------------------------------
// Historial de versiones
// ---------------------------------------------------------------------------------------------------------------

/** Cuántas versiones se piden por página (el máximo del contrato es 100). */
const VERSIONS_PAGE = 25;

/**
 * El historial de versiones del menú, de la más nueva a la más vieja, por páginas.
 *
 * Concepto — `infiniteQueryOptions`: una consulta que junta varias páginas. `pageParam` es el cursor de la página que se
 * pide (`null` en la primera) y `getNextPageParam` dice cuál sigue; si regresa `undefined`, ya no hay más.
 */
export function menuVersionsQuery(api: UmamiClient) {
  return infiniteQueryOptions({
    queryKey: [...menuKey, 'versions'],
    queryFn: async ({ pageParam }: { pageParam: string | null }) =>
      unwrap(
        await api.GET('/v1/menu/versions', {
          params: {
            query: { limit: VERSIONS_PAGE, ...(pageParam === null ? {} : { cursor: pageParam }) },
          },
        }),
      ),
    initialPageParam: null as string | null,
    getNextPageParam: (last) =>
      last.page.has_more && last.page.next_cursor !== null ? last.page.next_cursor : undefined,
  });
}

/**
 * Restaura una versión del menú (`POST …/versions/{version}/restore`). No reescribe la historia: crea una versión nueva
 * con el contenido de la vieja. La de la semilla o la actual responden `422 MENU_VERSION_NOT_RESTORABLE`.
 */
export async function restoreVersion(api: UmamiClient, key: string, version: number) {
  return unwrap(
    await api.POST('/v1/menu/versions/{version}/restore', {
      params: { header: withIdempotencyKey(key), path: { version } },
    }),
  );
}
