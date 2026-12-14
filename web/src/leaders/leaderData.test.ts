// Copyright 2026 Harrison Kyle Wiseman
// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0

import { describe, expect, it } from 'vitest'
import { detailLine, goalieCard, savePercentage, skaterCard, teamName } from './leaderData'

const skater = {
  id: 44, firstName: 'Ella', lastName: 'Shelton', position: 'D', teams: ['TOR', 'MIN'],
  gp: 4, g: 1, a: 1, ppp: 0, shp: 0, sog: 8, blk: 5, hit: 2, fow: 0, pim: 2, hatTricks: 0,
  fp: 32.6, fpPerGame: 8.15,
}
const goalie = {
  id: 211, firstName: 'Raygan', lastName: 'Kirk', teams: ['TOR'],
  gp: 4, gs: 3, w: 1, l: 0, otl: 2, so: 0, sv: 99, ga: 3, g: 0, a: 0, pim: 0,
  fp: 33.7, fpPerGame: 8.43,
}

describe('teamName and detailLine', () => {
  it('names known teams and falls back to the code', () => {
    expect(teamName('MTL')).toBe('Montréal Victoire')
    expect(teamName('XYZ')).toBe('XYZ')
  })
  it('lists every team after a trade', () => {
    expect(detailLine('D', ['TOR', 'MIN'])).toBe('D · TOR, MIN')
    expect(detailLine('G', ['MTL'])).toBe('G · MTL')
  })
})

describe('savePercentage', () => {
  it('is saves over shots faced', () => {
    expect(savePercentage({ sv: 99, ga: 3 })).toBeCloseTo(0.970588, 5)
  })
  it('is null with no shots faced', () => {
    expect(savePercentage({ sv: 0, ga: 0 })).toBeNull()
  })
})

describe('skaterCard', () => {
  it('shows points with two decimals and every stat', () => {
    const card = skaterCard(skater)
    expect(card.name).toBe('Ella Shelton')
    expect(card.subtitle).toBe('Defense · Toronto Sceptres, then Minnesota Frost')
    expect(card.highlights).toEqual([
      { label: 'FP', value: '32.6' },
      { label: 'FP/G', value: '8.15' },
      { label: 'GP', value: '4' },
    ])
    expect(card.stats.find((s) => s.label === 'Points')?.value).toBe('2')
    expect(card.stats.find((s) => s.label === 'Blocked shots')?.value).toBe('5')
    expect(card.stats).toHaveLength(11)
  })
})

describe('goalieCard', () => {
  it('shows the record and save percentage', () => {
    const card = goalieCard(goalie)
    expect(card.subtitle).toBe('Goalie · Toronto Sceptres')
    expect(card.stats.find((s) => s.label === 'Overtime and shootout losses')?.value).toBe('2')
    expect(card.stats.find((s) => s.label === 'Save percentage')?.value).toBe('.971')
    // No goals, assists or penalty minutes, so those rows are left out.
    expect(card.stats.map((s) => s.label)).not.toContain('Assists')
  })
  it('lists a goalie assist when there is one', () => {
    expect(goalieCard({ ...goalie, a: 1 }).stats.find((s) => s.label === 'Assists')?.value).toBe('1')
  })
})
