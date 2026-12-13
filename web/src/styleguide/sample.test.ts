// Copyright 2026 Harrison Kyle Wiseman
// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0

import { describe, expect, it } from 'vitest'
import { contrastRatio } from '../styles/contrast'
import { chipTextColor, deltaE76 } from '../ui/teamColors'
import { GOALIES, gaa, sampleFantasyPointsPerGame, SKATERS, svPct, TEAMS } from './sample'

describe('sample data math', () => {
  it('fantasy points per game uses the placeholder weights', () => {
    const holt = SKATERS.find((p) => p.id === 'maren-holt')!
    // (2*18 + 1.5*21 + 0.5*14 + 0.1*112) / 30 = 85.7 / 30
    expect(sampleFantasyPointsPerGame(holt)).toBeCloseTo(2.8567, 4)
  })

  it('GAA is goals per 60 minutes and SV% is saves over shots', () => {
    const g = GOALIES[0]!
    expect(gaa(g)).toBeCloseTo((35 * 60) / 1082, 10)
    expect(svPct(g)).toBeCloseTo(472 / 507, 10)
  })

  it('goalie records add up to games played', () => {
    for (const g of GOALIES) expect(g.w + g.l + g.otl).toBe(g.gp)
  })

  it('has all 12 teams', () => {
    expect(Object.keys(TEAMS)).toHaveLength(12)
  })
})

describe('team chip colors', () => {
  const teams = Object.values(TEAMS)

  it('chip text passes AA (4.5:1) on every fill', () => {
    for (const team of teams) {
      expect(contrastRatio(chipTextColor(team.color), team.color), team.code).toBeGreaterThanOrEqual(4.5)
    }
  })

  it('every stripe reaches 3:1 against its fill', () => {
    for (const team of teams) {
      expect(contrastRatio(team.stripe, team.color), team.code).toBeGreaterThanOrEqual(3)
    }
  })

  it('no two fills are too close to tell apart (ΔE76 of 20 or more)', () => {
    for (const [i, a] of teams.entries()) {
      for (const b of teams.slice(i + 1)) {
        expect(deltaE76(a.color, b.color), `${a.code} vs ${b.code}`).toBeGreaterThanOrEqual(20)
      }
    }
  })
})
