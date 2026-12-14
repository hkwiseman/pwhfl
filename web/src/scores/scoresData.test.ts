// Copyright 2026 Harrison Kyle Wiseman
// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0

import { describe, expect, it } from 'vitest'
import type { ApiGame, ApiStandingsRow } from '../api/schedule'
import {
  dayLabel,
  defaultMonth,
  gameDay,
  gameSummary,
  groupByDay,
  monthLabel,
  seasonMonths,
  startLabel,
  statusLabel,
  tableRow,
  venueLabel,
  winner,
} from './scoresData'

const ET = 'America/Toronto'
const PT = 'America/Los_Angeles'

function game(over: Partial<ApiGame>): ApiGame {
  return {
    id: 1,
    start: '2026-12-12T19:00:00Z',
    timeTbd: false,
    home: { code: 'MTL', name: 'Montréal Victoire' },
    visitor: { code: 'SJ', name: 'San Jose Sea Lions' },
    homeGoals: null,
    visitorGoals: null,
    state: 'scheduled',
    statusText: '2:00 pm EST',
    overtime: false,
    shootout: false,
    takeover: false,
    venue: 'Place Bell | Laval',
    ...over,
  }
}

// Real start times from the saved 2026-27 schedule (game 379: 2 pm
// Eastern; game 381: 9 pm Eastern; game 509: date set, time TBD).
const g379 = game({ id: 379 })
const g381 = game({ id: 381, start: '2026-12-13T02:00:00Z', home: { code: 'VAN', name: 'Vancouver Goldeneyes' }, visitor: { code: 'VGS', name: 'Vegas Vanguards' } })
const g509 = game({ id: 509, start: '2027-03-24T04:00:00Z', timeTbd: true, statusText: 'TBD' })

describe('game days and times', () => {
  it('reads start times in the viewer’s time zone', () => {
    expect(startLabel(g379, ET, 'en-US')).toBe('2:00 PM EST')
    expect(startLabel(g379, PT, 'en-US')).toBe('11:00 AM PST')
    expect(startLabel(g381, PT, 'en-US')).toBe('6:00 PM PST')
  })

  it('puts a late Eastern game on the viewer’s own date', () => {
    expect(gameDay(g381, ET)).toBe('2026-12-12')
    expect(gameDay(g381, PT)).toBe('2026-12-12')
    expect(gameDay(g381, 'UTC')).toBe('2026-12-13')
  })

  it('keeps a game with no time on its Eastern date everywhere', () => {
    expect(gameDay(g509, PT)).toBe('2027-03-24')
    expect(gameDay(g509, 'Pacific/Honolulu')).toBe('2027-03-24')
    expect(startLabel(g509, PT)).toBe('Time TBD')
  })

  it('groups by day in order, earliest game first', () => {
    const later = game({ id: 2, start: '2026-12-12T23:00:00Z' })
    const days = groupByDay([g509, later, g381, g379], ET)
    expect(days.map((d) => d.day)).toEqual(['2026-12-12', '2027-03-24'])
    expect(days[0]!.games.map((g) => g.id)).toEqual([379, 2, 381])
  })

  it('labels days and months without shifting the date', () => {
    expect(dayLabel('2026-12-12', 'en-US')).toBe('Saturday, December 12')
    expect(monthLabel('2027-01', false, 'en-US')).toBe('Jan')
    expect(monthLabel('2027-01', true, 'en-US')).toBe('January 2027')
  })
})

describe('which month to show', () => {
  const months = seasonMonths([g379, g381, g509, game({ id: 3, start: '2027-01-05T00:00:00Z' })], ET)
  it('lists months with games', () => {
    expect(months).toEqual(['2026-12', '2027-01', '2027-03'])
  })
  it('shows this month during the season', () => {
    expect(defaultMonth(months, '2027-01-20')).toBe('2027-01')
  })
  it('skips ahead over a break', () => {
    expect(defaultMonth(months, '2027-02-10')).toBe('2027-03')
  })
  it('shows the first month before the season and the last after it', () => {
    expect(defaultMonth(months, '2026-10-01')).toBe('2026-12')
    expect(defaultMonth(months, '2027-06-01')).toBe('2027-03')
    expect(defaultMonth([], '2027-06-01')).toBeUndefined()
  })
})

describe('results', () => {
  const final = game({ state: 'final', homeGoals: 1, visitorGoals: 2, overtime: true, shootout: true, statusText: 'Final SO' })
  it('labels how a game ended', () => {
    expect(statusLabel(final, ET)).toBe('Final/SO')
    expect(statusLabel({ ...final, shootout: false }, ET)).toBe('Final/OT')
    expect(statusLabel({ ...final, shootout: false, overtime: false }, ET)).toBe('Final')
    expect(statusLabel(game({ state: 'live', homeGoals: 0, visitorGoals: 0, statusText: '2nd' }), ET)).toBe('Live · 2nd')
    expect(statusLabel(g379, ET, 'en-US')).toBe('2:00 PM EST')
  })

  it('reads a game out in one sentence', () => {
    expect(gameSummary(final, ET)).toBe('San Jose Sea Lions 2, Montréal Victoire 1, final, after a shootout.')
    expect(gameSummary(g379, ET, 'en-US')).toBe('San Jose Sea Lions at Montréal Victoire, 2:00 PM EST.')
  })

  it('knows the winner only once a game is final', () => {
    expect(winner(final)).toBe('visitor')
    expect(winner(g379)).toBeNull()
    expect(winner(game({ state: 'live', homeGoals: 3, visitorGoals: 0 }))).toBeNull()
  })

  it('tidies the venue', () => {
    expect(venueLabel('Capital One Arena | Washington')).toBe('Capital One Arena, Washington')
    expect(venueLabel('')).toBe('')
  })
})

describe('standings columns', () => {
  it('folds shootouts into OTW and OTL like the league’s table', () => {
    // Boston's 2025-26 final line.
    const bos: ApiStandingsRow = {
      rank: 2, team: { code: 'BOS', name: 'Boston Fleet' }, gp: 30,
      regulationWins: 16, overtimeWins: 2, shootoutWins: 3, overtimeLosses: 2, shootoutLosses: 2, losses: 5,
      points: 62, goalsFor: 74, goalsAgainst: 45,
    }
    expect(tableRow(bos)).toEqual({
      rank: 2, code: 'BOS', name: 'Boston Fleet', gp: 30, w: 16, otw: 5, otl: 4, l: 5, pts: 62, gf: 74, ga: 45, diff: 29,
    })
  })
})
