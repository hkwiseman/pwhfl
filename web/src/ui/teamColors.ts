// Copyright 2026 Harrison Kyle Wiseman
// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0

import { contrastRatio } from '../styles/contrast'

/** Chip text colors: white, or the dark page navy. */
export const CHIP_TEXT_LIGHT = '#ffffff'
export const CHIP_TEXT_DARK = '#0e1130'

/** Whichever chip text color has more contrast with the fill. */
export function chipTextColor(fill: string): string {
  return contrastRatio(CHIP_TEXT_LIGHT, fill) >= contrastRatio(CHIP_TEXT_DARK, fill)
    ? CHIP_TEXT_LIGHT
    : CHIP_TEXT_DARK
}

/**
 * CIE76 color difference (ΔE*ab) between two #rrggbb colors, using sRGB
 * with a D65 white point. Around 2 is barely noticeable; we want team
 * fills well apart so chips can be told apart at a glance.
 */
export function deltaE76(a: string, b: string): number {
  const [l1, a1, b1] = toLab(a)
  const [l2, a2, b2] = toLab(b)
  return Math.hypot(l1 - l2, a1 - a2, b1 - b2)
}

function toLab(hex: string): [number, number, number] {
  const match = /^#([0-9a-f]{2})([0-9a-f]{2})([0-9a-f]{2})$/i.exec(hex)
  if (!match) throw new Error(`expected a #rrggbb color, got "${hex}"`)
  const [r, g, b] = match.slice(1).map((part) => {
    const c = parseInt(part, 16) / 255
    return c <= 0.04045 ? c / 12.92 : ((c + 0.055) / 1.055) ** 2.4
  }) as [number, number, number]
  const x = (0.4124 * r + 0.3576 * g + 0.1805 * b) / 0.95047
  const y = 0.2126 * r + 0.7152 * g + 0.0722 * b
  const z = (0.0193 * r + 0.1192 * g + 0.9505 * b) / 1.08883
  const f = (t: number) => (t > 216 / 24389 ? Math.cbrt(t) : (24389 / 27 * t + 16) / 116)
  return [116 * f(y) - 16, 500 * (f(x) - f(y)), 200 * (f(y) - f(z))]
}
