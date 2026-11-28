// Vite para la vista previa de @umami/ui (`pnpm --filter @umami/ui preview` en desarrollo; `build` la compila).
//
// Vite sirve y empaqueta la página de preview/: traduce TypeScript y JSX, y el plugin de Tailwind genera el CSS con
// las clases que usan los componentes.

import tailwindcss from '@tailwindcss/vite';
import react from '@vitejs/plugin-react';
import { resolve } from 'node:path';
import { defineConfig } from 'vite';

export default defineConfig({
  // La carpeta de la página (index.html vive aquí).
  root: import.meta.dirname,
  plugins: [react(), tailwindcss()],
  // `base: './'` hace que la página compilada funcione abierta como archivo, sin servidor.
  base: './',
  build: {
    // Navegadores mínimos del ADR-0019: los que entienden light-dark() de forma nativa.
    // Por qué: con un objetivo más viejo, el minificador de CSS (Lightning CSS) convierte light-dark() en variables
    // que se resuelven en :root, y un panel con data-theme="light" dentro de una página oscura se vería oscuro.
    // Toda app que use @umami/ui necesita este mismo `cssTarget` (ver packages/ui/README.md).
    cssTarget: ['chrome123', 'edge123', 'firefox120', 'safari17.5'],
    // Se compila dentro de dist/ del paquete, junto al código; Turbo guarda dist/** en su caché.
    outDir: resolve(import.meta.dirname, '../dist/preview'),
    emptyOutDir: true,
  },
});
