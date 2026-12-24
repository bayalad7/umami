/**
 * Las estaciones de la sucursal (`/s/$branchId/admin/estaciones`, sesión 1.3.5, CU-022): dónde se prepara cada cosa
 * (fría, caliente, barra) y cuándo avisar que un platillo va tarde.
 *
 * Cómo funciona:
 * - Lee `GET /v1/branches/{id}/stations` (con «Ver archivadas», también las archivadas).
 * - Crear, cambiar (nombre y aviso de retraso) y archivar son escrituras con su `Idempotency-Key` (`useWrite`, que la
 *   repite si se reintenta lo mismo); al terminar se vuelve a pedir la lista. El tipo de una estación no cambia: para otro tipo se crea otra.
 * - Archivar una estación en uso responde `409 STATION_IN_USE` y se explica qué hacer.
 *
 * Por qué aquí y no en el menú: las estaciones son de la operación de cada sucursal, no del menú de la empresa. Basta
 * con ser administrador de esta sucursal (permiso `ManageMenu` en ella).
 *
 * @packageDocumentation
 */

import type { Schemas } from '@umami/api-client';
import { Button, Card, Icon, IconButton, Select, Stepper, Switch, TextField } from '@umami/ui';
import { useQuery } from '@tanstack/react-query';
import { useRouteContext } from '@tanstack/react-router';
import { useState, type SubmitEvent } from 'react';

import {
  archiveStation,
  createStation,
  invalidateBranchMenu,
  stationsQuery,
  updateStation,
  type Station,
} from '../../menu/branch-api';
import { optionsOf, stationKindLabels } from '../../menu/labels';
import { menuErrorMessage } from '../../menu/messages';
import { useWrite } from '../../menu/useWrite';
import { ErrorScreen, PendingScreen } from '../../screens/common';

/** Los minutos para avisar de retraso cuando se crea una estación (se pueden cambiar después). */
const DEFAULT_LATE_MINUTES = 15;

/** La pantalla de estaciones. */
export function StationsScreen() {
  const { api, queryClient, branch } = useRouteContext({ from: '/s/$branchId/admin' });
  const [showArchived, setShowArchived] = useState(false);
  const stations = useQuery(stationsQuery(api, branch.id, showArchived));
  const change = useWrite(() => invalidateBranchMenu(queryClient, branch.id));

  if (stations.isPending) return <PendingScreen />;
  // Solo sin datos se cambia la pantalla por el error: si falla una actualización de fondo, se sigue viendo la lista.
  if (stations.data === undefined) {
    return (
      <ErrorScreen
        error={stations.error}
        reset={() => {
          void stations.refetch();
        }}
      />
    );
  }
  const list = [...stations.data].sort((a, b) => a.sort - b.sort);

  return (
    <section className="grid gap-4 p-4 lg:p-8">
      <header className="flex flex-wrap items-end justify-between gap-3">
        <div className="grid gap-1">
          <h1 className="text-2xl font-bold">Estaciones de {branch.name}</h1>
          <p className="text-ink-secondary">
            Dónde se prepara cada producto. Cada producto va a la estación de su tipo, o a la que se
            elija en su editor.
          </p>
        </div>
        <Switch label="Ver archivadas" isSelected={showArchived} onChange={setShowArchived} />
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

      <NewStation
        isPending={change.isPending}
        onCreate={(input, done) => {
          change.mutate(
            {
              id: `crear:${JSON.stringify(input)}`,
              run: (key) => createStation(api, key, branch.id, input),
            },
            { onSuccess: done },
          );
        }}
      />

      {list.length === 0 && (
        <p className="text-ink-secondary">
          Todavía no hay estaciones. Crea una por cada lugar donde se prepara: «Barra fría»,
          «Plancha», «Bebidas».
        </p>
      )}
      <ul className="grid gap-3">
        {list.map((s) => (
          <li key={`${s.id}:${s.name}:${String(s.late_enabled)}:${String(s.late_after_minutes)}`}>
            <StationCard
              station={s}
              isPending={change.isPending}
              onSave={(patch) => {
                change.mutate({
                  id: `cambiar:${s.id}:${JSON.stringify(patch)}`,
                  run: (key) => updateStation(api, key, branch.id, s.id, patch),
                });
              }}
              onArchive={() => {
                change.mutate({
                  id: `archivar:${s.id}`,
                  run: (key) => archiveStation(api, key, branch.id, s.id),
                });
              }}
            />
          </li>
        ))}
      </ul>
    </section>
  );
}

/** El formulario de una estación nueva. */
function NewStation({
  isPending,
  onCreate,
}: {
  isPending: boolean;
  onCreate: (input: Schemas['StationInput'], done: () => void) => void;
}) {
  const [name, setName] = useState('');
  const [kind, setKind] = useState<Schemas['StationKind']>('cold');
  const submit = (event: SubmitEvent<HTMLFormElement>) => {
    event.preventDefault(); // El formulario no recarga la página; lo manda la app.
    if (name.trim() === '') return;
    onCreate(
      { name: name.trim(), kind, late_enabled: true, late_after_minutes: DEFAULT_LATE_MINUTES },
      () => {
        setName('');
      },
    );
  };
  return (
    <form onSubmit={submit} className="flex flex-wrap items-end gap-3">
      <TextField
        label="Estación nueva"
        placeholder="Por ejemplo: Barra fría"
        value={name}
        onChange={setName}
        maxLength={80}
        className="min-w-64 flex-1"
      />
      <Select
        label="Tipo"
        value={kind}
        onChange={(id) => {
          setKind(id as Schemas['StationKind']);
        }}
        options={optionsOf(stationKindLabels)}
        className="min-w-40"
      />
      <Button type="submit" icon="add" isPending={isPending} isDisabled={name.trim() === ''}>
        Agregar estación
      </Button>
    </form>
  );
}

/** Una estación: su nombre, su tipo, el aviso de retraso y archivar. Los cambios se guardan con «Guardar cambios». */
function StationCard({
  station,
  isPending,
  onSave,
  onArchive,
}: {
  station: Station;
  isPending: boolean;
  onSave: (patch: Schemas['StationUpdate']) => void;
  onArchive: () => void;
}) {
  const [name, setName] = useState(station.name);
  const [lateEnabled, setLateEnabled] = useState(station.late_enabled);
  const [lateMinutes, setLateMinutes] = useState(station.late_after_minutes);
  const archived = station.archived_at !== null;
  const changed =
    name.trim() !== station.name ||
    lateEnabled !== station.late_enabled ||
    lateMinutes !== station.late_after_minutes;

  return (
    <Card className="grid gap-3">
      <div className="flex flex-wrap items-end gap-3">
        <TextField
          label="Nombre"
          value={name}
          onChange={setName}
          maxLength={80}
          isDisabled={archived}
          className="min-w-56 flex-1"
        />
        <span className="pb-3 text-ink-secondary">{stationKindLabels[station.kind]}</span>
        {archived ? (
          <span className="pb-3 text-ink-secondary">Archivada</span>
        ) : (
          <IconButton
            icon="archive"
            label={`Archivar «${station.name}»`}
            isDisabled={isPending}
            onPress={onArchive}
          />
        )}
      </div>
      {!archived && (
        <div className="flex flex-wrap items-end gap-3">
          <Switch
            label="Avisar si un platillo va tarde"
            isSelected={lateEnabled}
            onChange={setLateEnabled}
          />
          {lateEnabled && (
            <Stepper
              label="Minutos para avisar"
              value={lateMinutes}
              minValue={1}
              maxValue={240}
              onChange={(n) => {
                // Un campo de número vacío da NaN: no se cambia hasta que haya un número.
                if (Number.isInteger(n)) setLateMinutes(n);
              }}
            />
          )}
          <Button
            variant="secondary"
            isDisabled={isPending || !changed || name.trim() === ''}
            onPress={() => {
              onSave({
                name: name.trim(),
                late_enabled: lateEnabled,
                late_after_minutes: lateMinutes,
              });
            }}
          >
            Guardar cambios
          </Button>
        </div>
      )}
    </Card>
  );
}
