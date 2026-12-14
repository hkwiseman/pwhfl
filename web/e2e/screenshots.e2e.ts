// Copyright 2026 Harrison Kyle Wiseman
// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0

import { expect, test } from '@playwright/test'
import { mockApi } from './api'
import { PAGES } from './pages'

// Compares a full-page screenshot of every page with the saved one in
// e2e/screenshots/<project>/. Any visible change fails the test, and the
// Playwright report (uploaded by CI) shows the old image, the new one and
// a diff.
//
// Fonts render a little differently on each OS, so screenshots are only
// taken inside the pinned Playwright container that CI uses. To accept an
// intended change, run scripts/update-screenshots.sh and commit the images.

// Roster ages are worked out from today's date, so pin the clock. Noon in
// mid-season, in the league's eastern time zone (set in the config).
const FROZEN_NOW = new Date('2026-01-15T17:00:00Z')

// The header logo animates on load. With Reduce Motion it shows its
// finished state straight away, which is what we want to compare.
test.use({ reducedMotion: 'reduce' })

test.beforeEach(async ({ page }) => {
  await page.clock.setFixedTime(FROZEN_NOW)
  await mockApi(page)
})

for (const { name, path, ready, viewportOnly } of PAGES) {
  test(`${name} looks the same`, async ({ page }) => {
    await page.goto(path)
    await ready(page)
    // Wait for Rink Sans, so text never shows in a fallback font.
    await page.evaluate(() => document.fonts.ready)
    if (!viewportOnly) {
      // Grow the window to fit the whole page rather than using fullPage.
      // fullPage leaves fixed elements (the phone tab bar) where they sit
      // in the original window, drawn over the middle of the content.
      const height = await page.evaluate(() => document.documentElement.scrollHeight)
      const width = page.viewportSize()?.width ?? 0
      await page.setViewportSize({ width, height })
    }
    await expect(page).toHaveScreenshot(`${name.replaceAll(' ', '-')}.png`)
  })
}
