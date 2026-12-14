// Copyright 2026 Harrison Kyle Wiseman
// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0

import { describe, expect, it, vi } from 'vitest'
import { fetchLeaders, isPoints, parseGoalieLeader, parseLeaders, parseSkaterLeader } from './leaders'

// Shaped like the Go API's response (see leaders/handler_test.go). FP and
// FP/G are Pannek's and Desbiens's real 2025-26 values; the other counts
// are made up for the test.
const pannek = {
  id: 23, firstName: 'Kelly', lastName: 'Pannek', position: 'C', teams: ['MIN'],
  gp: 30, g: 16, a: 17, ppp: 6, shp: 1, sog: 90, blk: 12, hit: 20, fow: 250, pim: 8, hatTricks: 1,
  fp: 397.6, fpPerGame: 13.25,
}
const desbiens = {
  id: 28, firstName: 'Ann-Renée', lastName: 'Desbiens', teams: ['MTL'],
  gp: 25, gs: 25, w: 19, l: 4, otl: 2, so: 7, sv: 600, ga: 28, g: 0, a: 1, pim: 0,
  fp: 273.6, fpPerGame: 10.94,
}

describe('isPoints', () => {
  it.each([0, 12, -3.8, 397.6, 13.25, 0.05])('accepts %s', (v) => expect(isPoints(v)).toBe(true))
  it.each([1.234, Number.NaN, Infinity, '12', null])('rejects %s', (v) => expect(isPoints(v)).toBe(false))
})

describe('parseSkaterLeader', () => {
  it('accepts a real row unchanged', () => {
    expect(parseSkaterLeader(pannek)).toEqual(pannek)
  })
  it('accepts a traded player with two teams', () => {
    expect(parseSkaterLeader({ ...pannek, teams: ['TOR', 'MIN'] })?.teams).toEqual(['TOR', 'MIN'])
  })
  it('accepts negative fantasy points', () => {
    expect(parseSkaterLeader({ ...pannek, fp: -1.5, fpPerGame: -0.05 })).not.toBeNull()
  })
  it.each([
    ['goalie position', { position: 'G' }],
    ['no teams', { teams: [] }],
    ['lower-case team', { teams: ['min'] }],
    ['negative goals', { g: -1 }],
    ['goals as text', { g: '16' }],
    ['zero games', { gp: 0 }],
    ['points with three decimals', { fp: 397.612 }],
    ['missing hat tricks', { hatTricks: undefined }],
  ])('rejects %s', (_, change) => {
    expect(parseSkaterLeader({ ...pannek, ...change })).toBeNull()
  })
})

describe('parseGoalieLeader', () => {
  it('accepts a real row unchanged', () => {
    expect(parseGoalieLeader(desbiens)).toEqual(desbiens)
  })
  it.each([
    ['more starts than games', { gs: 26 }],
    ['more decisions than games', { w: 20 }],
    ['missing saves', { sv: undefined }],
    ['fp as text', { fp: '273.6' }],
  ])('rejects %s', (_, change) => {
    expect(parseGoalieLeader({ ...desbiens, ...change })).toBeNull()
  })
})

describe('parseLeaders', () => {
  it('accepts a whole body', () => {
    expect(parseLeaders({ season: 8, skaters: [pannek], goalies: [desbiens] })).toEqual({
      season: 8, skaters: [pannek], goalies: [desbiens],
    })
  })
  it('rejects the body if any row is bad', () => {
    expect(parseLeaders({ season: 8, skaters: [pannek, { ...pannek, id: 0 }], goalies: [] })).toBeNull()
    expect(parseLeaders({ season: 8, skaters: [pannek] })).toBeNull()
    expect(parseLeaders({ skaters: [], goalies: [] })).toBeNull()
  })
})

describe('fetchLeaders', () => {
  it('asks for the season and parses the body', async () => {
    const fetchFn = vi.fn(() => Promise.resolve(new Response(JSON.stringify({ season: 8, skaters: [pannek], goalies: [] }))))
    const result = await fetchLeaders(8, undefined, fetchFn as unknown as typeof fetch)
    expect(fetchFn).toHaveBeenCalledWith('/api/leaders?season=8', expect.anything())
    expect(result).toEqual({ kind: 'ok', data: { season: 8, skaters: [pannek], goalies: [] } })
  })
  it('reports a season with no games as not found', async () => {
    const fetchFn = () => Promise.resolve(new Response('{"error":"no games"}', { status: 404 }))
    expect(await fetchLeaders(3, undefined, fetchFn as typeof fetch)).toEqual({ kind: 'not-found' })
  })
  it('reports a changed API as invalid', async () => {
    const fetchFn = () => Promise.resolve(new Response(JSON.stringify({ season: 8, skaters: [{ ...pannek, fp: 'lots' }], goalies: [] })))
    expect(await fetchLeaders(8, undefined, fetchFn as typeof fetch)).toEqual({ kind: 'invalid' })
  })
})
