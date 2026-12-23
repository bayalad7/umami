// Configuración compartida de ESLint de todo Umami (P-029, ADR-0018, ADR-0020). Cada paquete la usa en su
// eslint.config.js:
//
//   import { umamiEslint } from '@umami/config/eslint';
//   export default umamiEslint({ dirname: import.meta.dirname, react: true, ignores: ['dist/**'] });
//
// ESLint revisa el código en busca de errores y malas prácticas que el compilador no ve (por ejemplo, una promesa sin
// `await` o un hook de React dentro de un `if`). Prettier se encarga del formato; ESLint, del contenido.
//
// Cómo funciona: «configuración plana» (un arreglo). Cada objeto del arreglo aplica reglas a los archivos que indica
// `files`; los objetos de abajo pueden cambiar lo que dijeron los de arriba. Esta función arma el arreglo con lo que es
// igual para todos y deja que cada paquete diga solo lo suyo.
//
// Por qué una función y no un arreglo fijo: la revisión con tipos necesita saber dónde está el tsconfig.json de CADA
// paquete (`tsconfigRootDir`), y no todos usan React.

import js from '@eslint/js';
import reactHooks from 'eslint-plugin-react-hooks';
import globals from 'globals';
import tseslint from 'typescript-eslint';

/**
 * Arma la configuración de ESLint de un paquete.
 *
 * @param {object} options
 * @param {string} options.dirname La carpeta del paquete (`import.meta.dirname` en su eslint.config.js): ahí busca la
 *   revisión con tipos su tsconfig.json.
 * @param {boolean} [options.react] Si el paquete usa React: agrega las reglas de los hooks a los archivos .tsx.
 * @param {string[]} [options.ignores] Lo que no se revisa (lo compilado, lo generado…).
 * @param {string[]} [options.nodeFiles] Archivos TypeScript que corren en Node (configuraciones de Vite y Vitest).
 * @returns {import('typescript-eslint').ConfigArray} El arreglo de configuración.
 */
export function umamiEslint({ dirname, react = false, ignores = [], nodeFiles = ['*.config.ts'] }) {
  return tseslint.config(
    // Lo que no se revisa.
    { ignores: ['dist/**', ...ignores] },

    // Reglas recomendadas de JavaScript para todo.
    js.configs.recommended,

    // TypeScript en modo estricto CON tipos: estas reglas consultan al compilador (por eso piden `projectService`) y
    // encuentran, por ejemplo, condiciones que siempre son verdaderas o valores `any` que se cuelan.
    {
      files: ['**/*.{ts,tsx}'],
      extends: [...tseslint.configs.strictTypeChecked, ...tseslint.configs.stylisticTypeChecked],
      languageOptions: {
        parserOptions: { projectService: true, tsconfigRootDir: dirname },
        globals: globals.browser,
      },
    },

    // Reglas de los hooks de React (useState, useEffect…): que se llamen siempre en el mismo orden y con sus
    // dependencias completas.
    ...(react
      ? [
          {
            files: ['**/*.tsx'],
            plugins: { 'react-hooks': reactHooks },
            rules: reactHooks.configs.recommended.rules,
          },
        ]
      : []),

    // Los scripts de Node (.js, .mjs) y la configuración de ESLint misma: JavaScript de Node, sin revisión de tipos.
    {
      files: ['**/*.{js,mjs}'],
      languageOptions: { globals: globals.node },
    },

    // Las configuraciones en TypeScript (Vite, Vitest) corren en Node.
    {
      files: nodeFiles,
      languageOptions: { globals: globals.node },
    },
  );
}
