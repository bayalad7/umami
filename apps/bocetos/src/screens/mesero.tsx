// Pantallas del MESERO (tablet horizontal de 1024 × 768): mapa de mesas y orden.

import {
  Button,
  DishTile,
  Icon,
  IconButton,
  LateBadge,
  Logo,
  Money,
  SectionTitle,
  StatusBadge,
  Stepper,
} from '@umami/ui';
import type { ReactNode } from 'react';

import { menu, tables } from '../data';
import type { Table } from '../data';

/** Barra superior del personal: Umami es la marca visible; quién está y su turno. */
export function StaffBar({ title, right }: { title: string; right?: ReactNode }) {
  return (
    <header className="flex items-center gap-3 border-b border-border-subtle bg-surface-raised px-4 py-2">
      <Logo size={28} />
      <p className="text-lg font-bold">{title}</p>
      <div className="ml-auto flex items-center gap-3 text-sm text-ink-secondary">{right}</div>
    </header>
  );
}

/**
 * Cómo se ve cada mesa según su estado. Texto + ícono + color, como los estados de operación.
 *
 * «Pidió la cuenta» usa los tokens de «entregado» (neutro): sus platillos ya se entregaron y solo falta cobrar. Antes
 * usaba el ámbar de «retrasado» y se confundía con una mesa retrasada (conceptos/estados.md, P-037). No usa `info`
 * porque `info` es el mismo color que «en preparación», el de una mesa ocupada. Retrasada no es un estado de la mesa:
 * es una condición que se marca aparte, con {@link LateBadge}.
 *
 * Concepto — `Record<Table['state'], …>`: `Table['state']` toma el tipo del campo `state` de `Table`
 * ('free' | 'busy' | 'ready' | 'bill'); el objeto tiene que cubrir los cuatro.
 */
const TABLE_LOOK: Record<Table['state'], { label: string; className: string }> = {
  free: { label: 'Libre', className: 'border-border-strong bg-surface-raised' },
  busy: { label: 'Ocupada', className: 'border-status-preparing bg-status-preparing-subtle' },
  ready: { label: 'Platillos listos', className: 'border-status-ready bg-status-ready-subtle' },
  bill: {
    label: 'Pidió la cuenta',
    className: 'border-status-delivered bg-status-delivered-subtle',
  },
};

/** 6. Mapa de mesas: de un vistazo, qué mesa necesita algo. */
export function TablesScreen() {
  return (
    <div className="flex h-full flex-col bg-surface-canvas">
      <StaffBar
        title="Sala"
        right={
          <>
            Mesero: Luis · <Icon name="user" size={16} /> 5 mesas
          </>
        }
      />
      <div className="flex flex-wrap gap-3 px-4 pt-3 text-sm">
        {Object.entries(TABLE_LOOK).map(([k, v]) => (
          <span key={k} className={`rounded-full border px-3 py-1 ${v.className}`}>
            {v.label}
          </span>
        ))}
        <LateBadge />
      </div>
      <div className="grid flex-1 grid-cols-3 gap-3 p-4">
        {tables.map((t) => (
          <div
            key={t.id}
            className={`grid content-between gap-2 rounded-xl border-2 p-4 ${TABLE_LOOK[t.state].className}`}
          >
            <div className="flex items-baseline justify-between">
              <p className="text-3xl font-bold">
                {t.label === 'Barra' ? 'Barra' : `Mesa ${t.label}`}
              </p>
              <span className="text-sm text-ink-secondary">{t.seats} lugares</span>
            </div>
            {t.state === 'free' ? (
              <p className="text-lg text-ink-secondary">Libre</p>
            ) : (
              <>
                <p className="flex items-center gap-2 text-lg font-semibold">
                  {t.state === 'ready' && <Icon name="ready" />}
                  {t.state === 'bill' && <Icon name="receipt" />}
                  {TABLE_LOOK[t.state].label}
                </p>
                {t.lateMinutes !== undefined && (
                  <LateBadge minutes={t.lateMinutes} className="justify-self-start" />
                )}
                <div className="flex justify-between text-base text-ink-secondary tabular-nums">
                  <span>
                    {t.guests} personas · {t.minutes} min
                  </span>
                  {t.totalCents !== undefined && (
                    <Money cents={t.totalCents} className="font-semibold text-ink" />
                  )}
                </div>
              </>
            )}
          </div>
        ))}
      </div>
      <div className="border-t border-border-subtle bg-surface-raised p-3">
        <Button icon="add" className="w-full">
          Abrir mesa
        </Button>
      </div>
    </div>
  );
}

/** 7. Orden de una mesa: menú a la izquierda, la orden a la derecha, enviar a cocina por tiempos. */
export function OrderScreen() {
  return (
    <div className="flex h-full flex-col bg-surface-canvas">
      <StaffBar
        title="Mesa 4 · 5 personas"
        right={
          <>
            Abierta 13:21 · <span className="tabular-nums">12 min</span>
          </>
        }
      />
      <div className="grid flex-1 grid-cols-[1fr_380px] overflow-hidden">
        <div className="grid content-start gap-3 overflow-auto p-4">
          <div className="flex gap-2">
            {['Aguachiles', 'Ceviches', 'Cócteles', 'Bebidas'].map((c, i) => (
              <span
                key={c}
                className={
                  i === 0
                    ? 'rounded-full bg-ink px-4 py-2 text-sm font-semibold text-ink-inverse'
                    : 'rounded-full border border-border-strong px-4 py-2 text-sm'
                }
              >
                {c}
              </span>
            ))}
          </div>
          <div className="grid grid-cols-2 gap-3">
            {menu.map((d) => (
              <DishTile key={d.id} name={d.name} cents={d.fromCents} soldOut={d.soldOut} />
            ))}
          </div>
        </div>
        <aside className="flex flex-col border-l border-border-subtle bg-surface-raised">
          <div className="grid flex-1 content-start gap-3 overflow-auto p-4">
            <SectionTitle aside="Ya en cocina">Entradas</SectionTitle>
            <div className="flex items-center justify-between gap-2">
              <div>
                <p className="font-semibold">2 Ceviche de pescado</p>
                <p className="text-sm text-ink-secondary">Sin cebolla</p>
              </div>
              <StatusBadge status="preparing" />
            </div>
            <SectionTitle aside="Sin enviar">Fuertes</SectionTitle>
            {[
              { n: 'Aguachile verde', d: 'Kilo · Mixto · Nivel 2', q: 1 },
              { n: 'Aguachile negro', d: 'Medio kilo · Camarón', q: 2 },
            ].map((l) => (
              <div key={l.n} className="flex items-center justify-between gap-2">
                <div>
                  <p className="font-semibold">{l.n}</p>
                  <p className="text-sm text-ink-secondary">{l.d}</p>
                </div>
                <Stepper label={`Cantidad de ${l.n}`} hideLabel defaultValue={l.q} />
              </div>
            ))}
            <div className="flex items-center gap-2">
              <IconButton icon="edit" label="Agregar nota" variant="secondary" />
              <span className="text-sm text-ink-muted">Nota para cocina</span>
            </div>
          </div>
          <div className="grid gap-2 border-t border-border-subtle p-4">
            <div className="flex justify-between text-lg font-bold">
              <span>Total de la mesa</span>
              <Money cents={148000} />
            </div>
            <Button icon="kitchen" className="w-full">
              Enviar fuertes a cocina
            </Button>
            <Button variant="secondary" className="w-full" icon="receipt">
              Pedir la cuenta
            </Button>
          </div>
        </aside>
      </div>
    </div>
  );
}
