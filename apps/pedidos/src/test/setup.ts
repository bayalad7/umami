// Preparación común de las pruebas (vitest.config.ts → setupFiles), igual que en apps/web.

import { cleanup, configure } from '@testing-library/react';
import { afterEach } from 'vitest';

// Agrega a `expect` las aserciones del DOM: toBeInTheDocument(), toHaveAttribute()…
import '@testing-library/jest-dom/vitest';

// Cuánto esperan `findBy…` y `waitFor` a que algo aparezca (de fábrica, 1 s): en el CI, más lento, no alcanzaba.
configure({ asyncUtilTimeout: 5_000 });

// jsdom no implementa `window.scrollTo` y lo avisa en cada navegación (el router lo usa para subir al inicio de la
// pantalla). En las pruebas no hay nada que desplazar: se reemplaza por una función que no hace nada.
window.scrollTo = () => undefined;

// Después de cada prueba se desmonta lo que se pintó, para que una prueba no vea lo que dejó la anterior.
afterEach(() => {
  cleanup();
  // El pedido se guarda en el dispositivo (1.4.4): cada prueba empieza con uno vacío.
  window.localStorage.clear();
});
