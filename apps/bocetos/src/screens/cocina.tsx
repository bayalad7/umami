// Pantalla de COCINA (pantalla horizontal de 1920 × 1080, tema de alto contraste, leída a un metro o más).

import { Button, Icon, StatusBadge, cx } from '@umami/ui';

import { tickets } from '../data';
import type { Ticket } from '../data';
import { StaffBar } from './mesero';

/** El color de la franja de una comanda: el estado más urgente de sus platillos. */
function urgency(t: Ticket): 'late' | 'preparing' | 'pending' | 'ready' {
  const s = t.items.map((i) => i.status);
  if (s.includes('late')) return 'late';
  if (s.includes('preparing')) return 'preparing';
  if (s.includes('pending')) return 'pending';
  return 'ready';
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
          const u = urgency(t);
          return (
            <article
              key={t.id}
              className={cx('flex flex-col rounded-lg border-t-8 bg-surface-raised', STRIPE[u])}
            >
              <header className="grid gap-1 border-b border-border-subtle p-4">
                <div className="flex items-baseline justify-between gap-2">
                  <p className="text-2xl font-bold">{t.title}</p>
                  <p
                    className={cx(
                      'text-5xl font-bold tabular-nums',
                      u === 'late' && 'text-status-late-text',
                    )}
                  >
                    {t.minutes}
                    <span className="text-xl"> min</span>
                  </p>
                </div>
                <p className="text-lg text-ink-secondary">{t.channel}</p>
                {u === 'late' && (
                  <StatusBadge status="late" size="lg" className="justify-self-start" />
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
                      i.status !== 'late' && (
                        <StatusBadge status={i.status} className="justify-self-start" />
                      )
                    )}
                  </li>
                ))}
              </ul>
              <div className="p-4">
                {u === 'ready' ? (
                  <Button variant="secondary" className="w-full text-lg" icon="delivered">
                    Entregar
                  </Button>
                ) : (
                  <Button className="w-full text-lg" icon={u === 'pending' ? 'preparing' : 'ready'}>
                    {u === 'pending' ? 'Empezar' : 'Marcar listo'}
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
