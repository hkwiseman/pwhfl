// Copyright 2026 Harrison Kyle Wiseman
// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0

// Client for GET /api/schedule and GET /api/standings. Every response is
// checked field by field before a page uses it (see http.ts).

import { all, getJson, isId, isObj, isStr, type Result } from './http'

export type ApiTeamRef = { code: string; name: string }

export type GameState = 'scheduled' | 'live' | 'final'

export type ApiGame = {
  id: number
  /** Start time as an ISO string in UTC. When timeTbd is true only the date (Eastern) is meaningful. */
  start: string
  timeTbd: boolean
  home: ApiTeamRef
  visitor: ApiTeamRef
  /** null until the game starts. */
  homeGoals: number | null
  visitorGoals: number | null
  state: GameState
  /** The feed's own label: "Final OT", "7:00 pm EST". */
  statusText: string
  overtime: boolean
  shootout: boolean
  /** A Takeover Tour game, played away from the home team's arena. */
  takeover: boolean
  venue: string
}

export type ScheduleBody = { season: number; games: ApiGame[] }

export type ApiStandingsRow = {
  rank: number
  team: ApiTeamRef
  gp: number
  regulationWins: number
  overtimeWins: number
  shootoutWins: number
  overtimeLosses: number
  shootoutLosses: number
  losses: number
  points: number
  goalsFor: number
  goalsAgainst: number
}

export type ApiTable = { name: string; rows: ApiStandingsRow[] }

export type StandingsBody = { season: number; league: ApiTable; conferences: ApiTable[] }

const STATES = new Set<string>(['scheduled', 'live', 'final'])
const isCount = (v: unknown): v is number => typeof v === 'number' && Number.isInteger(v) && v >= 0
const isBool = (v: unknown): v is boolean => typeof v === 'boolean'
const isGoals = (v: unknown): v is number | null => v === null || isCount(v)

export function parseTeamRef(v: unknown): ApiTeamRef | null {
  if (!isObj(v)) return null
  const { code, name } = v
  if (!isStr(code) || !/^[A-Z]{2,4}$/.test(code) || !isStr(name) || name === '') return null
  return { code, name }
}

export function parseGame(v: unknown): ApiGame | null {
  if (!isObj(v)) return null
  const { id, start, timeTbd, homeGoals, visitorGoals, state, statusText, overtime, shootout, takeover, venue } = v
  const home = parseTeamRef(v.home)
  const visitor = parseTeamRef(v.visitor)
  if (!isId(id) || !home || !visitor || home.code === visitor.code) return null
  if (!isStr(start) || Number.isNaN(Date.parse(start)) || !isBool(timeTbd)) return null
  if (!isStr(state) || !STATES.has(state) || !isStr(statusText) || !isStr(venue)) return null
  if (!isBool(overtime) || !isBool(shootout) || !isBool(takeover) || (shootout && !overtime)) return null
  if (!isGoals(homeGoals) || !isGoals(visitorGoals)) return null
  // Scores exist exactly when the game has started.
  const started = state !== 'scheduled'
  if (started !== (homeGoals !== null) || started !== (visitorGoals !== null)) return null
  if (state === 'final' && homeGoals === visitorGoals) return null
  return {
    id, start, timeTbd, home, visitor, homeGoals, visitorGoals,
    state: state as GameState, statusText, overtime, shootout, takeover, venue,
  }
}

export function parseStandingsRow(v: unknown): ApiStandingsRow | null {
  if (!isObj(v)) return null
  const team = parseTeamRef(v.team)
  const { rank, gp, regulationWins, overtimeWins, shootoutWins, overtimeLosses, shootoutLosses, losses, points, goalsFor, goalsAgainst } = v
  if (!team || !isId(rank)) return null
  const counts = [gp, regulationWins, overtimeWins, shootoutWins, overtimeLosses, shootoutLosses, losses, points, goalsFor, goalsAgainst]
  if (!counts.every(isCount)) return null
  const row = {
    rank, team, gp, regulationWins, overtimeWins, shootoutWins, overtimeLosses, shootoutLosses, losses, points, goalsFor, goalsAgainst,
  } as ApiStandingsRow
  // Every game is exactly one result, and points follow from the results.
  const results = row.regulationWins + row.overtimeWins + row.shootoutWins + row.overtimeLosses + row.shootoutLosses + row.losses
  if (results !== row.gp || row.points !== standingsPoints(row)) return null
  return row
}

/** League points: 3 per regulation win, 2 per OT or shootout win, 1 per OT or shootout loss. */
export function standingsPoints(r: Pick<ApiStandingsRow, 'regulationWins' | 'overtimeWins' | 'shootoutWins' | 'overtimeLosses' | 'shootoutLosses'>): number {
  return 3 * r.regulationWins + 2 * (r.overtimeWins + r.shootoutWins) + r.overtimeLosses + r.shootoutLosses
}

function parseTable(v: unknown): ApiTable | null {
  if (!isObj(v) || !isStr(v.name)) return null
  const rows = all(v.rows, parseStandingsRow)
  if (!rows || rows.some((r, i) => r.rank !== i + 1)) return null
  return { name: v.name, rows }
}

export function parseSchedule(body: unknown): ScheduleBody | null {
  if (!isObj(body) || !isId(body.season)) return null
  const games = all(body.games, parseGame)
  return games ? { season: body.season, games } : null
}

export function parseStandings(body: unknown): StandingsBody | null {
  if (!isObj(body) || !isId(body.season)) return null
  const league = parseTable(body.league)
  const conferences = all(body.conferences, parseTable)
  if (!league || !conferences) return null
  return { season: body.season, league, conferences }
}

/** The newest imported season's schedule, optionally for one team. */
export function fetchSchedule(team?: string, signal?: AbortSignal, fetchFn: typeof fetch = fetch): Promise<Result<ScheduleBody>> {
  const url = team ? `/api/schedule?team=${encodeURIComponent(team)}` : '/api/schedule'
  return getJson(url, parseSchedule, signal, fetchFn)
}

/** The newest imported season's standings. */
export function fetchStandings(signal?: AbortSignal, fetchFn: typeof fetch = fetch): Promise<Result<StandingsBody>> {
  return getJson('/api/standings', parseStandings, signal, fetchFn)
}
