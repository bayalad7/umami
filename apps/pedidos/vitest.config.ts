// Configuración de Vitest, el ejecutor de pruebas (ADR-0020). `pnpm --filter @umami/pedidos test` la usa.
//
// Por qué un archivo aparte de vite.config.ts: aquel lee el certificado HTTPS de desarrollo y arma el proxy, que las
// pruebas no necesitan (y en el CI no existe el certificado). Si hay vitest.config.ts, Vitest usa este y no aquel.

import react from '@vitejs/plugin-react';
import { defineConfig } from 'vitest/config';

export default defineConfig({
  plugins: [react()],
  test: {
    // jsdom simula un navegador dentro de Node: hay `document`, eventos e historial, sin abrir una ventana.
    environment: 'jsdom',
    // Antes de cada archivo de pruebas: las aserciones del DOM y la limpieza entre pruebas.
    setupFiles: ['./src/test/setup.ts'],
    include: ['src/**/*.test.{ts,tsx}'],
    // Las pruebas no cargan CSS: no hace falta para revisar qué se pinta y hace todo más lento.
    css: false,
    // De fábrica son 5 s. Las que recorren una pantalla completa tardan menos de 1 s en una computadora de trabajo, pero
    // varias veces más en las máquinas del CI, que corren todos los paquetes a la vez. Una prueba rota falla igual.
    testTimeout: 30_000,
  },
});
