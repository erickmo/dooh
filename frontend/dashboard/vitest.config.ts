import { defineConfig } from 'vitest/config'

// Tests run in node. The i18n test opts into jsdom itself (see src/i18n/coverage.test.ts).
export default defineConfig({
  test: { environment: 'node', include: ['src/**/*.test.ts'] },
})
