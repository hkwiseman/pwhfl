// Copyright 2026 Harrison Kyle Wiseman
// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0

import { describe, expect, it } from 'vitest'
import { decimal, initials, minutes, savePct, signed } from './format'

describe('stat formats', () => {
  it('signed uses + and a true minus sign', () => {
    expect(signed(14)).toBe('+14')
    expect(signed(0)).toBe('0')
    expect(signed(-2)).toBe('−2')
  })

  it('decimal rounds to fixed places', () => {
    expect(decimal(2.856)).toBe('2.86')
    expect(decimal(2)).toBe('2.00')
    expect(decimal(1.005, 1)).toBe('1.0')
  })

  it('savePct drops the leading zero and keeps three places', () => {
    expect(savePct(0.931)).toBe('.931')
    expect(savePct(0.9)).toBe('.900')
    expect(savePct(0.92349)).toBe('.923')
    expect(savePct(1)).toBe('1.000')
  })

  it('minutes formats seconds as m:ss', () => {
    expect(minutes(1122)).toBe('18:42')
    expect(minutes(65)).toBe('1:05')
    expect(minutes(0)).toBe('0:00')
    expect(minutes(1409.6)).toBe('23:30')
  })

  it('initials takes the first letter of the first two words', () => {
    expect(initials('Maren Holt')).toBe('MH')
    expect(initials('  ava   lindqvist ')).toBe('AL')
    expect(initials('Marie-Philip Poulin Smith')).toBe('MP')
  })
})
