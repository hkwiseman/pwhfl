// Copyright 2026 Harrison Kyle Wiseman
// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0

import { describe, expect, it } from 'vitest'
import { chipTextColor, CHIP_TEXT_DARK, CHIP_TEXT_LIGHT, deltaE76 } from './teamColors'

describe('deltaE76', () => {
  it('is 100 between black and white and 0 for the same color', () => {
    expect(deltaE76('#000000', '#ffffff')).toBeCloseTo(100, 1)
    expect(deltaE76('#4f2d8f', '#4F2D8F')).toBe(0)
  })

  it('matches the published Lab value for sRGB red', () => {
    // sRGB #ff0000 is L*53.24 a*80.09 b*67.20; distance from black is its Lab length.
    expect(deltaE76('#ff0000', '#000000')).toBeCloseTo(Math.hypot(53.24, 80.09, 67.2), 0)
  })

  it('rejects anything that is not #rrggbb', () => {
    expect(() => deltaE76('red', '#000000')).toThrow()
  })
})

describe('chipTextColor', () => {
  it('picks white on dark fills and navy on light fills', () => {
    expect(chipTextColor('#0a2041')).toBe(CHIP_TEXT_LIGHT)
    expect(chipTextColor('#fcd00b')).toBe(CHIP_TEXT_DARK)
  })
})
