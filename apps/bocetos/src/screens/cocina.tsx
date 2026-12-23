// Pantalla de COCINA (pantalla horizontal de 1920 × 1080, tema de alto contraste, leída a un metro o más).

import { Button, Icon, LateBadge, StatusBadge, cx } from '@umami/ui';

import { tickets } from '../data';
import type { Ticket } from '../data';
import { StaffBar } from './mesero';

/**
 * En qué va la comanda según el estado de sus platillos: decide la acción de su botón («Empezar», «Marcar listo»,
 * «Entregar»). Los cancelados no cuentan.
 */
function phase(t: Ticket): 'preparing' | 'pending' | 'ready' {
  const s = t.items.map((i) => i.status);
  if (s.includes('preparing')) return 'preparing';
  if (s.includes('pending')) return 'pending';
  return 'ready';
}

/**
 * El color de la franja de una comanda: ámbar si algún platillo está retrasado; si no, el de su fase.
 *
 * Por qué aparte de `phase`: «retrasado» es una condición, no un estado (conceptos/estados.md). Una comanda retrasada
 * sigue «en preparación» (y su botón sigue diciendo «Marcar listo»); solo la franja avisa que va tarde.
 */
function stripe(t: Ticket): 'late' | 'preparing' | 'pending' | 'ready' {
  return t.items.some((i) => i.late === true) ? 'late' : phase(t);
}

const STRIPE = {
  late: 'border-status-late',
  preparing: 'border-status-preparing',
  pending: 'border-status-pending',
  ready: 'border-status-ready',
} as const;

/** 8. Tablero de comandas: por orden de llegada, tiempo enorme, estado por platillo, una acción por comanda. */
export function KitchenScreen() {
  return (
    <div data-theme="kitchen" className="flex h-full flex-col bg-surface-canvas text-ink">
      <StaffBar
        title="Cocina · Estación caliente"
        right={<span className="text-2xl font-bold text-ink tabular-nums">13:38</span>}
      />
      <div className="grid flex-1 grid-cols-5 gap-4 p-4">
        {tickets.map((t) => {
          const p = phase(t);
          const late = stripe(t) === 'late';
          return (
            <article
              key={t.id}
              className={cx(
                'flex flex-col rounded-lg border-t-8 bg-surface-raised',
                STRIPE[stripe(t)],
              )}
            >
              <header className="grid gap-1 border-b border-border-subtle p-4">
                <div className="flex items-baseline justify-between gap-2">
                  <p className="text-2xl font-bold">{t.title}</p>
                  <p
                    className={cx(
                      'text-5xl font-bold tabular-nums',
                      late && 'text-status-late-text',
                    )}
                  >
                    {t.minutes}
                    <span className="text-xl"> min</span>
                  </p>
                </div>
                <p className="text-lg text-ink-secondary">{t.channel}</p>
                {late && (
                  <LateBadge minutes={t.lateMinutes} size="lg" className="justify-self-start" />
                )}
              </header>
              <ul className="grid flex-1 content-start gap-4 p-4">
                {t.items.map((i) => (
                  <li key={i.name} className="grid gap-1">
                    <p
                      className={cx(
                        'text-2xl font-semibold',
                        i.status === 'cancelled' && 'text-ink-muted line-through',
                      )}
                    >
                      {i.qty} {i.name}
                    </p>
                    {i.note !== undefined && (
                      <p className="flex items-center gap-1 text-lg text-status-late-text">
                        <Icon name="warning" size={18} />
                        {i.note}
                      </p>
                    )}
                    {i.status === 'cancelled' ? (
                      <StatusBadge status="cancelled" size="lg" className="justify-self-start" />
                    ) : (
                      // El estado siempre se ve; si además va tarde, la condición va al lado.
                      <div className="flex flex-wrap gap-2">
                        <StatusBadge status={i.status} />
                        {i.late === true && <LateBadge />}
                      </div>
                    )}
                  </li>
                ))}
              </ul>
              <div className="p-4">
                {p === 'ready' ? (
                  <Button variant="secondary" className="w-full text-lg" icon="delivered">
                    Entregar
                  </Button>
                ) : (
                  <Button className="w-full text-lg" icon={p === 'pending' ? 'preparing' : 'ready'}>
                    {p === 'pending' ? 'Empezar' : 'Marcar listo'}
                  </Button>
                )}
              </div>
            </article>
          );
        })}
      </div>
    </div>
  );
}
