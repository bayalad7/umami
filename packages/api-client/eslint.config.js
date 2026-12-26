// ESLint de @umami/api-client: la configuración compartida de Umami (@umami/config, P-029). Los archivos generados no
// se revisan: los escribe openapi-typescript.
import { umamiEslint } from '@umami/config/eslint';

export default umamiEslint({
  dirname: import.meta.dirname,
  ignores: ['src/schema.ts', 'src/events.ts'],
});
