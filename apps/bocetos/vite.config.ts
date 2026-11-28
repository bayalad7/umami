// Vite de los bocetos: `pnpm --filter @umami/bocetos dev` (desarrollo) y `build` (dist/, para publicar como artifact).

import tailwindcss from '@tailwindcss/vite';
import react from '@vitejs/plugin-react';
import { defineConfig } from 'vite';

export default defineConfig({
  plugins: [react(), tailwindcss()],
  // Rutas relativas: la página compilada funciona abierta desde cualquier carpeta (y como artifact).
  base: './',
  build: {
    // Obligatorio en toda app que use @umami/ui (ADR-0020): navegadores con light-dark() nativo.
    cssTarget: ['chrome123', 'edge123', 'firefox120', 'safari17.5'],
  },
});
