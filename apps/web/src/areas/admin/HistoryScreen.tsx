/**
 * El historial de versiones del menú (`/s/$branchId/admin/menu/historial`, sesión 1.3.5, CU-022 paso 6): cada vez que
 * se guardó el menú, quién y cuándo, con «Restaurar» para volver a una versión anterior.
 *
 * Cómo funciona:
 * - Lee `GET /v1/menu/versions` por páginas (de la más nueva a la más vieja) con «Ver versiones anteriores».
 * - «Restaurar la versión N» pide confirmación y manda `POST …/versions/N/restore` con su `Idempotency-Key`. El
 *   servidor no borra nada de la historia: crea una versión nueva con el contenido de la vieja. Si el menú que resulta
 *   tiene errores (`422 MENU_INVALID`), no restaura nada y se muestran los problemas.
 * - La versión de la carga inicial (`format: seed`) y la actual no se restauran: su botón no aparece.
 *
 * Por qué así: un error en el menú se arregla en un minuto volviendo a como estaba ayer, sin capturar todo otra vez; y
 * como la historia no se reescribe, siempre se puede ver qué pasó y deshacer también la restauración.
 *
 * @packageDocumentation
 */

import { newId } from '@umami/api-client';
import { Button, Card, ConfirmDialog, Icon } from '@umami/ui';
import { useInfiniteQuery, useMutation } from '@tanstack/react-query';
import { Link, useRouteContext } from '@tanstack/react-router';
import { useState } from 'react';

import { menuEditAccess } from '../../access';
import {
  invalidateMenu,
  menuVersionsQuery,
  restoreVersion,
  type MenuVersionSummary,
} from '../../menu/api';
import { menuErrorMessage } from '../../menu/messages';
import { menuProblemsOf } from '../../menu/problems';
import { ErrorScreen, PendingScreen } from '../../screens/common';
import { ProblemNote } from './editor/ProblemNote';
import { MenuDenied } from './MenuDenied';

/** Fecha y hora de una versión: «24 dic 2026, 12:40». */
const whenFormat = new Intl.DateTimeFormat('es-MX', { dateStyle: 'medium', timeStyle: 'short' });

/** La pantalla del historial. Como el resto del menú, pide ser administrador en todas las sucursales. */
export function HistoryScreen() {
  const { session } = useRouteContext({ from: '/s/$branchId/admin' });
  const access = menuEditAccess(session);
  return access.ok ? <History /> : <MenuDenied missingIn={access.missingIn} />;
}

/** El historial en sí. */
function History() {
  const { api, queryClient, branch } = useRouteContext({ from: '/s/$branchId/admin' });
  const versions = useInfiniteQuery(menuVersionsQuery(api));
  const [asked, setAsked] = useState<MenuVersionSummary | null>(null);
  const [done, setDone] = useState<string | null>(null);
  const restore = useMutation({
    mutationFn: (version: number) => restoreVersion(api, newId(), version),
    onSuccess: (result) => {
      setAsked(null);
      setDone(
        `Listo: el menú quedó como en la versión ${String(result.restored_from)}. Se guardó como la versión ${String(result.menu_version)}.`,
      );
    },
    onError: () => {
      setAsked(null);
    },
    // Bien o mal, se vuelve a pedir todo lo del menú: el historial trae la versión nueva y los productos cambiaron.
    onSettled: () => invalidateMenu(queryClient),
  });

  if (versions.isPending) return <PendingScreen />;
  if (versions.isError) {
    return (
      <ErrorScreen
        error={versions.error}
        reset={() => {
          void versions.refetch();
        }}
      />
    );
  }

  const list = versions.data.pages.flatMap((p) => p.data);
  // La primera de la lista es la más nueva: lo que hay ahora.
  const current = list[0]?.version;
  const problems = menuProblemsOf(restore.error);

  return (
    <section className="grid gap-4 p-4 lg:p-8">
      <header className="grid gap-2">
        <Link
          to="/s/$branchId/admin/menu"
          params={{ branchId: branch.id }}
          className="flex items-center gap-1 text-ink-secondary underline"
        >
          <Icon name="back" />
          Menú
        </Link>
        <h1 className="text-2xl font-bold">Historial del menú</h1>
        <p className="text-ink-secondary">
          Cada vez que se guarda el menú queda una versión. Restaurar una crea otra versión nueva:
          nada se borra y los pedidos ya hechos no cambian.
        </p>
      </header>

      {done !== null && (
        <p
          role="status"
          className="flex items-center gap-2 rounded-md bg-success-subtle p-3 text-success-text"
        >
          <Icon name="success" />
          {done}
        </p>
      )}
      {restore.isError && (
        <div role="alert" className="grid gap-2 rounded-md bg-error-subtle p-3 text-error-text">
          <p className="flex items-center gap-2">
            <Icon name="error" />
            {problems.length > 0
              ? 'No se restauró: el menú de esa versión tendría estos errores con lo de hoy.'
              : menuErrorMessage(restore.error)}
          </p>
          {problems.length > 0 && <ProblemNote problems={problems} />}
        </div>
      )}

      {list.length === 0 && (
        <p className="text-ink-secondary">Todavía no hay versiones guardadas.</p>
      )}
      <ol className="grid gap-3" aria-label="Versiones del menú">
        {list.map((v) => (
          <li key={v.version}>
            <Card className="flex flex-wrap items-center justify-between gap-3">
              <div className="grid gap-1">
                <p className="flex flex-wrap items-center gap-2 font-bold">
                  Versión {v.version}
                  {v.version === current && (
                    <span className="flex items-center gap-1 text-sm font-semibold text-success-text">
                      <Icon name="success" />
                      Actual
                    </span>
                  )}
                </p>
                {v.label !== null && <p>{v.label}</p>}
                <p className="text-sm text-ink-secondary">
                  {whenFormat.format(new Date(v.created_at))}
                  {v.published_by !== null && ` · ${v.published_by.name}`}
                  {v.format === 'seed' && ' · Carga inicial del menú'}
                </p>
              </div>
              {v.restorable && v.version !== current && (
                <Button
                  variant="secondary"
                  icon="history"
                  isDisabled={restore.isPending}
                  onPress={() => {
                    setDone(null);
                    setAsked(v);
                  }}
                >
                  {`Restaurar la versión ${String(v.version)}`}
                </Button>
              )}
            </Card>
          </li>
        ))}
      </ol>
      {versions.hasNextPage && (
        <Button
          variant="secondary"
          className="justify-self-center"
          isPending={versions.isFetchingNextPage}
          onPress={() => {
            void versions.fetchNextPage();
          }}
        >
          Ver versiones anteriores
        </Button>
      )}

      <ConfirmDialog
        isOpen={asked !== null}
        title={asked === null ? '' : `¿Restaurar la versión ${String(asked.version)}?`}
        confirmLabel={
          asked === null ? 'Restaurar' : `Restaurar la versión ${String(asked.version)}`
        }
        isPending={restore.isPending}
        onConfirm={() => {
          if (asked !== null) restore.mutate(asked.version);
        }}
        onCancel={() => {
          setAsked(null);
        }}
      >
        <p>
          El menú y los ajustes de cada sucursal vuelven a como estaban: lo creado después se
          archiva y lo archivado después regresa.
        </p>
        <p className="text-ink-secondary">
          Aplica en cuanto confirmes, en todas las sucursales. Lo ya pedido conserva su precio. Se
          puede deshacer restaurando la versión actual después.
        </p>
      </ConfirmDialog>
    </section>
  );
}
