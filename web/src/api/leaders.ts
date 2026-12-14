// Copyright 2026 Harrison Kyle Wiseman
// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0

// Client for GET /api/leaders: a season's fantasy points per player, worked
// out by the Go API with the standard scoring. Every field is checked
// before the page uses it (see api/http.ts).

import { all, getJson, isId, isObj, isStr, type Result } from './http'

export type ApiSkaterLeader = {
  id: number
  firstName: string
  lastName: string
  /** From her most recent game: F or D in past seasons, C/LW/RW/LD/RD now. */
  position: string
  /** Team codes in the order she played for them. */
  teams: string[]
  gp: number
  g: number
  a: number
  ppp: number
  shp: number
  sog: number
  blk: number
  hit: number
  fow: number
  pim: number
  hatTricks: number
  /** Fantasy points, up to two decimals. */
  fp: number
  fpPerGame: number
}

export type ApiGoalieLeader = {
  id: number
  firstName: string
  lastName: string
  teams: string[]
  gp: number
  gs: number
  w: number
  l: number
  /** Overtime and shootout losses. */
  otl: number
  so: number
  sv: number
  ga: number
  g: number
  a: number
  pim: number
  fp: number
  fpPerGame: number
}

export type LeadersBody = { season: number; skaters: ApiSkaterLeader[]; goalies: ApiGoalieLeader[] }

const SKATER_POSITIONS = new Set(['F', 'D', 'C', 'LW', 'RW', 'LD', 'RD'])
const SKATER_COUNTS = ['gp', 'g', 'a', 'ppp', 'shp', 'sog', 'blk', 'hit', 'fow', 'pim', 'hatTricks'] as const
const GOALIE_COUNTS = ['gp', 'gs', 'w', 'l', 'otl', 'so', 'sv', 'ga', 'g', 'a', 'pim'] as const

const isCount = (v: unknown): v is number => typeof v === 'number' && Number.isInteger(v) && v >= 0 && v < 100_000
/** A finite number with at most two decimals, as the API sends points. */
export const isPoints = (v: unknown): v is number =>
  typeof v === 'number' && Number.isFinite(v) && Math.abs(v * 100 - Math.round(v * 100)) < 1e-6
const isTeams = (v: unknown): v is string[] =>
  Array.isArray(v) && v.length > 0 && v.every((t) => isStr(t) && /^[A-Z]{2,4}$/.test(t))

function counts<K extends string>(v: Record<string, unknown>, keys: readonly K[]): Record<K, number> | null {
  const out = {} as Record<K, number>
  for (const k of keys) {
    const n = v[k]
    if (!isCount(n)) return null
    out[k] = n
  }
  return out
}

export function parseSkaterLeader(v: unknown): ApiSkaterLeader | null {
  if (!isObj(v)) return null
  const { id, firstName, lastName, position, teams, fp, fpPerGame } = v
  if (!isId(id) || !isStr(firstName) || !isStr(lastName) || lastName === '') return null
  if (!isStr(position) || !SKATER_POSITIONS.has(position) || !isTeams(teams)) return null
  if (!isPoints(fp) || !isPoints(fpPerGame)) return null
  const c = counts(v, SKATER_COUNTS)
  if (!c || c.gp === 0) return null
  return { id, firstName, lastName, position, teams, ...c, fp, fpPerGame }
}

export function parseGoalieLeader(v: unknown): ApiGoalieLeader | null {
  if (!isObj(v)) return null
  const { id, firstName, lastName, teams, fp, fpPerGame } = v
  if (!isId(id) || !isStr(firstName) || !isStr(lastName) || lastName === '' || !isTeams(teams)) return null
  if (!isPoints(fp) || !isPoints(fpPerGame)) return null
  const c = counts(v, GOALIE_COUNTS)
  if (!c || c.gp === 0 || c.gs > c.gp || c.w + c.l + c.otl > c.gp) return null
  return { id, firstName, lastName, teams, ...c, fp, fpPerGame }
}

export function parseLeaders(body: unknown): LeadersBody | null {
  if (!isObj(body) || !isId(body.season)) return null
  const skaters = all(body.skaters, parseSkaterLeader)
  const goalies = all(body.goalies, parseGoalieLeader)
  return skaters && goalies ? { season: body.season, skaters, goalies } : null
}

/** One season's fantasy leaders. */
export function fetchLeaders(season: number, signal?: AbortSignal, fetchFn: typeof fetch = fetch): Promise<Result<LeadersBody>> {
  return getJson(`/api/leaders?season=${encodeURIComponent(season)}`, parseLeaders, signal, fetchFn)
}
