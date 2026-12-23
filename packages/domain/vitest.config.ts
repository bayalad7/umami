// Vitest de @umami/domain: las pruebas corren en Node y leen los casos de contracts/examples/pricing/.
import { defineConfig } from 'vitest/config';

export default defineConfig({
  test: { environment: 'node', include: ['src/**/*.test.ts'] },
});
