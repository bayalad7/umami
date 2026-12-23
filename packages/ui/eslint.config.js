// ESLint del paquete @umami/ui (ADR-0018, ADR-0020): la configuración compartida de Umami (@umami/config, P-029; sus
// comentarios explican cada parte) con React. `pnpm --filter @umami/ui lint` la usa.
import { umamiEslint } from '@umami/config/eslint';

export default umamiEslint({
  dirname: import.meta.dirname,
  react: true,
  // Los archivos del Design System se publican tal cual.
  ignores: ['design-system/**'],
  // Las configuraciones de Vite y Vitest corren en Node.
  nodeFiles: ['*.config.ts', 'preview/vite.config.ts'],
});
