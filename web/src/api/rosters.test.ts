// Copyright 2026 Harrison Kyle Wiseman
// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0

import { describe, expect, it, vi } from 'vitest'
import { fetchRoster, isIsoDate, parsePlayer, parseRoster, parseTeams } from './rosters'

// Copied from the Go API's response for Montréal (see the rosters package
// tests), so both sides agree on the shape.
const poulin = {
  id: 31,
  firstName: 'Marie-Philip',
  lastName: 'Poulin',
  jersey: '29',
  position: 'C',
  shoots: 'L',
  catches: null,
  birthdate: '1991-03-28',
  heightIn: 67,
  rookie: false,
}
const mtl = { code: 'MTL', name: 'Montréal Victoire', city: 'Montréal', nickname: 'Victoire', conference: 'Eastern Conference' }
const roster = { season: 11, team: mtl, players: [poulin], staff: [{ id: 500, firstName: 'Kori', lastName: 'Cheverie', role: 'Head Coach' }] }

describe('parsePlayer', () => {
  it('accepts a real player unchanged', () => {
    expect(parsePlayer(poulin)).toEqual(poulin)
  })
  it('accepts nulls for details the feed may lack', () => {
    expect(parsePlayer({ ...poulin, shoots: null, birthdate: null, heightIn: null })).not.toBeNull()
  })
  it.each([
    ['jersey as a number', { jersey: 29 }],
    ['unknown position', { position: 'W' }],
    ['shoots in lower case', { shoots: 'l' }],
    ['impossible date', { birthdate: '1991-02-30' }],
    ['height as text', { heightIn: '5\'7"' }],
    ['height out of range', { heightIn: 7 }],
    ['missing id', { id: undefined }],
    ['rookie as text', { rookie: 'false' }],
  ])('rejects %s', (_, change) => {
    expect(parsePlayer({ ...poulin, ...change })).toBeNull()
  })
})

describe('isIsoDate', () => {
  it('checks the calendar', () => {
    expect(isIsoDate('2000-02-29')).toBe(true)
    expect(isIsoDate('1999-02-29')).toBe(false)
    expect(isIsoDate('1991-3-28')).toBe(false)
  })
})

describe('parseRoster and parseTeams', () => {
  it('accept the API shape', () => {
    expect(parseRoster(roster)).toEqual(roster)
    expect(parseTeams({ season: 11, teams: [mtl] })).toEqual({ season: 11, teams: [mtl] })
  })
  it('reject the whole body if one player is bad', () => {
    expect(parseRoster({ ...roster, players: [poulin, { ...poulin, id: 0 }] })).toBeNull()
  })
  it('reject a lower-case team code', () => {
    expect(parseTeams({ season: 11, teams: [{ ...mtl, code: 'mtl' }] })).toBeNull()
  })
})

describe('fetchRoster', () => {
  const respond = (status: number, body: unknown) =>
    vi.fn<typeof fetch>().mockResolvedValue(new Response(JSON.stringify(body), { status }))

  it('returns the parsed roster', async () => {
    const fetchFn = respond(200, roster)
    await expect(fetchRoster('MTL', undefined, fetchFn)).resolves.toEqual({ kind: 'ok', data: roster })
    expect(fetchFn.mock.calls[0]![0]).toBe('/api/teams/MTL/roster')
  })
  it('reports an unknown team', async () => {
    await expect(fetchRoster('XYZ', undefined, respond(404, { error: 'no such team' }))).resolves.toEqual({ kind: 'not-found' })
  })
  it('reports a server error as unreachable', async () => {
    await expect(fetchRoster('MTL', undefined, respond(500, { error: 'x' }))).resolves.toEqual({ kind: 'unreachable' })
  })
  it('reports a malformed body as invalid', async () => {
    await expect(fetchRoster('MTL', undefined, respond(200, { season: 11 }))).resolves.toEqual({ kind: 'invalid' })
  })
  it('escapes the code in the URL', async () => {
    const fetchFn = respond(404, {})
    await fetchRoster('a/b', undefined, fetchFn)
    expect(fetchFn.mock.calls[0]![0]).toBe('/api/teams/a%2Fb/roster')
  })
})
