// Copyright 2026 Harrison Kyle Wiseman
// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0

import { expect, type Page } from '@playwright/test'

/**
 * Every page (and page state) the browser tests visit. When you add a page
 * to the site, add it here so it gets accessibility checks in light and
 * dark mode at phone and desktop widths.
 *
 * `ready` waits until the page has finished loading its data, so the checks
 * see the real content and not a loading message.
 */
export type PageCase = {
  name: string
  path: string
  ready: (page: Page) => Promise<void>
  /**
   * Screenshot just the window instead of the whole page. For states with
   * a fixed overlay, like an open dialog, which covers the window only.
   */
  viewportOnly?: boolean
}

const heading = (page: Page, name: string | RegExp) => expect(page.getByRole('heading', { level: 1, name })).toBeVisible()

async function teamRosterReady(page: Page) {
  await heading(page, /Montréal Victoire/)
  await expect(page.getByRole('table')).toBeVisible()
  await expect(page.getByRole('region', { name: 'Coaches and staff' })).toBeVisible()
  // The team switcher comes from a separate request, so wait for it too.
  await expect(page.getByRole('navigation', { name: 'Teams', exact: true })).toBeVisible()
}

export const PAGES: PageCase[] = [
  {
    name: 'home',
    path: '/',
    ready: async (page) => {
      await heading(page, 'Welcome')
      await expect(page.getByText('Database', { exact: true })).toBeVisible()
    },
  },
  {
    name: 'rosters',
    path: '/rosters',
    ready: async (page) => {
      await expect(page.getByRole('region', { name: 'Eastern Conference' })).toBeVisible()
      await expect(page.getByRole('region', { name: 'Western Conference' })).toBeVisible()
    },
  },
  {
    name: 'team roster',
    path: '/rosters/MTL',
    ready: (page) => teamRosterReady(page),
  },
  {
    name: 'player card',
    path: '/rosters/MTL',
    ready: async (page) => {
      await teamRosterReady(page)
      await page.getByRole('button', { name: 'Marie-Philip Poulin' }).click()
      await expect(page.getByRole('dialog')).toBeVisible()
    },
    viewportOnly: true,
  },
  {
    name: 'skater leaders',
    path: '/leaders',
    ready: async (page) => {
      await heading(page, 'Fantasy leaders')
      await expect(page.getByRole('button', { name: 'Marie-Philip Poulin' })).toBeVisible()
    },
  },
  {
    name: 'goalie leaders',
    path: '/leaders/goalies',
    ready: async (page) => {
      await heading(page, 'Fantasy leaders')
      await expect(page.getByRole('button', { name: 'Ann-Renée Desbiens' })).toBeVisible()
    },
  },
  {
    name: 'news',
    path: '/news',
    ready: async (page) => {
      await heading(page, 'News')
      await expect(page.getByRole('article', { name: /Victoire edge Sceptres/ })).toBeVisible()
    },
  },
  {
    name: 'news videos',
    path: '/news/videos',
    ready: async (page) => {
      await heading(page, 'News')
      await expect(page.getByRole('button', { name: /Play video: Postgame press conference/ })).toBeVisible()
      // Wait for both thumbnails so the screenshot never catches one half-loaded.
      for (const img of await page.locator('.video__thumb').all()) {
        await expect(img).toHaveJSProperty('complete', true)
      }
    },
  },
  {
    name: 'style guide',
    path: '/style-guide',
    ready: (page) => heading(page, /style guide/i),
  },
]
