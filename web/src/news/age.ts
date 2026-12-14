// Copyright 2026 Harrison Kyle Wiseman
// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0

const MONTHS = ['Jan', 'Feb', 'Mar', 'Apr', 'May', 'Jun', 'Jul', 'Aug', 'Sep', 'Oct', 'Nov', 'Dec']

/**
 * How long ago a story was published, short enough for a card:
 * "Just now", "12m ago", "5h ago", "Yesterday", "Dec 11", or "Dec 11, 2025"
 * for another year. Days are counted in the reader's own time zone.
 */
export function formatAge(published: Date, now: Date): string {
  const minutes = Math.floor((now.getTime() - published.getTime()) / 60_000)
  if (minutes < 1) return 'Just now'
  if (minutes < 60) return `${minutes}m ago`
  if (minutes < 24 * 60 && published.getDate() === now.getDate()) return `${Math.floor(minutes / 60)}h ago`
  const yesterday = new Date(now)
  yesterday.setDate(now.getDate() - 1)
  if (sameDay(published, yesterday)) return 'Yesterday'
  if (minutes < 24 * 60) return `${Math.floor(minutes / 60)}h ago`
  const day = `${MONTHS[published.getMonth()]} ${published.getDate()}`
  return published.getFullYear() === now.getFullYear() ? day : `${day}, ${published.getFullYear()}`
}

/** Full date and time for a tooltip and screen readers. */
export function formatFull(published: Date): string {
  return published.toLocaleString(undefined, { dateStyle: 'medium', timeStyle: 'short' })
}

function sameDay(a: Date, b: Date): boolean {
  return a.getFullYear() === b.getFullYear() && a.getMonth() === b.getMonth() && a.getDate() === b.getDate()
}
