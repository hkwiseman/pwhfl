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
// Sign-in (Ory Kratos) works the same way: the browser calls /auth/..., and
// Vite forwards it to Kratos with the /auth prefix removed. Keeping Kratos
// on the site's own origin makes its cookies first-party. Only the public
// API (4433) is ever forwarded, never the admin API.
const kratosTarget = process.env.KRATOS_PROXY_TARGET ?? 'http://localhost:4433'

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
      // A regex key, so /authors (say) isn't sent to Kratos.
      '^/auth(/|$)': {
        target: kratosTarget,
        rewrite: (path) => path.replace(/^\/auth/, ''),
      },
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
