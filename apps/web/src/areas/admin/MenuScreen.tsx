/**
 * El menú de la empresa (`/s/$branchId/admin/menu`, sesión 1.3.5, CU-022): sus secciones en orden, con sus productos.
 * Aquí se crean, renombran, ordenan, archivan y regresan las secciones, y se abre cada producto en su editor.
 *
 * Cómo funciona:
 * - Lee `GET /v1/menu` con TanStack Query ({@link adminMenuQuery}). Con «Ver archivados» (`?archivados=true` en la
 *   dirección, para que un enlace lo conserve) pide también lo archivado.
 * - Cada cambio es una escritura con su `Idempotency-Key` (`useWrite`, que la repite si se reintenta lo mismo) y, al
 *   terminar, se vuelve a pedir el menú: la lista siempre muestra lo que guardó el servidor, nunca una suposición de
 *   la pantalla.
 * - Quien no es administrador en todas sus sucursales ve por qué no puede ({@link MenuDenied}); la API respondería
 *   `403` de todos modos.
 *
 * @packageDocumentation
 */

import { formatMoney } from '@umami/domain';
import { Button, Card, cx, focusRingNative, Icon, IconButton, Switch, TextField } from '@umami/ui';
import { useQuery } from '@tanstack/react-query';
import { Link, useNavigate, useRouteContext, useSearch } from '@tanstack/react-router';
import { useState, type SubmitEvent } from 'react';

import { menuEditAccess } from '../../access';
import {
  adminMenuQuery,
  createCategory,
  invalidateMenu,
  renameCategory,
  reorderCategories,
  setCategoryArchived,
  type AdminMenu,
  type MenuCategory,
  type MenuProduct,
} from '../../menu/api';
import { menuErrorMessage } from '../../menu/messages';
import { useWrite } from '../../menu/useWrite';
import { ErrorScreen, PendingScreen } from '../../screens/common';
import { MenuDenied } from './MenuDenied';

/** La pantalla del menú. Revisa primero si la persona puede editar el menú de la empresa. */
export function MenuScreen() {
  const { session } = useRouteContext({ from: '/s/$branchId/admin' });
  const access = menuEditAccess(session);
  return access.ok ? <MenuList /> : <MenuDenied missingIn={access.missingIn} />;
}

/** El precio más bajo de un producto («desde $150.00»), o nada si todavía no tiene precios. */
function fromPrice(p: MenuProduct): string | null {
  const prices = p.price_rules.map((r) => r.price_cents);
  return prices.length === 0 ? null : `desde ${formatMoney(Math.min(...prices))}`;
}

/** La lista de secciones con sus productos. */
function MenuList() {
  const { api, queryClient, branch } = useRouteContext({ from: '/s/$branchId/admin' });
  const { archivados = false } = useSearch({ from: '/s/$branchId/admin/menu' });
  const navigate = useNavigate({ from: '/s/$branchId/admin/menu' });
  const menu = useQuery(adminMenuQuery(api, archivados));

  // Concepto — useMutation (dentro de useWrite): una escritura con su estado (en curso, error). Cada `mutate` dice qué
  // escritura es (`id`) y cómo se hace con su llave (`run`); si se pierde la respuesta y la persona vuelve a tocar lo
  // mismo, va la misma llave y el servidor no repite el cambio.
  const change = useWrite(() => invalidateMenu(queryClient));

  if (menu.isPending) return <PendingScreen />;
  // Solo sin datos se cambia la pantalla por el error: si falla una actualización de fondo, se sigue viendo la lista.
  if (menu.data === undefined) {
    return (
      <ErrorScreen
        error={menu.error}
        reset={() => {
          void menu.refetch();
        }}
      />
    );
  }

  const categories = [...menu.data.categories].sort((a, b) => a.sort - b.sort);
  const active = categories.filter((c) => c.archived_at === null);

  /** Mueve una sección un lugar: manda el orden completo de las vigentes. */
  const moveCategory = (id: string, delta: -1 | 1) => {
    const ids = active.map((c) => c.id);
    const from = ids.indexOf(id);
    const to = from + delta;
    if (from < 0 || to < 0 || to >= ids.length) return;
    [ids[from], ids[to]] = [ids[to] ?? id, id];
    change.mutate({ id: `orden:${ids.join(',')}`, run: (key) => reorderCategories(api, key, ids) });
  };

  return (
    <section className="grid gap-4 p-4 lg:p-8">
      <header className="flex flex-wrap items-end justify-between gap-3">
        <div className="grid gap-1">
          <h1 className="text-2xl font-bold">Menú</h1>
          <p className="text-ink-secondary">
            Es el mismo en todas las sucursales.
            {menu.data.menu_version !== null &&
              ` Versión ${String(menu.data.menu_version)} del menú.`}
          </p>
        </div>
        <div className="flex flex-wrap items-center gap-4">
          <Link
            to="/s/$branchId/admin/menu/historial"
            params={{ branchId: branch.id }}
            className={cx('flex items-center gap-1 font-semibold underline', focusRingNative)}
          >
            <Icon name="history" />
            Historial de versiones
          </Link>
          <Switch
            label="Ver archivados"
            isSelected={archivados}
            onChange={(on) => {
              void navigate({ search: on ? { archivados: true } : {} });
            }}
          />
        </div>
      </header>

      {change.isError && (
        <p
          role="alert"
          className="flex items-center gap-2 rounded-md bg-error-subtle p-3 text-error-text"
        >
          <Icon name="error" />
          {menuErrorMessage(change.error)}
        </p>
      )}

      <NewCategory
        onCreate={(name, done) => {
          // El segundo argumento de mutate lleva lo que se hace solo con ESTE intento: vaciar el campo si salió bien.
          change.mutate(
            { id: `crear:${name}`, run: (key) => createCategory(api, key, name) },
            { onSuccess: done },
          );
        }}
        isPending={change.isPending}
      />

      {categories.length === 0 && (
        <p className="text-ink-secondary">
          Todavía no hay secciones. Crea la primera («Ceviches», «Bebidas») para agregarle
          productos.
        </p>
      )}

      {categories.map((c) => (
        <CategoryCard
          key={c.id}
          category={c}
          menu={menu.data}
          branchId={branch.id}
          isFirst={active[0]?.id === c.id}
          isLast={active.at(-1)?.id === c.id}
          isPending={change.isPending}
          onMove={(delta) => {
            moveCategory(c.id, delta);
          }}
          onRename={(name) => {
            change.mutate({
              id: `nombre:${c.id}:${name}`,
              run: (key) => renameCategory(api, key, c.id, name),
            });
          }}
          onArchive={(archived) => {
            change.mutate({
              id: `archivar:${c.id}:${String(archived)}`,
              run: (key) => setCategoryArchived(api, key, c.id, archived),
            });
          }}
        />
      ))}
    </section>
  );
}

/** El formulario de una sección nueva. Se vacía cuando la sección se creó (`done`); si falló, se queda lo escrito. */
function NewCategory({
  onCreate,
  isPending,
}: {
  onCreate: (name: string, done: () => void) => void;
  isPending: boolean;
}) {
  const [name, setName] = useState('');
  const submit = (event: SubmitEvent<HTMLFormElement>) => {
    // preventDefault: el formulario no recarga la página; lo manda la app.
    event.preventDefault();
    if (name.trim() === '') return;
    onCreate(name.trim(), () => {
      setName('');
    });
  };
  return (
    <form onSubmit={submit} className="flex flex-wrap items-end gap-3">
      <TextField
        label="Sección nueva"
        placeholder="Por ejemplo: Tostadas"
        value={name}
        onChange={setName}
        maxLength={80}
        className="min-w-64 flex-1"
      />
      <Button type="submit" icon="add" isPending={isPending} isDisabled={name.trim() === ''}>
        Agregar sección
      </Button>
    </form>
  );
}

/** Las props de una sección en la lista. */
interface CategoryCardProps {
  readonly category: MenuCategory;
  readonly menu: AdminMenu;
  readonly branchId: string;
  readonly isFirst: boolean;
  readonly isLast: boolean;
  readonly isPending: boolean;
  readonly onMove: (delta: -1 | 1) => void;
  readonly onRename: (name: string) => void;
  readonly onArchive: (archived: boolean) => void;
}

/** Una sección: su nombre (que se puede cambiar ahí mismo), sus acciones y sus productos. */
function CategoryCard({
  category,
  menu,
  branchId,
  isFirst,
  isLast,
  isPending,
  onMove,
  onRename,
  onArchive,
}: CategoryCardProps) {
  const [editing, setEditing] = useState<string | null>(null);
  const archived = category.archived_at !== null;
  const products = menu.products
    .filter((p) => p.category_id === category.id)
    .sort((a, b) => a.sort - b.sort);

  return (
    <Card className={cx('grid gap-3', archived && 'opacity-75')}>
      {editing === null ? (
        <div className="flex flex-wrap items-center gap-2">
          <h2 className="flex-1 text-xl font-bold">
            {category.name}
            {archived && (
              <span className="ml-2 text-sm font-semibold text-ink-muted">Archivada</span>
            )}
          </h2>
          {!archived && (
            <>
              <IconButton
                icon="moveUp"
                label={`Subir «${category.name}»`}
                variant="ghost"
                isDisabled={isFirst || isPending}
                onPress={() => {
                  onMove(-1);
                }}
              />
              <IconButton
                icon="moveDown"
                label={`Bajar «${category.name}»`}
                variant="ghost"
                isDisabled={isLast || isPending}
                onPress={() => {
                  onMove(1);
                }}
              />
              <IconButton
                icon="edit"
                label={`Cambiar el nombre de «${category.name}»`}
                variant="ghost"
                onPress={() => {
                  setEditing(category.name);
                }}
              />
            </>
          )}
          <IconButton
            icon={archived ? 'unarchive' : 'archive'}
            label={archived ? `Regresar «${category.name}» al menú` : `Archivar «${category.name}»`}
            variant="ghost"
            isDisabled={isPending}
            onPress={() => {
              onArchive(!archived);
            }}
          />
        </div>
      ) : (
        <form
          className="flex flex-wrap items-end gap-2"
          onSubmit={(event) => {
            event.preventDefault();
            if (editing.trim() !== '' && editing.trim() !== category.name) onRename(editing.trim());
            setEditing(null);
          }}
        >
          <TextField
            label="Nombre de la sección"
            value={editing}
            onChange={setEditing}
            maxLength={80}
            autoFocus
            className="min-w-64 flex-1"
          />
          <Button type="submit">Guardar nombre</Button>
          <Button
            variant="ghost"
            onPress={() => {
              setEditing(null);
            }}
          >
            Cancelar
          </Button>
        </form>
      )}

      {products.length === 0 ? (
        <p className="text-ink-secondary">Sin productos.</p>
      ) : (
        <ul className="grid gap-1">
          {products.map((p) => {
            const price = fromPrice(p);
            return (
              <li key={p.id}>
                <Link
                  to="/s/$branchId/admin/menu/$productId"
                  params={{ branchId, productId: p.id }}
                  className={cx(
                    'flex min-h-touch-staff items-center gap-3 rounded-md px-3 hover:bg-surface-sunken',
                    focusRingNative,
                  )}
                >
                  <span className="flex-1 font-medium">{p.name}</span>
                  {p.archived_at !== null && (
                    <span className="text-sm text-ink-muted">Archivado</span>
                  )}
                  {p.archived_at === null && !p.active && (
                    <span className="text-sm text-ink-muted">No está a la venta</span>
                  )}
                  <span className="text-sm text-ink-secondary">
                    {p.variants.length === 1
                      ? '1 presentación'
                      : `${String(p.variants.length)} presentaciones`}
                    {price !== null && ` · ${price}`}
                  </span>
                  <Icon name="forward" className="text-ink-muted" />
                </Link>
              </li>
            );
          })}
        </ul>
      )}

      {!archived && (
        <Link
          to="/s/$branchId/admin/menu/nuevo"
          params={{ branchId }}
          search={{ seccion: category.id }}
          className={cx(
            'flex min-h-touch-staff w-fit items-center gap-2 rounded-md px-3 font-semibold text-accent-text',
            focusRingNative,
          )}
        >
          <Icon name="add" />
          Agregar producto a «{category.name}»
        </Link>
      )}
    </Card>
  );
}
