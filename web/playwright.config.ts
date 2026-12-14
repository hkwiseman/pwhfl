// Copyright 2026 Harrison Kyle Wiseman
// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0

import { defineConfig, devices } from '@playwright/test'

// Browser tests for the built site (npm run build first). They run against
// `vite preview`, and every /api request is answered with fixed sample data
// (e2e/api.ts), so no Go server or database is needed.
//
// Each page runs four times: desktop and phone widths, in light and dark
// mode. The phone layout differs (bottom tab bar, fewer table columns), and
// dark mode has its own colors, so each combination gets its own checks.
const PORT = 4173

const desktop = { ...devices['Desktop Chrome'], viewport: { width: 1280, height: 800 } }
// Pixel 7 is a Chromium phone profile; we only install Chromium.
const phone = devices['Pixel 7']

export default defineConfig({
  testDir: './e2e',
  testMatch: '*.e2e.ts',
  forbidOnly: !!process.env.CI,
  retries: 0,
  reporter: process.env.CI ? [['list'], ['html', { open: 'never' }]] : 'list',
  // Screenshots are saved per project (desktop-light, phone-dark, ...).
  // There is no OS in the name because they're only taken in the Linux
  // Playwright container (see scripts/update-screenshots.sh).
  snapshotPathTemplate: '{testDir}/screenshots/{projectName}/{arg}{ext}',
  expect: {
    toHaveScreenshot: {
      // Freeze CSS animations and hide the text cursor.
      animations: 'disabled',
      caret: 'hide',
    },
  },
  use: {
    baseURL: `http://localhost:${PORT}`,
    trace: 'off',
    // Fixed so dates and numbers format the same everywhere.
    locale: 'en-US',
    timezoneId: 'America/Toronto',
  },
  projects: [
    { name: 'desktop-light', use: { ...desktop, colorScheme: 'light' } },
    { name: 'desktop-dark', use: { ...desktop, colorScheme: 'dark' } },
    { name: 'phone-light', use: { ...phone, colorScheme: 'light' } },
    { name: 'phone-dark', use: { ...phone, colorScheme: 'dark' } },
  ],
  webServer: {
    command: `npx vite preview --port ${PORT} --strictPort`,
    url: `http://localhost:${PORT}`,
    reuseExistingServer: !process.env.CI,
  },
})
