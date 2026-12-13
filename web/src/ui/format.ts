// Copyright 2026 Harrison Kyle Wiseman
// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0

/**
 * Number formats used in stat tables. Kept in one place so every table
 * shows the same stat the same way, and so the formats are unit-tested.
 */

const MINUS = '−' // a true minus sign, the same width as "+"

/** Plus/minus and other signed counts: +14, 0, −2. */
export function signed(n: number): string {
  if (n > 0) return `+${n}`
  if (n < 0) return `${MINUS}${Math.abs(n)}`
  return '0'
}

/** Fixed decimals, e.g. fantasy points per game: 2.86. */
export function decimal(n: number, places = 2): string {
  return n.toFixed(places)
}

/** Save percentage the hockey way, without the leading zero: .931. */
export function savePct(fraction: number): string {
  if (fraction >= 1) return '1.000'
  return fraction.toFixed(3).replace(/^0/, '')
}

/** Seconds as minutes:seconds, e.g. time on ice per game: 18:42. */
export function minutes(totalSeconds: number): string {
  const whole = Math.round(totalSeconds)
  const m = Math.floor(whole / 60)
  const s = whole % 60
  return `${m}:${String(s).padStart(2, '0')}`
}

/** "Maren Holt" -> "MH". Used for avatar placeholders. */
export function initials(name: string): string {
  return name
    .split(/\s+/)
    .filter(Boolean)
    .map((part) => part[0]!.toUpperCase())
    .slice(0, 2)
    .join('')
}
