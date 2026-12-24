// ESLint de apps/web: la configuración compartida de Umami (@umami/config, P-029) con React, más dos ajustes propios.
import { umamiEslint } from '@umami/config/eslint';
import globals from 'globals';

export default [
  ...umamiEslint({ dirname: import.meta.dirname, react: true }),
  // `public/sw.js` es el service worker: corre en el navegador, aparte de la página, con sus propios globales (`self`,
  // `clients`…), no en Node.
  { files: ['public/sw.js'], languageOptions: { globals: globals.serviceworker } },
  // TanStack Router detiene una guarda «lanzando» una redirección (`throw redirect(…)`) o un «no encontrado»
  // (`throw notFound()`), que no son objetos `Error`. Se permiten esos dos tipos y solo esos; cualquier otro `throw`
  // tiene que seguir lanzando un `Error`.
  {
    files: ['**/*.{ts,tsx}'],
    rules: {
      '@typescript-eslint/only-throw-error': [
        'error',
        {
          allow: [
            {
              from: 'package',
              package: '@tanstack/router-core',
              name: ['Redirect', 'NotFoundError'],
            },
          ],
        },
      ],
    },
  },
];
