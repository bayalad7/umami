// Configuración de Vitest, el ejecutor de pruebas (ADR-0020). `pnpm --filter @umami/ui test` la usa.

import { defineConfig } from 'vitest/config';

export default defineConfig({
  test: {
    // jsdom simula un navegador dentro de Node: hay `document`, eventos y estilos, sin abrir una ventana.
    environment: 'jsdom',
    // Antes de cada archivo de pruebas se carga este: agrega aserciones como `toBeInTheDocument()`.
    setupFiles: ['./src/test/setup.ts'],
    // Qué archivos son pruebas.
    include: ['src/**/*.test.{ts,tsx}'],
  },
});
