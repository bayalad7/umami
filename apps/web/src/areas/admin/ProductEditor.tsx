/**
 * El editor de un producto del menú (`/s/$branchId/admin/menu/nuevo` y `/s/$branchId/admin/menu/$productId`,
 * sesión 1.3.5, CU-022): datos, presentaciones, grupos de opciones y precios, en una sola pantalla que se guarda
 * entera.
 *
 * Cómo funciona:
 * - **Un documento:** lo que se edita es el producto completo (`ProductInput` del contrato) y su tabla de precios,
 *   siempre de acuerdo ({@link EditorState}). Nada se guarda hasta tocar «Guardar»: la persona arma el producto con
 *   calma y lo publica de una vez.
 * - **Revisión en vivo (P-042):** medio segundo después de dejar de escribir, el documento se manda a
 *   `POST /v1/menu/products/validate` y los problemas se marcan junto a la pieza que los tiene. El servidor es quien
 *   decide qué está mal: la pantalla no repite sus reglas.
 * - **Guardar:** una ventana confirma qué cambia («3 precios cambian, 1 opción nueva»). La escritura lleva su
 *   `Idempotency-Key` (la misma si se reintenta el mismo documento) y, al editar, el `ETag` leído en `If-Match`: si
 *   alguien más guardó el producto mientras tanto, la API responde `412 EDIT_CONFLICT` y se pide volver a abrirlo.
 * - **Salir sin guardar:** si hay cambios, la pantalla pregunta antes de irse (también al cerrar la pestaña).
 * - **Lo escrito no se pierde solo:** el formulario se rehace únicamente al guardar, al descartar o al volver a abrir
 *   a propósito. Una actualización de fondo del menú (o una que falla) no lo toca.
 *
 * Por qué así: guardar el producto entero (ADR-0022) evita que un menú quede a medias en la caja mientras alguien lo
 * edita; la confirmación con el resumen evita publicar por accidente un precio equivocado en todas las sucursales.
 *
 * @packageDocumentation
 */

import { newId } from '@umami/api-client';
import { describeChanges, summarizeChanges, type EditorProduct } from '@umami/domain';
import { BottomBar, Button, ConfirmDialog, Icon } from '@umami/ui';
import { keepPreviousData, useMutation, useQuery } from '@tanstack/react-query';
import {
  Link,
  useBlocker,
  useNavigate,
  useParams,
  useRouteContext,
  useSearch,
} from '@tanstack/react-router';
import { useEffect, useRef, useState } from 'react';

import { menuEditAccess } from '../../access';
import {
  adminMenuQuery,
  createProduct,
  invalidateMenu,
  menuKey,
  productQuery,
  saveProduct,
  setProductArchived,
  taxProfilesQuery,
  validateProduct,
  type MenuCategory,
  type MenuProblem,
  type MenuProduct,
  type SavedProduct,
  type TaxProfile,
} from '../../menu/api';
import { blankProduct, docOfProduct } from '../../menu/doc';
import { editorStateOf, withDoc, withTable, type EditorState } from '../../menu/editor-state';
import { adjustmentsOf, availabilityQuery, branchSettingsQuery } from '../../menu/branch-api';
import { menuErrorMessage } from '../../menu/messages';
import { fieldErrorsOf, hasErrors, menuProblemsOf } from '../../menu/problems';
import { useDebounced } from '../../menu/useDebounced';
import { isFinalAnswer, useWrite } from '../../menu/useWrite';
import { ApiError } from '../../messages';
import { ErrorScreen, Notice, PendingScreen } from '../../screens/common';
import { DataSection } from './editor/DataSection';
import { GroupsSection } from './editor/GroupsSection';
import { BranchSection } from './editor/BranchSection';
import { CustomerPreview, type PreviewBranch } from './editor/CustomerPreview';
import { PricesSection } from './editor/PricesSection';
import { ProblemSummary } from './editor/ProblemNote';
import { VariantsSection } from './editor/VariantsSection';
import { MenuDenied } from './MenuDenied';

/** Si el producto tiene nombre (sin contar espacios): sin él no se revisa ni se guarda. */
function hasName(doc: EditorProduct): boolean {
  return doc.name.trim() !== '';
}

/** Cuánto se espera después de la última tecla para revisar el producto con el servidor (milisegundos). */
const VALIDATE_DELAY_MS = 500;

/** La nota de la confirmación: qué pasa con lo que ya se pidió (CU-022, regla de negocio 3). */
const SAVE_NOTE = 'Aplica en cuanto guardes; lo ya pedido conserva su precio.';

// ---------------------------------------------------------------------------------------------------------------
// Las dos pantallas: cargan lo que hace falta y entregan el formulario
// ---------------------------------------------------------------------------------------------------------------

/** «Producto nuevo»: un producto en blanco en la sección de `?seccion=` (o la primera). */
export function NewProductScreen() {
  const { session } = useRouteContext({ from: '/s/$branchId/admin' });
  const access = menuEditAccess(session);
  return access.ok ? <NewProduct /> : <MenuDenied missingIn={access.missingIn} />;
}

/** «Editar producto»: el producto guardado, con su `ETag`. */
export function EditProductScreen() {
  const { session } = useRouteContext({ from: '/s/$branchId/admin' });
  const { productId } = useParams({ from: '/s/$branchId/admin/menu/$productId' });
  const access = menuEditAccess(session);
  // `key={productId}`: pasar de un producto a otro es la misma ruta, así que React conservaría el aviso y el estado del
  // anterior; con la llave, cada producto empieza de cero.
  return access.ok ? <EditProduct key={productId} /> : <MenuDenied missingIn={access.missingIn} />;
}

/** Carga el menú y los impuestos y arma un producto en blanco. */
function NewProduct() {
  const { api, queryClient, branch } = useRouteContext({ from: '/s/$branchId/admin' });
  const { seccion } = useSearch({ from: '/s/$branchId/admin/menu/nuevo' });
  const navigate = useNavigate();
  const menu = useQuery(adminMenuQuery(api, false));
  const taxes = useQuery(taxProfilesQuery(api));

  if (menu.isPending || taxes.isPending) return <PendingScreen />;
  // Solo sin datos se cambia la pantalla por el error: si falla una actualización de fondo, el formulario (y lo que
  // ya se escribió) se queda.
  if (menu.data === undefined || taxes.data === undefined) {
    return (
      <ErrorScreen
        error={menu.error ?? taxes.error ?? new Error('Sin datos')}
        reset={() => {
          void menu.refetch();
          void taxes.refetch();
        }}
      />
    );
  }

  const active = menu.data.categories
    .filter((c) => c.archived_at === null)
    .sort((a, b) => a.sort - b.sort);
  const category = active.find((c) => c.id === seccion) ?? active[0];
  const taxProfile = taxes.data[0];
  if (category === undefined || taxProfile === undefined) {
    return (
      <Notice icon="info" title="Falta algo para crear un producto">
        <p>
          {category === undefined
            ? 'Primero crea una sección del menú («Ceviches», «Bebidas»).'
            : 'La empresa todavía no tiene un perfil de impuestos.'}
        </p>
        <Link
          to="/s/$branchId/admin/menu"
          params={{ branchId: branch.id }}
          className="font-semibold underline"
        >
          Volver al menú
        </Link>
      </Notice>
    );
  }

  // El producto nuevo va al final de su sección.
  const inCategory = menu.data.products.filter((p) => p.category_id === category.id);
  const sort = inCategory.reduce((max, p) => Math.max(max, p.sort + 1), 0);

  return (
    <ProductForm
      // Concepto — `key`: si cambia, React desmonta el formulario y monta uno nuevo, con su estado desde cero. Va la
      // sección pedida en la dirección, no la elegida: si el menú se actualiza de fondo y cambia la primera sección, lo
      // escrito no se pierde (el formulario toma `initial` solo al montarse).
      key={seccion ?? ''}
      initial={blankProduct(category.id, taxProfile.id, sort, newId)}
      saved={null}
      categories={menu.data.categories}
      taxProfiles={taxes.data}
      otherProducts={menu.data.products}
      onSaved={(result) => {
        // El producto recién creado ya viene en la respuesta: se guarda en la caché para que su pantalla no lo pida.
        queryClient.setQueryData(productQuery(api, result.saved.product.id).queryKey, {
          product: result.saved.product,
          etag: result.etag,
        });
        void invalidateMenu(queryClient);
        void navigate({
          to: '/s/$branchId/admin/menu/$productId',
          params: { branchId: branch.id, productId: result.saved.product.id },
          search: { creado: true },
        });
      }}
    />
  );
}

/** Carga el producto (con su `ETag`), el menú y los impuestos. */
function EditProduct() {
  const { api, queryClient } = useRouteContext({ from: '/s/$branchId/admin' });
  const { productId } = useParams({ from: '/s/$branchId/admin/menu/$productId' });
  const { creado = false } = useSearch({ from: '/s/$branchId/admin/menu/$productId' });
  const navigate = useNavigate({ from: '/s/$branchId/admin/menu/$productId' });
  const product = useQuery(productQuery(api, productId));
  // Con lo archivado: la sección del producto puede estar archivada y aun así se tiene que poder mostrar.
  const menu = useQuery(adminMenuQuery(api, true));
  const taxes = useQuery(taxProfilesQuery(api));
  const [notice, setNotice] = useState<string | null>(
    creado ? 'Producto creado y publicado.' : null,
  );
  // Cuántas veces se volvió a abrir a propósito: va en la llave del formulario para rehacerlo aunque el ETag no cambie.
  const [reloads, setReloads] = useState(0);
  // `?creado=true` ya hizo su trabajo (el aviso de arriba): se quita de la dirección, para que recargar la página no
  // vuelva a decir «Producto creado». `replace`: no agrega un paso al botón «atrás».
  // Concepto — `useEffect`: corre después de pintar; aquí, una sola vez por producto.
  useEffect(() => {
    if (creado) void navigate({ search: {}, replace: true });
  }, [creado, navigate]);

  if (product.isPending || menu.isPending || taxes.isPending) return <PendingScreen />;
  // Solo sin datos se cambia la pantalla por el error (ver NewProduct).
  if (product.data === undefined || menu.data === undefined || taxes.data === undefined) {
    return (
      <ErrorScreen
        error={product.error ?? menu.error ?? taxes.error ?? new Error('Sin datos')}
        reset={() => {
          void product.refetch();
          void menu.refetch();
          void taxes.refetch();
        }}
      />
    );
  }

  const { product: saved, etag } = product.data;
  return (
    <ProductForm
      // Cada guardado trae un `ETag` nuevo: el formulario se vuelve a montar con lo guardado, sin cambios pendientes.
      key={`${etag}:${String(reloads)}`}
      initial={docOfProduct(saved)}
      saved={{ product: saved, etag }}
      categories={menu.data.categories}
      taxProfiles={taxes.data}
      otherProducts={menu.data.products.filter((p) => p.id !== saved.id && p.archived_at === null)}
      notice={notice}
      onSaved={(result, message) => {
        queryClient.setQueryData(productQuery(api, productId).queryKey, {
          product: result.saved.product,
          etag: result.etag,
        });
        setNotice(message);
        void invalidateMenu(queryClient);
      }}
      onReload={async () => {
        // `refetch` no lanza si falla: regresa el resultado. Solo con lo guardado en la mano se rehace el formulario;
        // si no, lo escrito se queda y la pantalla dice que no se pudo.
        const result = await product.refetch();
        if (!result.isSuccess) return false;
        setNotice(null);
        setReloads((n) => n + 1);
        return true;
      }}
    />
  );
}

// ---------------------------------------------------------------------------------------------------------------
// El formulario
// ---------------------------------------------------------------------------------------------------------------

/** Props de {@link ProductForm}. */
interface ProductFormProps {
  /** El documento con el que empieza el formulario. */
  readonly initial: EditorProduct;
  /** El producto guardado y su `ETag`; `null` si es nuevo. */
  readonly saved: { readonly product: MenuProduct; readonly etag: string } | null;
  readonly categories: readonly MenuCategory[];
  readonly taxProfiles: readonly TaxProfile[];
  /** De donde se puede copiar un grupo. */
  readonly otherProducts: readonly MenuProduct[];
  /** Un aviso de que algo salió bien («Cambios guardados»). */
  readonly notice?: string | null;
  /** Se guardó (o se archivó): la respuesta y el aviso que se muestra. */
  readonly onSaved: (result: SavedProduct, message: string) => void;
  /** «Volver a abrir» después de un conflicto: leer otra vez lo guardado. Responde si lo pudo leer. */
  readonly onReload?: () => Promise<boolean>;
}

/** Lo que se mandó al guardar: el documento y su llave de idempotencia. */
interface SaveAttempt {
  readonly doc: EditorProduct;
  readonly key: string;
}

/** El editor en sí: el estado del documento, la revisión en vivo y guardar. */
function ProductForm({
  initial,
  saved,
  categories,
  taxProfiles,
  otherProducts,
  notice,
  onSaved,
  onReload,
}: ProductFormProps) {
  const { api, branch } = useRouteContext({ from: '/s/$branchId/admin' });
  // Los ajustes de la sucursal, para ver el precio «como en la sucursal» (solo de un producto guardado: los precios
  // propios apuntan a sus reglas). Son las mismas consultas que usa la tarjeta de la sucursal: TanStack Query las pide
  // una sola vez.
  const branchSettings = useQuery({
    ...branchSettingsQuery(api, branch.id),
    enabled: saved !== null,
  });
  const branchBlocks = useQuery({ ...availabilityQuery(api, branch.id), enabled: saved !== null });
  const previewBranch: PreviewBranch | undefined =
    branchSettings.data !== undefined && branchBlocks.data !== undefined
      ? {
          id: branch.id,
          name: branch.name,
          adjustments: adjustmentsOf(branchSettings.data, branchBlocks.data),
        }
      : undefined;

  // Concepto — `useState(() => …)`: la función solo corre en el primer render; el estado inicial no se recalcula cada
  // vez que la pantalla se vuelve a pintar.
  const [start] = useState(initial);
  const [state, setState] = useState<EditorState>(() => editorStateOf(initial, newId));
  const [confirm, setConfirm] = useState<'save' | 'discard' | 'archive' | null>(null);
  const { doc, table } = state;
  const isNew = saved === null;
  const archived = saved !== null && saved.product.archived_at !== null;

  const changes = summarizeChanges(isNew ? null : start, doc);
  const changeLines = describeChanges(changes);
  // Un producto nuevo tiene cambios en cuanto se escribe algo; uno guardado, si el resumen dice que algo cambia.
  const dirty = isNew ? JSON.stringify(doc) !== JSON.stringify(start) : changeLines.length > 0;

  // -- Revisión en vivo ------------------------------------------------------------------------------------------
  const checked = useDebounced(doc, VALIDATE_DELAY_MS);
  const validation = useQuery({
    // El documento va en la llave: otro documento es otra consulta, y uno ya revisado sale de la caché.
    queryKey: [...menuKey, 'validate', checked],
    // `signal` cancela la petición si llega otra versión del documento antes de que responda.
    queryFn: ({ signal }) => validateProduct(api, checked, signal),
    // Sin nombre todavía no hay nada útil que decir (el producto recién creado está en blanco).
    enabled: hasName(checked),
    // Mientras llega la revisión nueva, se siguen viendo los problemas de la anterior (no parpadean).
    placeholderData: keepPreviousData,
    staleTime: Number.POSITIVE_INFINITY,
    gcTime: 30_000,
    retry: false,
  });

  // Lo que dijo la revisión, si es de un documento con nombre: con el nombre vacío la revisión se apaga, pero
  // `keepPreviousData` seguiría mostrando los problemas de antes (y dejaría «Guardar» apagado por un error viejo).
  const liveProblems = hasName(checked) ? (validation.data?.problems ?? []) : [];

  // -- Guardar ---------------------------------------------------------------------------------------------------
  // `leaving`: ya se guardó y salir no pierde nada; el bloqueo de abajo no pregunta.
  // Concepto — `useRef`: una caja que conserva su valor entre renders sin volver a pintar la pantalla al cambiarlo.
  const leaving = useRef(false);
  // La llave se conserva mientras el documento sea el mismo: reintentar lo mismo no guarda dos veces (ADR-0013); si el
  // documento cambió, es otra escritura y lleva otra llave.
  const attempt = useRef<SaveAttempt | null>(null);
  const save = useMutation({
    mutationFn: ({ doc: d, key }: SaveAttempt) =>
      saved === null
        ? createProduct(api, key, d)
        : saveProduct(api, key, saved.product.id, saved.etag, d),
    onSuccess: (result) => {
      setConfirm(null);
      leaving.current = true; // Ya no hay nada sin guardar: que el bloqueo no pregunte al cambiar de pantalla.
      onSaved(result, isNew ? 'Producto creado y publicado.' : 'Cambios guardados y publicados.');
    },
    onError: (error) => {
      setConfirm(null);
      // Con una respuesta definitiva (un nombre ocupado, un conflicto), esa llave ya tiene su respuesta guardada en el
      // servidor: el siguiente intento lleva otra, aunque el documento sea el mismo (useWrite explica por qué).
      if (isFinalAnswer(error)) attempt.current = null;
    },
  });
  // Archivar y regresar: con useWrite, la misma llave si se reintenta después de perder la respuesta.
  const archive = useWrite<SavedProduct>(() => Promise.resolve());
  const setArchived = (to: boolean) => {
    if (saved === null) return; // Un producto nuevo no se archiva.
    archive.mutate(
      {
        id: `archivar:${saved.product.id}:${String(to)}`,
        run: (key) => setProductArchived(api, key, saved.product.id, to),
      },
      {
        onSuccess: (result) => {
          setConfirm(null);
          onSaved(
            result,
            to ? 'Producto archivado: ya no sale en el menú.' : 'Producto de regreso en el menú.',
          );
        },
        onError: () => {
          setConfirm(null);
        },
      },
    );
  };
  // «Volver a abrir»: si no se pudo leer lo guardado, se dice aquí y lo escrito se queda.
  const [reloadFailed, setReloadFailed] = useState(false);
  const [reloading, setReloading] = useState(false);

  // Los errores del último guardado solo cuentan si el documento no ha cambiado desde entonces.
  const saveError = save.error !== null && save.variables.doc === doc ? save.error : null;
  const conflict = saveError instanceof ApiError && saveError.code === 'EDIT_CONFLICT';
  const savedProblems = menuProblemsOf(saveError);
  const problems: readonly MenuProblem[] = savedProblems.length > 0 ? savedProblems : liveProblems;
  const fieldErrors = new Map([...fieldErrorsOf(validation.error), ...fieldErrorsOf(saveError)]);
  const otherError =
    saveError !== null &&
    !conflict &&
    savedProblems.length === 0 &&
    fieldErrorsOf(saveError).size === 0
      ? menuErrorMessage(saveError)
      : null;

  // -- Salir sin guardar -----------------------------------------------------------------------------------------
  // Concepto — `useBlocker`: TanStack Router pregunta a `shouldBlockFn` antes de cambiar de pantalla; con
  // `withResolver` regresa `status: 'blocked'` y las funciones para seguir (`proceed`) o quedarse (`reset`).
  const blocker = useBlocker({
    shouldBlockFn: () => dirty && !leaving.current,
    enableBeforeUnload: () => dirty && !leaving.current,
    withResolver: true,
  });

  const setDoc = (next: EditorProduct) => {
    setState((s) => withDoc(s, next, newId));
  };

  const openSave = () => {
    if (attempt.current?.doc !== doc) attempt.current = { doc, key: newId() };
    setConfirm('save');
  };

  const title =
    doc.name.trim() === '' ? (isNew ? 'Producto nuevo' : 'Producto sin nombre') : doc.name;

  return (
    <section className="grid gap-4">
      <div className="grid gap-4 p-4 lg:p-8">
        <header className="grid gap-2">
          <Link
            to="/s/$branchId/admin/menu"
            params={{ branchId: branch.id }}
            className="flex items-center gap-1 text-ink-secondary underline"
          >
            <Icon name="back" />
            Menú
          </Link>
          <div className="flex flex-wrap items-center justify-between gap-3">
            <h1 className="text-2xl font-bold">{title}</h1>
            {saved !== null && (
              <Button
                variant="secondary"
                icon={archived ? 'unarchive' : 'archive'}
                // Con cambios sin guardar no se archiva: el formulario se rehace con lo guardado y se perderían.
                isDisabled={dirty || archive.isPending}
                onPress={() => {
                  if (archived) setArchived(false);
                  else setConfirm('archive');
                }}
              >
                {archived ? 'Regresar al menú' : 'Archivar producto'}
              </Button>
            )}
          </div>
          {archived && (
            <p className="flex items-center gap-2 text-ink-secondary">
              <Icon name="info" />
              Está archivado: no sale en el menú de ninguna sucursal.
            </p>
          )}
        </header>

        {notice != null && !dirty && (
          <p
            role="status"
            className="flex items-center gap-2 rounded-md bg-success-subtle p-3 text-success-text"
          >
            <Icon name="success" />
            {notice}
          </p>
        )}

        {conflict && (
          <div
            role="alert"
            className="grid gap-2 rounded-md bg-warning-subtle p-3 text-warning-text"
          >
            <p className="flex items-center gap-2 font-bold">
              <Icon name="warning" />
              Alguien más guardó este producto mientras lo editabas.
            </p>
            <p>Vuelve a abrirlo para ver lo último; tus cambios de ahora se pierden.</p>
            {onReload !== undefined && (
              <Button
                variant="secondary"
                className="justify-self-start"
                isPending={reloading}
                onPress={() => {
                  setReloading(true);
                  setReloadFailed(false);
                  // Si lo pudo leer, el formulario se rehace (otra llave) y este estado se va con él.
                  void onReload().then((ok) => {
                    setReloading(false);
                    setReloadFailed(!ok);
                  });
                }}
              >
                Volver a abrir
              </Button>
            )}
            {reloadFailed && (
              <p className="flex items-center gap-2">
                <Icon name="error" />
                No pudimos leer lo guardado. Revisa la conexión e inténtalo otra vez; lo que
                escribiste sigue aquí.
              </p>
            )}
          </div>
        )}

        {(otherError !== null || archive.isError) && (
          <p
            role="alert"
            className="flex items-center gap-2 rounded-md bg-error-subtle p-3 text-error-text"
          >
            <Icon name="error" />
            {otherError ?? menuErrorMessage(archive.error)}
          </p>
        )}

        <ProblemSummary problems={problems} />

        <DataSection
          doc={doc}
          onChange={(patch) => {
            setDoc({ ...doc, ...patch });
          }}
          categories={categories}
          taxProfiles={taxProfiles}
          fieldErrors={fieldErrors}
        />
        <VariantsSection
          doc={doc}
          onDoc={setDoc}
          makeId={newId}
          problems={problems}
          fieldErrors={fieldErrors}
        />
        <GroupsSection
          doc={doc}
          onDoc={setDoc}
          makeId={newId}
          problems={problems}
          fieldErrors={fieldErrors}
          otherProducts={otherProducts}
        />
        <PricesSection
          doc={doc}
          table={table}
          onTable={(next) => {
            setState((s) => withTable(s, next));
          }}
          savedRules={isNew ? [] : start.price_rules}
          problems={problems}
        />
        <CustomerPreview
          doc={doc}
          {...(saved === null ? {} : { productId: saved.product.id })}
          {...(previewBranch === undefined ? {} : { branch: previewBranch })}
        />
        {saved !== null && <BranchSection product={saved.product} />}
      </div>

      <BottomBar className="flex flex-wrap items-center justify-end gap-3">
        <p className="mr-auto text-ink-secondary" aria-live="polite">
          {dirty ? 'Hay cambios sin guardar.' : 'Sin cambios.'}
        </p>
        {!isNew && (
          <Button
            variant="ghost"
            isDisabled={!dirty || save.isPending}
            onPress={() => {
              setConfirm('discard');
            }}
          >
            Descartar cambios
          </Button>
        )}
        <Button
          // Sin nombre tampoco: el servidor lo rechazaría (y la revisión en vivo no corre sin nombre).
          isDisabled={!dirty || !hasName(doc) || hasErrors(problems) || save.isPending}
          onPress={openSave}
        >
          {isNew ? 'Crear producto' : 'Guardar cambios'}
        </Button>
      </BottomBar>

      <ConfirmDialog
        isOpen={confirm === 'save'}
        title={isNew ? `¿Crear «${title}»?` : `¿Guardar los cambios de «${title}»?`}
        confirmLabel={isNew ? 'Crear y publicar' : 'Guardar y publicar'}
        isPending={save.isPending}
        onConfirm={() => {
          if (attempt.current !== null) save.mutate(attempt.current);
        }}
        onCancel={() => {
          setConfirm(null);
        }}
      >
        <ul className="list-disc pl-5">
          {changeLines.map((line) => (
            <li key={line}>{line}</li>
          ))}
        </ul>
        <p className="text-ink-secondary">{SAVE_NOTE}</p>
      </ConfirmDialog>

      <ConfirmDialog
        isOpen={confirm === 'discard'}
        title="¿Descartar los cambios?"
        confirmLabel="Descartar cambios"
        variant="danger"
        onConfirm={() => {
          setState(editorStateOf(start, newId));
          save.reset();
          setConfirm(null);
        }}
        onCancel={() => {
          setConfirm(null);
        }}
      >
        <p>El producto se queda como está guardado.</p>
      </ConfirmDialog>

      <ConfirmDialog
        isOpen={confirm === 'archive'}
        title={`¿Archivar «${title}»?`}
        confirmLabel="Archivar producto"
        variant="danger"
        isPending={archive.isPending}
        onConfirm={() => {
          setArchived(true);
        }}
        onCancel={() => {
          setConfirm(null);
        }}
      >
        <p>
          Sale del menú de todas las sucursales. Se puede regresar después con «Ver archivados».
        </p>
      </ConfirmDialog>

      <ConfirmDialog
        isOpen={blocker.status === 'blocked'}
        title="¿Salir sin guardar?"
        confirmLabel="Salir sin guardar"
        cancelLabel="Seguir editando"
        variant="danger"
        onConfirm={() => {
          blocker.proceed?.();
        }}
        onCancel={() => {
          blocker.reset?.();
        }}
      >
        <p>Los cambios de este producto se pierden.</p>
      </ConfirmDialog>
    </section>
  );
}
