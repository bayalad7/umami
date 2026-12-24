/**
 * La portada de la administración (`/s/$branchId/admin`): las partes que ya tienen pantallas y lo que llega después.
 * Se carga bajo demanda (cada área es un archivo aparte al compilar, ver router.tsx).
 *
 * @packageDocumentation
 */

import { Card, cx, focusRingNative, Icon, type AppIconName } from '@umami/ui';
import { Link, useRouteContext } from '@tanstack/react-router';

import { areas } from '../access';

/** Una parte de la administración que todavía no tiene pantallas, y en qué sesión llega. */
const comingSoon: readonly { label: string; icon: AppIconName; arrives: string }[] = [
  { label: 'Personal e invitaciones', icon: 'user', arrives: 'una sesión siguiente (P-082)' },
  { label: 'Dispositivos de la sucursal', icon: 'phone', arrives: 'una sesión siguiente' },
];

/** La portada. `export default`: así la pide `lazyRouteComponent` en el router. */
export default function AdminHome() {
  const { branch } = useRouteContext({ from: '/s/$branchId/admin' });
  const { label, icon } = areas.admin;
  return (
    <section className="grid gap-4 p-4 lg:p-8">
      <h1 className="flex items-center gap-2 text-2xl font-bold">
        <Icon name={icon} size={28} />
        {label}
      </h1>
      <div className="grid gap-3 md:grid-cols-2">
        {/* Cada tarjeta entera es el enlace: más fácil de tocar en una tablet. */}
        <AdminCard
          to="/s/$branchId/admin/menu"
          branchId={branch.id}
          icon="menu"
          title="Menú"
          text="Secciones, productos, presentaciones, opciones y precios (de toda la empresa)."
        />
        <AdminCard
          to="/s/$branchId/admin/estaciones"
          branchId={branch.id}
          icon="kitchen"
          title="Estaciones"
          text={`Dónde se prepara cada cosa en ${branch.name} y cuándo avisar que va tarde.`}
        />
      </div>
      <ul className="grid gap-2 text-ink-secondary">
        {comingSoon.map((item) => (
          <li key={item.label} className="flex items-center gap-2">
            <Icon name={item.icon} />
            {item.label}: llega en {item.arrives}.
          </li>
        ))}
      </ul>
    </section>
  );
}

/** Una tarjeta enlace de la portada de administración. */
function AdminCard({
  to,
  branchId,
  icon,
  title,
  text,
}: {
  to: '/s/$branchId/admin/menu' | '/s/$branchId/admin/estaciones';
  branchId: string;
  icon: AppIconName;
  title: string;
  text: string;
}) {
  return (
    <Link to={to} params={{ branchId }} className={cx('rounded-lg', focusRingNative)}>
      <Card className="grid h-full gap-1 hover:bg-surface-sunken">
        <span className="flex items-center gap-2 text-lg font-bold">
          <Icon name={icon} />
          {title}
        </span>
        <span className="text-ink-secondary">{text}</span>
      </Card>
    </Link>
  );
}
