// Copyright 2026 Harrison Kyle Wiseman
// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0

import { describe, expect, it } from 'vitest'
import { formatAge } from './age'

// Local times, so the test passes in any time zone.
const now = new Date(2026, 11, 13, 15, 30)
const at = (y: number, m: number, d: number, h: number, min = 0) => new Date(y, m, d, h, min)

describe('formatAge', () => {
  it.each([
    [at(2026, 11, 13, 15, 30), 'Just now'],
    [at(2026, 11, 13, 15, 29), '1m ago'],
    [at(2026, 11, 13, 14, 31), '59m ago'],
    [at(2026, 11, 13, 14, 30), '1h ago'],
    [at(2026, 11, 13, 0, 5), '15h ago'],
    [at(2026, 11, 12, 23, 50), 'Yesterday'],
    [at(2026, 11, 12, 1, 0), 'Yesterday'],
    [at(2026, 11, 11, 20, 0), 'Dec 11'],
    [at(2026, 0, 2, 9, 0), 'Jan 2'],
    [at(2025, 11, 30, 9, 0), 'Dec 30, 2025'],
  ])('%s → %s', (published, want) => {
    expect(formatAge(published, now)).toBe(want)
  })

  it('treats a time slightly in the future as just now', () => {
    expect(formatAge(at(2026, 11, 13, 15, 32), now)).toBe('Just now')
  })
})
