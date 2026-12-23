// ESLint de @umami/api-client: la configuración compartida de Umami (@umami/config, P-029). El archivo generado no se
// revisa: lo escribe openapi-typescript.
import { umamiEslint } from '@umami/config/eslint';

export default umamiEslint({ dirname: import.meta.dirname, ignores: ['src/schema.d.ts'] });
