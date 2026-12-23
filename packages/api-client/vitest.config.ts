// Vitest de @umami/api-client: las pruebas corren en Node (el cliente usa fetch, que Node 26 trae).
import { defineConfig } from 'vitest/config';

export default defineConfig({
  test: { environment: 'node', include: ['src/**/*.test.ts'] },
});
