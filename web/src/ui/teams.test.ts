// Copyright 2026 Harrison Kyle Wiseman
// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0

import { describe, expect, it } from 'vitest'
import { contrastRatio } from '../styles/contrast'
import { chipTextColor } from './teamColors'
import { chipTeam, TEAMS, UNKNOWN_TEAM_COLORS } from './teams'

describe('chipTeam', () => {
  it('uses the approved colors for a known code', () => {
    expect(chipTeam('MTL', 'Montréal Victoire')).toEqual(TEAMS.MTL)
  })
  it('falls back to a neutral chip that still meets the chip rules', () => {
    const t = chipTeam('NEW', 'New Team')
    expect(t).toMatchObject(UNKNOWN_TEAM_COLORS)
    expect(contrastRatio(chipTextColor(t.color), t.color)).toBeGreaterThanOrEqual(4.5)
    expect(contrastRatio(t.stripe, t.color)).toBeGreaterThanOrEqual(3)
  })
})
