// ESLint de los bocetos: la configuración compartida de Umami (@umami/config, P-029) con React.
import { umamiEslint } from '@umami/config/eslint';

export default umamiEslint({ dirname: import.meta.dirname, react: true });
