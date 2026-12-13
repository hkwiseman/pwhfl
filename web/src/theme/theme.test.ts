// Copyright 2026 Harrison Kyle Wiseman
// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0

import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { currentTheme, savedTheme, setTheme, STORAGE_KEY, subscribe } from './theme'

/** jsdom has no matchMedia; fake one whose dark-mode answer we control. */
function fakeDevice(prefersDark: boolean) {
  const listeners = new Set<() => void>()
  const media = {
    matches: prefersDark,
    addEventListener: (_: string, fn: () => void) => listeners.add(fn),
    removeEventListener: (_: string, fn: () => void) => listeners.delete(fn),
  }
  vi.stubGlobal('matchMedia', () => media)
  return {
    flip(dark: boolean) {
      media.matches = dark
      listeners.forEach((fn) => fn())
    },
  }
}

beforeEach(() => {
  localStorage.clear()
  delete document.documentElement.dataset.theme
})

afterEach(() => {
  vi.unstubAllGlobals()
  vi.restoreAllMocks()
})

describe('theme', () => {
  it('follows the device when nothing is saved', () => {
    fakeDevice(true)
    expect(savedTheme()).toBeNull()
    expect(currentTheme()).toBe('dark')
  })

  it('ignores junk in storage', () => {
    fakeDevice(false)
    localStorage.setItem(STORAGE_KEY, 'purple')
    expect(savedTheme()).toBeNull()
    expect(currentTheme()).toBe('light')
  })

  it('setTheme pins the mode on <html> and remembers it over the device setting', () => {
    fakeDevice(true)
    setTheme('light')
    expect(document.documentElement.dataset.theme).toBe('light')
    expect(localStorage.getItem(STORAGE_KEY)).toBe('light')
    expect(currentTheme()).toBe('light')
  })

  it('still switches when storage is unavailable', () => {
    fakeDevice(false)
    vi.spyOn(Storage.prototype, 'setItem').mockImplementation(() => {
      throw new Error('blocked')
    })
    setTheme('dark')
    expect(document.documentElement.dataset.theme).toBe('dark')
    // The page reports the mode it shows, so the next toggle goes back to light.
    expect(currentTheme()).toBe('dark')
    setTheme('light')
    expect(currentTheme()).toBe('light')
    expect(document.documentElement.dataset.theme).toBe('light')
  })

  it("reports this page's mode even if another tab saved a different one", () => {
    fakeDevice(false)
    setTheme('dark')
    localStorage.setItem(STORAGE_KEY, 'light')
    expect(currentTheme()).toBe('dark')
  })

  it('notifies subscribers on setTheme and on device changes, until unsubscribed', () => {
    const device = fakeDevice(false)
    const notify = vi.fn()
    const unsubscribe = subscribe(notify)

    setTheme('dark')
    device.flip(true)
    expect(notify).toHaveBeenCalledTimes(2)

    unsubscribe()
    setTheme('light')
    device.flip(false)
    expect(notify).toHaveBeenCalledTimes(2)
  })
})
