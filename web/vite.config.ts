// Copyright 2026 Harrison Kyle Wiseman
// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0

import { defineConfig, type Plugin } from 'vite'
import react from '@vitejs/plugin-react'

// The minifier strips comments, so this plugin adds the copyright and license
// notice to the top of every built .js and .css file after minification.
export const BUNDLE_NOTICE =
  '/*! PWHL Fantasy | Copyright 2026 Harrison Kyle Wiseman | ' +
  'PolyForm Noncommercial 1.0.0 | https://github.com/hkwiseman/pwhfl */\n'

export function bundleNotice(): Plugin {
  return {
    name: 'pwhfl-bundle-notice',
    apply: 'build',
    enforce: 'post',
    generateBundle(_options, bundle) {
      for (const file of Object.values(bundle)) {
        if (file.type === 'chunk') {
          file.code = BUNDLE_NOTICE + file.code
        } else if (file.fileName.endsWith('.css') && typeof file.source === 'string') {
          file.source = BUNDLE_NOTICE + file.source
        }
      }
    },
  }
}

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
    // as text (?raw) to check color contrast, so let that one file through.
    css: { include: [/tokens\.css/] },
  },
})
