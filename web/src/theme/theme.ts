// Copyright 2026 Harrison Kyle Wiseman
// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0

/**
 * Light and dark mode.
 *
 * By default the site follows the device setting (prefers-color-scheme).
 * When someone uses the toggle, we save their choice and set
 * data-theme="light" or "dark" on <html>; tokens.css reads that attribute.
 *
 * public/theme-init.js applies a saved choice before the page first paints,
 * so a dark-mode user never sees a white flash. Keep the storage key and
 * attribute here in step with that file.
 */
export type Theme = 'light' | 'dark'

export const STORAGE_KEY = 'pwhfl-theme'
const DARK_QUERY = '(prefers-color-scheme: dark)'

/** The mode the person picked with the toggle, or null if they never did. */
export function savedTheme(): Theme | null {
  try {
    const value = localStorage.getItem(STORAGE_KEY)
    return value === 'light' || value === 'dark' ? value : null
  } catch {
    // Storage can throw in private browsing or when cookies are blocked.
    return null
  }
}

function deviceTheme(): Theme {
  return window.matchMedia(DARK_QUERY).matches ? 'dark' : 'light'
}

/**
 * The mode this page is showing. A pinned mode lives on <html> (set by
 * theme-init.js from storage, or by setTheme), so we read it from there
 * rather than from storage: a save can fail, and another tab can change
 * storage without changing this page. Without a pin, the device setting.
 */
export function currentTheme(): Theme {
  const pinned = document.documentElement.dataset.theme
  return pinned === 'light' || pinned === 'dark' ? pinned : deviceTheme()
}

/** Pin a mode, remember it, and tell subscribers. */
export function setTheme(theme: Theme): void {
  document.documentElement.dataset.theme = theme
  try {
    localStorage.setItem(STORAGE_KEY, theme)
  } catch {
    // Not saved, but the page still switches for this visit.
  }
  listeners.forEach((notify) => notify())
}

const listeners = new Set<() => void>()

/**
 * Calls `notify` whenever the showing mode may have changed: after setTheme,
 * or when the device setting flips (for people who haven't picked a mode).
 * Returns an unsubscribe function. Shaped for React's useSyncExternalStore.
 */
export function subscribe(notify: () => void): () => void {
  const media = window.matchMedia(DARK_QUERY)
  listeners.add(notify)
  media.addEventListener('change', notify)
  return () => {
    listeners.delete(notify)
    media.removeEventListener('change', notify)
  }
}
