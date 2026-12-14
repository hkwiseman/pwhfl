// Copyright 2026 Harrison Kyle Wiseman
// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0

import { describe, expect, it, vi } from 'vitest'
import { fetchSchedule, fetchStandings, parseGame, parseStandings, parseStandingsRow, standingsPoints } from './schedule'

const game = {
  id: 227, start: '2026-01-10T19:00:00Z', timeTbd: false,
  home: { code: 'TOR', name: 'Toronto Sceptres' }, visitor: { code: 'MTL', name: 'Montréal Victoire' },
  homeGoals: 1, visitorGoals: 2, state: 'final', statusText: 'Final SO',
  overtime: true, shootout: true, takeover: false, venue: 'Coca-Cola Coliseum | Toronto',
}

// Montréal's 2025-26 final line: 16 RW, 3 OTW, 3 SOW, 2 OTL, 0 SOL, 6 L = 62 points.
const mtl = {
  rank: 1, team: { code: 'MTL', name: 'Montréal Victoire' }, gp: 30,
  regulationWins: 16, overtimeWins: 3, shootoutWins: 3, overtimeLosses: 2, shootoutLosses: 0, losses: 6,
  points: 62, goalsFor: 78, goalsAgainst: 41,
}

describe('parseGame', () => {
  it('accepts a real final', () => {
    expect(parseGame(game)).toEqual(game)
  })
  it('accepts a game that hasn’t started, with null goals', () => {
    expect(parseGame({ ...game, state: 'scheduled', homeGoals: null, visitorGoals: null, overtime: false, shootout: false })).not.toBeNull()
  })
  it.each([
    ['a tied final', { homeGoals: 2 }],
    ['goals before the start', { state: 'scheduled' }],
    ['no goals once started', { state: 'live', homeGoals: null }],
    ['a shootout without overtime', { overtime: false }],
    ['an unknown state', { state: 'postponed' }],
    ['a bad date', { start: 'soon' }],
    ['a team playing itself', { visitor: { code: 'TOR', name: 'Toronto Sceptres' } }],
    ['negative goals', { visitorGoals: -1 }],
  ])('rejects %s', (_, change) => {
    expect(parseGame({ ...game, ...change })).toBeNull()
  })
})

describe('parseStandingsRow', () => {
  it('accepts Montréal’s published 2025-26 line', () => {
    expect(parseStandingsRow(mtl)).toEqual(mtl)
    expect(standingsPoints(mtl)).toBe(62)
  })
  it('rejects points or games played that don’t follow from the results', () => {
    expect(parseStandingsRow({ ...mtl, points: 63 })).toBeNull()
    expect(parseStandingsRow({ ...mtl, gp: 29 })).toBeNull()
    expect(parseStandingsRow({ ...mtl, losses: -1 })).toBeNull()
  })
  it('rejects tables whose ranks skip', () => {
    expect(parseStandings({ season: 8, league: { name: 'League', rows: [{ ...mtl, rank: 2 }] }, conferences: [] })).toBeNull()
    expect(parseStandings({ season: 8, league: { name: 'League', rows: [mtl] }, conferences: [] })).not.toBeNull()
  })
})

describe('fetching', () => {
  it('asks for one team’s games when given a team', async () => {
    const fetchFn = vi.fn(() => Promise.resolve(new Response(JSON.stringify({ season: 8, games: [game] }))))
    const r = await fetchSchedule('MTL', undefined, fetchFn as unknown as typeof fetch)
    expect(fetchFn).toHaveBeenCalledWith('/api/schedule?team=MTL', expect.anything())
    expect(r.kind).toBe('ok')
  })
  it('reports a missing season as not found', async () => {
    const fetchFn = vi.fn(() => Promise.resolve(new Response('{}', { status: 404 })))
    expect((await fetchStandings(undefined, fetchFn as unknown as typeof fetch)).kind).toBe('not-found')
  })
})
