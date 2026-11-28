// Vista previa de @umami/ui: todos los componentes en los tres temas, lado a lado.
//
// Cómo funciona: cada panel lleva `data-theme` (light, dark o kitchen). Los tokens cambian de valor según ese
// atributo (tokens.css), así que el MISMO componente se pinta con los colores de cada tema.

import { StrictMode, useState } from 'react';
import { createRoot } from 'react-dom/client';

import { Button, IconButton, Logo, Money, StatusBadge } from '../src';
import type { OperationStatus, ThemeName } from '../src';

import './preview.css';

const STATUSES: OperationStatus[] = [
  'pending',
  'preparing',
  'ready',
  'delivered',
  'cancelled',
  'late',
];
const PANELS: { theme: ThemeName; title: string; use: string }[] = [
  { theme: 'light', title: 'Claro', use: 'Caja y administración' },
  { theme: 'dark', title: 'Oscuro', use: 'Según el sistema' },
  { theme: 'kitchen', title: 'Cocina', use: 'Alto contraste' },
];

/**
 * Un botón que simula cobrar: al tocarlo queda «cargando» 1.5 s.
 *
 * Concepto — `useState`: un «hook» de React que guarda un valor que puede cambiar (aquí, si está cobrando). Cuando
 * cambia con `setPending`, React vuelve a pintar el componente con el valor nuevo.
 */
function PayButton() {
  const [pending, setPending] = useState(false);
  return (
    <Button
      icon="cash"
      isPending={pending}
      onPress={() => {
        setPending(true);
        setTimeout(() => {
          setPending(false);
        }, 1500);
      }}
    >
      Cobrar $1 250.00
    </Button>
  );
}

/** Un panel con todos los componentes en un tema. */
function Panel({ theme, title, use }: { theme: ThemeName; title: string; use: string }) {
  return (
    <section
      data-theme={theme}
      aria-label={`Tema ${title.toLowerCase()}`}
      className="grid content-start gap-5 rounded-xl border border-border-subtle bg-surface-canvas p-5 text-ink"
    >
      <header className="flex items-center gap-3">
        <Logo size={40} />
        <div>
          <p className="text-lg font-bold">Tema {title.toLowerCase()}</p>
          <p className="text-sm text-ink-muted">{use}</p>
        </div>
      </header>

      <div className="grid gap-2">
        <p className="text-sm font-semibold text-ink-secondary">Botones (48 px, personal)</p>
        <div className="flex flex-wrap gap-2">
          <PayButton />
          <Button variant="secondary">Dividir cuenta</Button>
          <Button variant="danger" icon="delete">
            Cancelar pedido
          </Button>
          <Button variant="ghost">Ver más</Button>
          <Button isDisabled>Enviar a cocina</Button>
          <IconButton icon="close" label="Cerrar" />
          <IconButton icon="add" label="Agregar platillo" variant="secondary" />
        </div>
        <p className="text-sm font-semibold text-ink-secondary">Botón para clientes (44 px)</p>
        <div>
          <Button size="customer">Agregar al pedido</Button>
        </div>
      </div>

      <div className="grid gap-2">
        <p className="text-sm font-semibold text-ink-secondary">Estados</p>
        <div className="flex flex-wrap gap-2">
          {STATUSES.map((s) => (
            <StatusBadge key={s} status={s} />
          ))}
        </div>
        <div className="flex flex-wrap gap-2">
          <StatusBadge status="late" size="lg" />
          <StatusBadge status="ready" size="lg" />
        </div>
      </div>

      <div className="grid gap-1 rounded-lg bg-surface-raised p-4 shadow-sm">
        <p className="text-sm text-ink-muted">Total a cobrar</p>
        <Money cents={125000} className="text-5xl font-bold" />
        <div className="grid justify-end text-right text-lg">
          <Money cents={18500} />
          <Money cents={99950} />
          <Money cents={-3500} className="text-status-cancelled-text" />
        </div>
      </div>
    </section>
  );
}

function Preview() {
  return (
    <main className="mx-auto grid max-w-[90rem] gap-6 p-6">
      <header className="grid gap-1">
        <h1 className="text-3xl font-bold">Umami UI · componentes</h1>
        <p className="text-ink-secondary">
          Vista previa de @umami/ui en los tres temas. Toca «Cobrar» para ver el estado de carga.
        </p>
      </header>
      <div className="grid gap-4 lg:grid-cols-3">
        {PANELS.map((p) => (
          <Panel key={p.theme} {...p} />
        ))}
      </div>
    </main>
  );
}

// Monta la página en <div id="root">. StrictMode revisa en desarrollo que los componentes no tengan efectos raros.
const root = document.getElementById('root');
if (root === null) throw new Error('Falta <div id="root"> en preview/index.html');
createRoot(root).render(
  <StrictMode>
    <Preview />
  </StrictMode>,
);
