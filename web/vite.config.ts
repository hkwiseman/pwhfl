// Copyright 2026 Harrison Kyle Wiseman
// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0

import { defineConfig } from 'vite'
import react from '@vitejs/plugin-react'
import { bundleNotice } from './build/bundleNotice.ts'

// In development the browser talks only to Vite, and Vite forwards /api
// requests to the Go server. That keeps the frontend code using relative
// URLs (fetch('/api/health')), which is also how it works in production
// behind a reverse proxy, and avoids needing CORS.
const apiTarget = process.env.API_PROXY_TARGET ?? 'http://localhost:8080'

export default defineConfig({
  plugins: [react(), bundleNotice()],
  server: {
    // Only reachable from this machine by default. The container passes
    // --host so Docker can publish the port (still bound to 127.0.0.1 in
    // compose.yaml).
    host: process.env.VITE_HOST ?? 'localhost',
    port: 5173,
    strictPort: true,
    proxy: {
      '/api': { target: apiTarget, changeOrigin: true },
    },
  },
  test: {
    environment: 'jsdom',
    setupFiles: ['./src/test-setup.ts'],
    restoreMocks: true,
    // Tests normally see CSS files as empty. tokens.test.ts reads tokens.css
    // as text (?raw) to check color contrast, and Wordmark.test.tsx reads
    // layout.css to check the logo's Reduce Motion rules, so let those through.
    css: { include: [/tokens\.css/, /layout\.css/] },
  },
})
