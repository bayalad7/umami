// Preparación común de las pruebas (vitest.config.ts → setupFiles).

import { cleanup } from '@testing-library/react';
import { afterEach } from 'vitest';

// Agrega a `expect` las aserciones del DOM: toBeInTheDocument(), toHaveAccessibleName(), toBeDisabled()…
import '@testing-library/jest-dom/vitest';

// Después de cada prueba se desmonta lo que se pintó, para que una prueba no vea lo que dejó la anterior.
afterEach(() => {
  cleanup();
});
