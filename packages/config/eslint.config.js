// ESLint de este mismo paquete: revisa eslint.js con las reglas de JavaScript (aquí no hay TypeScript).
import { umamiEslint } from './eslint.js';

export default umamiEslint({ dirname: import.meta.dirname });
