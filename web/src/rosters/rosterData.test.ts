// Copyright 2026 Harrison Kyle Wiseman
// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0

import { describe, expect, it } from 'vitest'
import type { ApiPlayer } from '../api/rosters'
import { ageOn, groupRoster, longDate, playerCard } from './rosterData'

const day = (y: number, m: number, d: number) => new Date(y, m - 1, d, 12)

describe('ageOn', () => {
  it('counts a birthday only once it has happened', () => {
    // Poulin, born 1991-03-28.
    expect(ageOn('1991-03-28', day(2026, 12, 13))).toBe(35)
    expect(ageOn('1991-03-28', day(2027, 3, 27))).toBe(35)
    expect(ageOn('1991-03-28', day(2027, 3, 28))).toBe(36)
  })
  it('handles a leap-day birthday', () => {
    expect(ageOn('2000-02-29', day(2026, 2, 28))).toBe(25)
    expect(ageOn('2000-02-29', day(2026, 3, 1))).toBe(26)
  })
})

describe('longDate', () => {
  it('writes the date out without shifting it a day', () => {
    expect(longDate('1991-03-28')).toBe('March 28, 1991')
    expect(longDate('2000-01-01')).toBe('January 1, 2000')
  })
})

const base: ApiPlayer = {
  id: 1, firstName: 'A', lastName: 'B', jersey: '1', position: 'C', shoots: 'L',
  catches: null, birthdate: null, heightIn: null, rookie: false,
}

describe('groupRoster', () => {
  it('groups by position, keeps order and skips empty groups', () => {
    const players: ApiPlayer[] = [
      { ...base, id: 1, jersey: '1', position: 'G', shoots: 'L', catches: 'R' },
      { ...base, id: 2, jersey: '2', position: 'LD' },
      { ...base, id: 7, jersey: '7', position: 'RW', rookie: true },
      { ...base, id: 29, jersey: '29', position: 'C' },
    ]
    const groups = groupRoster(players, day(2026, 12, 13))
    expect(groups.map((g) => g.label)).toEqual(['Forwards', 'Defense', 'Goalies'])
    expect(groups[0]!.players.map((p) => p.number)).toEqual(['7', '29'])
    expect(groups[0]!.players[0]!.tags).toEqual([{ code: 'R', meaning: 'Rookie' }])
    // A goalie's hand in the table is the catching hand.
    expect(groups[2]!.players[0]!.shoots).toBe('R')
    // An unknown catching hand stays unknown, even if the shooting hand is listed.
    const [goalies] = groupRoster([{ ...base, position: 'G', shoots: 'R', catches: null }], new Date())
    expect(goalies!.players[0]!.shoots).toBeNull()
    expect(groupRoster([{ ...base, position: 'D' }], new Date()).map((g) => g.label)).toEqual(['Defense'])
  })
})

describe('playerCard', () => {
  it('shows a goalie catching hand and missing details plainly', () => {
    const team = { code: 'MTL', name: 'Montréal Victoire', city: '', nickname: '', conference: '' }
    const card = playerCard({ ...base, firstName: 'Ann-Renée', lastName: 'Desbiens', jersey: '35', position: 'G', catches: 'L', heightIn: 70 }, team, day(2026, 12, 13))
    expect(card.subtitle).toBe('#35 · Goalie · Montréal Victoire')
    expect(card.highlights).toEqual([
      { label: 'Age', value: 'Not listed' },
      { label: 'Height', value: '5′10″' },
      { label: 'Catches', value: 'Left' },
    ])
    expect(card.stats).toContainEqual({ label: 'Born', value: 'Not listed' })
  })

  it('leaves out the number when the jersey is blank, but keeps 0 and 00', () => {
    const team = { code: 'MTL', name: 'Montréal Victoire', city: '', nickname: '', conference: '' }
    expect(playerCard({ ...base, jersey: '' }, team, new Date()).subtitle).toBe('Center · Montréal Victoire')
    expect(playerCard({ ...base, jersey: '00' }, team, new Date()).subtitle).toBe('#00 · Center · Montréal Victoire')
  })
})
