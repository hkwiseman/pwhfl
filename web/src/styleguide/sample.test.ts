import { describe, expect, it } from 'vitest'
import { contrastRatio } from '../styles/contrast'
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

  it('has all 12 teams, each with white text readable on its chip', () => {
    expect(Object.keys(TEAMS)).toHaveLength(12)
    for (const team of Object.values(TEAMS)) {
      expect(contrastRatio('#ffffff', team.color)).toBeGreaterThanOrEqual(4.5)
    }
  })
})
