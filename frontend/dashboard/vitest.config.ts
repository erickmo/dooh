import { defineConfig } from 'vitest/config'

// Tests run in node. A test that needs the page opts into jsdom itself (see src/i18n/coverage.test.ts, src/kit/Dialog.test.tsx).
export default defineConfig({
  esbuild: { jsx: 'automatic' },
  test: { environment: 'node', include: ['src/**/*.test.{ts,tsx}'] },
})
