// Configuración de ESLint del paquete @umami/ui (ADR-0018, ADR-0020). `pnpm --filter @umami/ui lint` la usa.
//
// ESLint revisa el código en busca de errores y malas prácticas que el compilador no ve (por ejemplo, una promesa
// sin `await` o un hook de React dentro de un `if`). Prettier se encarga del formato; ESLint, del contenido.
//
// Cómo funciona: «configuración plana» (un arreglo). Cada objeto del arreglo aplica reglas a los archivos que
// indica `files`; los objetos de abajo pueden cambiar lo que dijeron los de arriba.

import js from '@eslint/js';
import reactHooks from 'eslint-plugin-react-hooks';
import globals from 'globals';
import tseslint from 'typescript-eslint';

export default tseslint.config(
  // Lo que no se revisa: lo compilado y los archivos del Design System (se publican tal cual).
  { ignores: ['dist/**', 'design-system/**'] },

  // Reglas recomendadas de JavaScript para todo.
  js.configs.recommended,

  // TypeScript en modo estricto CON tipos: estas reglas consultan al compilador (por eso piden `projectService`) y
  // encuentran, por ejemplo, condiciones que siempre son verdaderas o valores `any` que se cuelan.
  {
    files: ['**/*.{ts,tsx}'],
    extends: [...tseslint.configs.strictTypeChecked, ...tseslint.configs.stylisticTypeChecked],
    languageOptions: {
      parserOptions: { projectService: true, tsconfigRootDir: import.meta.dirname },
      globals: globals.browser,
    },
  },

  // Reglas de los hooks de React (useState, useEffect…): que se llamen siempre en el mismo orden y con sus
  // dependencias completas.
  {
    files: ['**/*.tsx'],
    plugins: { 'react-hooks': reactHooks },
    rules: reactHooks.configs.recommended.rules,
  },

  // Los scripts de Node (.mjs) y esta misma configuración: JavaScript de Node, sin revisión de tipos.
  {
    files: ['**/*.{js,mjs}'],
    languageOptions: { globals: globals.node },
  },

  // Las configuraciones en TypeScript (vite, vitest) corren en Node.
  {
    files: ['*.config.ts', 'preview/vite.config.ts'],
    languageOptions: { globals: globals.node },
  },
);
