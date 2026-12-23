// ESLint de @umami/domain: la configuración compartida de Umami (@umami/config, P-029). Sin React.
import { umamiEslint } from '@umami/config/eslint';

export default umamiEslint({ dirname: import.meta.dirname });
