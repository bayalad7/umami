// ESLint de apps/pedidos: la configuración compartida de Umami (@umami/config) con React.
import { umamiEslint } from '@umami/config/eslint';

export default [
  ...umamiEslint({ dirname: import.meta.dirname, react: true }),
  // TanStack Router detiene un `loader` «lanzando» un «no encontrado» (`throw notFound()`), que no es un objeto
  // `Error`. Se permite ese tipo y solo ese; cualquier otro `throw` tiene que seguir lanzando un `Error`.
  {
    files: ['**/*.{ts,tsx}'],
    rules: {
      '@typescript-eslint/only-throw-error': [
        'error',
        { allow: [{ from: 'package', package: '@tanstack/router-core', name: ['NotFoundError'] }] },
      ],
    },
  },
];
