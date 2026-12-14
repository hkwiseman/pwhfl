// Copyright 2026 Harrison Kyle Wiseman
// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0

import AxeBuilder from '@axe-core/playwright'
import { expect, test } from '@playwright/test'
import { mockApi } from './api'
import { PAGES } from './pages'

// axe rule sets for WCAG 2.0, 2.1 and 2.2, levels A and AA (our target).
const WCAG_AA = ['wcag2a', 'wcag2aa', 'wcag21a', 'wcag21aa', 'wcag22a', 'wcag22aa']

// The page background in each mode (--color-page in tokens.css). Checking it
// proves the test really ran in the mode it claims, so a dark-mode run can't
// silently check the light colors.
const PAGE_BACKGROUND = { light: 'rgb(244, 245, 250)', dark: 'rgb(14, 17, 48)' }

test.beforeEach(async ({ page }) => {
  await mockApi(page)
})

for (const { name, path, ready } of PAGES) {
  test(`${name} has no accessibility violations`, async ({ page }, testInfo) => {
    const errors: string[] = []
    page.on('pageerror', (err) => errors.push(err.message))

    await page.goto(path)
    await ready(page)

    const mode = testInfo.project.use.colorScheme === 'dark' ? 'dark' : 'light'
    await expect(page.locator('body')).toHaveCSS('background-color', PAGE_BACKGROUND[mode])

    const results = await new AxeBuilder({ page }).withTags(WCAG_AA).analyze()
    // Print a readable list on failure: rule, what's wrong, and where.
    const violations = results.violations.map((v) => ({
      rule: v.id,
      impact: v.impact,
      help: v.help,
      where: v.nodes.map((n) => n.target.join(' ')),
    }))
    expect(violations).toEqual([])
    expect(errors).toEqual([])
  })
}
