// Copyright 2026 Harrison Kyle Wiseman
// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0

import { describe, expect, it, vi } from 'vitest'
import { foxProfile, kirkProfile } from '../players/testProfiles'
import { fetchPlayer, parseGoalieGame, parsePlayerProfile, parseSkaterGame } from './players'

const clone = <T,>(v: T): T => structuredClone(v)
const foxGame = foxProfile.skater.games[0]!
const kirkGame = kirkProfile.goalie.games[0]!

describe('parsePlayerProfile', () => {
  it('accepts real skater and goalie responses unchanged', () => {
    expect(parsePlayerProfile(foxProfile)).toEqual(foxProfile)
    expect(parsePlayerProfile(kirkProfile)).toEqual(kirkProfile)
  })

  it('accepts a player with no games or roster spot', () => {
    const body = { player: { ...foxProfile.player, roster: null }, seasons: [], season: null, skater: null, goalie: null }
    expect(parsePlayerProfile(body)).toEqual(body)
  })

  it('accepts a season she has no games in', () => {
    const body = { ...foxProfile, seasons: [8], season: 5, skater: null }
    expect(parsePlayerProfile(body)?.skater).toBeNull()
  })

  it.each([
    ['no player', (b: Record<string, unknown>) => delete b.player],
    ['missing skater key', (b: Record<string, unknown>) => delete b.skater],
    ['games without a season', (b: Record<string, unknown>) => (b.season = null)],
    ['bad season list', (b: Record<string, unknown>) => (b.seasons = ['8'])],
    ['totals that disagree with the game count', (b: { skater: { games: unknown[] } }) => b.skater.games.pop()],
    ['an empty game list', (b: { skater: { games: unknown[] } }) => (b.skater.games = [])],
    ['height out of range', (b: { player: { heightIn: number } }) => (b.player.heightIn = 12)],
    ['bad birthdate', (b: { player: { birthdate: string } }) => (b.player.birthdate = '2000-02-30')],
    ['bad roster team', (b: { player: { roster: { teamCode: string } } }) => (b.player.roster.teamCode = 'min')],
  ])('rejects %s', (_, change) => {
    const body = clone(foxProfile)
    change(body as never)
    expect(parsePlayerProfile(body)).toBeNull()
  })
})

describe('parseSkaterGame', () => {
  it.each([
    ['a result that disagrees with the score', { result: 'W' }],
    ['a tied score', { teamGoals: 2, opponentGoals: 2 }],
    ['a shootout without overtime', { shootout: true, overtime: false }],
    ['playing herself', { opponent: 'MIN' }],
    ['a local time', { startAt: '2025-11-21T19:00:00-05:00' }],
    ['a goalie position', { position: 'G' }],
    ['three-decimal points', { fp: 4.625 }],
    ['negative shots', { sog: -1 }],
  ])('rejects %s', (_, change) => {
    expect(parseSkaterGame({ ...foxGame, ...change })).toBeNull()
  })
})

describe('parseGoalieGame', () => {
  it('accepts a relief game with no decision', () => {
    const relief = kirkProfile.goalie.games.find((g) => !g.started)
    expect(relief?.decision).toBe('')
    expect(parseGoalieGame(relief)).toEqual(relief)
  })
  it.each([
    ['saves and goals that miss shots', { sv: 1 }],
    ['a shutout with goals against', { so: true }],
    ['an unknown decision', { decision: 'T' }],
  ])('rejects %s', (_, change) => {
    expect(parseGoalieGame({ ...kirkGame, ...change })).toBeNull()
  })
})

describe('fetchPlayer', () => {
  it('asks for the newest season by default, or the one given', async () => {
    const fetchFn = vi.fn(() => Promise.resolve(new Response(JSON.stringify(foxProfile))))
    expect((await fetchPlayer(21, 0, undefined, fetchFn)).kind).toBe('ok')
    expect(fetchFn).toHaveBeenLastCalledWith('/api/players/21', expect.anything())
    await fetchPlayer(21, 5, undefined, fetchFn)
    expect(fetchFn).toHaveBeenLastCalledWith('/api/players/21?season=5', expect.anything())
  })
  it('reports an unknown player', async () => {
    const fetchFn = vi.fn(() => Promise.resolve(new Response('{"error":"no player with that id"}', { status: 404 })))
    expect((await fetchPlayer(9, 0, undefined, fetchFn)).kind).toBe('not-found')
  })
})
