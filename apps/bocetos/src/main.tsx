// main.tsx — la página de los bocetos.
//
// Dos modos, según la dirección:
// - sin `#`: la GALERÍA, con cada pantalla escalada dentro de su dispositivo y sus notas al lado;
// - con `#id` (por ejemplo `#cocina-comandas`): UNA pantalla a su tamaño real, sin nada más. Se usa para las capturas
//   de docs/src/ux/bocetos/.

import { Logo } from '@umami/ui';
import { StrictMode, useEffect, useState } from 'react';
import { createRoot } from 'react-dom/client';

import { screens } from './screens';
import type { ScreenSpec } from './screens';

import './styles.css';

/**
 * Lee el `#id` de la dirección y se actualiza cuando cambia.
 *
 * Concepto — `useEffect`: corre código DESPUÉS de pintar, para conectarse con algo de fuera de React (aquí, el evento
 * `hashchange` del navegador). La función que regresa se llama al desmontar y quita el oyente.
 */
function useHash(): string {
  const [hash, setHash] = useState(() => window.location.hash.slice(1));
  useEffect(() => {
    const onChange = () => {
      setHash(window.location.hash.slice(1));
    };
    window.addEventListener('hashchange', onChange);
    return () => {
      window.removeEventListener('hashchange', onChange);
    };
  }, []);
  return hash;
}

/** Una pantalla dentro de su dispositivo, escalada para caber en `maxWidth` píxeles. */
function Frame({ spec, maxWidth }: { spec: ScreenSpec; maxWidth: number }) {
  const scale = Math.min(1, maxWidth / spec.device.width);
  return (
    <div
      className="overflow-hidden rounded-xl border border-border-strong bg-surface-canvas shadow-md"
      style={{ width: spec.device.width * scale, height: spec.device.height * scale }}
    >
      {/* `zoom` escala la pantalla completa (texto incluido) sin cambiar su diseño. */}
      <div
        style={{ width: spec.device.width, height: spec.device.height, zoom: scale }}
        className="overflow-hidden"
      >
        <spec.Screen />
      </div>
    </div>
  );
}

function Gallery() {
  return (
    <main className="mx-auto grid max-w-[90rem] gap-10 p-6">
      <header className="flex items-center gap-4">
        <Logo size={48} />
        <div>
          <h1 className="text-3xl font-bold">Bocetos por rol</h1>
          <p className="text-ink-secondary">
            Once pantallas clave de Umami con los componentes reales de @umami/ui y datos de
            ejemplo. Sin lógica: nada funciona al tocarlo. Cada una dice su tamaño objetivo, qué se
            ve a un metro y su única acción principal.
          </p>
        </div>
      </header>
      {screens.map((s) => (
        <section
          key={s.id}
          className="grid gap-4 border-t border-border-subtle pt-6 lg:grid-cols-[minmax(0,1fr)_22rem]"
        >
          <Frame spec={s} maxWidth={s.device.width > 1100 ? 960 : 600} />
          <div className="grid content-start gap-3">
            <p className="text-sm font-semibold tracking-wide text-ink-muted uppercase">{s.role}</p>
            <h2 className="text-2xl font-bold">{s.title}</h2>
            <dl className="grid gap-3">
              <div>
                <dt className="text-sm font-semibold text-ink-secondary">Tamaño objetivo</dt>
                <dd className="m-0 tabular-nums">
                  {s.device.name} · {s.device.width} × {s.device.height}
                </dd>
              </div>
              <div>
                <dt className="text-sm font-semibold text-ink-secondary">A un metro se ve</dt>
                <dd className="m-0">{s.atAGlance}</dd>
              </div>
              <div>
                <dt className="text-sm font-semibold text-ink-secondary">Acción principal</dt>
                <dd className="m-0">{s.primaryAction}</dd>
              </div>
            </dl>
            <a className="font-semibold text-accent-text" href={`#${s.id}`}>
              Ver a tamaño real
            </a>
          </div>
        </section>
      ))}
    </main>
  );
}

function App() {
  const hash = useHash();
  const one = screens.find((s) => s.id === hash);
  // Toda la página va en tema claro: `data-theme` cambia los tokens, y `text-ink` vuelve a fijar el color del texto
  // (el color se hereda YA calculado desde <body>, que sigue el tema del sistema).
  if (one === undefined)
    return (
      <div data-theme="light" className="min-h-screen bg-surface-sunken text-ink">
        <Gallery />
      </div>
    );
  return (
    <div
      data-theme="light"
      style={{ width: one.device.width, height: one.device.height }}
      className="overflow-hidden text-ink"
    >
      <one.Screen />
    </div>
  );
}

const root = document.getElementById('root');
if (root === null) throw new Error('Falta <div id="root"> en index.html');
createRoot(root).render(
  <StrictMode>
    <App />
  </StrictMode>,
);
