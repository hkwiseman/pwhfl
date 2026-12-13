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
    ready: async (page) => {
      await heading(page, /Montréal Victoire/)
      await expect(page.getByRole('table')).toBeVisible()
      await expect(page.getByRole('region', { name: 'Coaches and staff' })).toBeVisible()
    },
  },
  {
    name: 'player card',
    path: '/rosters/MTL',
    ready: async (page) => {
      await page.getByRole('button', { name: 'Marie-Philip Poulin' }).click()
      await expect(page.getByRole('dialog')).toBeVisible()
    },
    viewportOnly: true,
  },
  {
    name: 'style guide',
    path: '/style-guide',
    ready: (page) => heading(page, /style guide/i),
  },
]
