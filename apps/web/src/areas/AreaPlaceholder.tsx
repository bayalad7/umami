/**
 * El aviso que muestra un área mientras sus pantallas no existen: qué es y en qué sesión llegan.
 *
 * @packageDocumentation
 */

import { Icon } from '@umami/ui';

import { areas, type AreaId } from '../access';

/** El aviso de un área todavía sin pantallas. */
export function AreaPlaceholder({ area }: { area: AreaId }) {
  const { label, description, icon, arrives } = areas[area];
  return (
    <section className="grid gap-3 p-4 lg:p-8">
      <h1 className="flex items-center gap-2 text-2xl font-bold">
        <Icon name={icon} size={28} />
        {label}
      </h1>
      <p className="text-ink-secondary">{description}.</p>
      <p className="flex items-center gap-2 rounded-md bg-info-subtle p-3 text-info-text">
        <Icon name="info" />
        Sus pantallas llegan en la sesión {arrives}.
      </p>
    </section>
  );
}
