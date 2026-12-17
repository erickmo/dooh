import react from '@vitejs/plugin-react'
import { defineConfig } from 'vite'
import { fileURLToPath } from 'node:url'

// The Go server serves this build at the dashboard address (the root path). The build writes straight into the server's web folder.
export default defineConfig({
  base: '/',
  plugins: [react()],
  server: {
    proxy: {
      // trailing slash: so the page /api-access and the page /stations are not sent to the server
      '/api/': 'http://localhost:8080',
      '/station/': 'http://localhost:8080',
    },
  },
  build: {
    outDir: fileURLToPath(new URL('../../backend/api/web/admin', import.meta.url)),
    emptyOutDir: true,
  },
})
