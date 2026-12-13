// Copyright 2026 Harrison Kyle Wiseman
// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0

import { useSyncExternalStore } from 'react'
import { currentTheme, setTheme, subscribe } from './theme'

/**
 * Switches between light and dark mode. The button is named for what it
 * will do ("Switch to dark mode"), which is clearer to screen reader users
 * than a pressed/not-pressed state.
 */
export function ThemeToggle() {
  const theme = useSyncExternalStore(subscribe, currentTheme)
  const next = theme === 'dark' ? 'light' : 'dark'

  return (
    <button type="button" className="theme-toggle" onClick={() => setTheme(next)}>
      {next === 'dark' ? <MoonIcon /> : <SunIcon />}
      <span className="theme-toggle__label">Switch to {next} mode</span>
    </button>
  )
}

function MoonIcon() {
  return (
    <svg width="16" height="16" viewBox="0 0 24 24" aria-hidden="true" focusable="false">
      <path fill="currentColor" d="M21 12.8A9 9 0 1 1 11.2 3a7 7 0 0 0 9.8 9.8z" />
    </svg>
  )
}

function SunIcon() {
  return (
    <svg width="16" height="16" viewBox="0 0 24 24" aria-hidden="true" focusable="false">
      <circle cx="12" cy="12" r="5" fill="currentColor" />
      <path
        stroke="currentColor"
        strokeWidth="2"
        d="M12 1v3M12 20v3M1 12h3M20 12h3M4.2 4.2l2.1 2.1M17.7 17.7l2.1 2.1M4.2 19.8l2.1-2.1M17.7 6.3l2.1-2.1"
      />
    </svg>
  )
}
