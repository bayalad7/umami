# @umami/config

Configuración compartida de TypeScript y ESLint (P-029, ADR-0018, ADR-0020). Todo paquete y app de TypeScript de Umami
hereda de aquí: una regla se cambia en un solo lugar y ningún paquete se queda con reglas más flojas por una copia
olvidada.

| Archivo | Qué es | Cómo se usa |
|---|---|---|
| `tsconfig.base.json` | TypeScript estricto (ES2024, módulos de Vite, `strict` y las revisiones extra) | `"extends": "@umami/config/tsconfig.base.json"` |
| `tsconfig.react.json` | La base más JSX de React | `"extends": "@umami/config/tsconfig.react.json"` |
| `eslint.js` | `umamiEslint({ dirname, react, ignores, nodeFiles })`: JavaScript recomendado, TypeScript estricto con tipos y, si `react`, las reglas de los hooks | En `eslint.config.js`: `export default umamiEslint({ dirname: import.meta.dirname, react: true })` |

Cada paquete agrega en su `tsconfig.json` solo lo suyo: `include` (qué archivos revisa) y `types` (tipos globales:
`node`, `vite/client`, los de jest-dom en pruebas). Las versiones de TypeScript y ESLint siguen en cada paquete
(`devDependencies`), porque cada uno corre sus propios `tsc` y `eslint`.
