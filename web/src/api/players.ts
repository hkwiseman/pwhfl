// Copyright 2026 Harrison Kyle Wiseman
// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0

// Client for GET /api/players/{id}: one player's details, season fantasy
// totals and game log, worked out by the Go API with the standard scoring.
// Every field is checked before the page uses it (see api/http.ts).

import { all, getJson, isId, isObj, isStr, type Obj, type Result } from './http'
import { isPoints, parseGoalieLeader, parseSkaterLeader, type ApiGoalieLeader, type ApiSkaterLeader } from './leaders'
import { isIsoDate } from './rosters'

export type ApiRosterSpot = {
  /** The newest season she was on a roster, which can be newer than her games. */
  season: number
  teamCode: string
  teamName: string
  jersey: string
  position: string
  rookie: boolean
}

export type ApiProfilePlayer = {
  id: number
  firstName: string
  lastName: string
  shoots: 'L' | 'R' | null
  catches: 'L' | 'R' | null
  /** YYYY-MM-DD */
  birthdate: string | null
  heightIn: number | null
  roster: ApiRosterSpot | null
}

/** How one game went for her team. */
export type ApiGame = {
  gameId: number
  /** Scheduled start, RFC 3339 in UTC. */
  startAt: string
  team: string
  opponent: string
  home: boolean
  result: 'W' | 'L'
  teamGoals: number
  opponentGoals: number
  /** True for shootouts too. */
  overtime: boolean
  shootout: boolean
}

export type ApiSkaterGame = ApiGame & {
  position: string
  g: number
  a: number
  ppp: number
  shp: number
  sog: number
  blk: number
  hit: number
  fow: number
  pim: number
  fp: number
}

export type ApiGoalieGame = ApiGame & {
  started: boolean
  /** W, L, OTL, SOL, or "" when the other goalie got the decision. */
  decision: '' | 'W' | 'L' | 'OTL' | 'SOL'
  seconds: number
  sa: number
  sv: number
  ga: number
  so: boolean
  g: number
  a: number
  pim: number
  fp: number
}

export type PlayerBody = {
  player: ApiProfilePlayer
  /** Seasons she has games in, newest first. */
  seasons: number[]
  /** The season of `skater` and `goalie`; null when she has no games. */
  season: number | null
  skater: { totals: ApiSkaterLeader; games: ApiSkaterGame[] } | null
  goalie: { totals: ApiGoalieLeader; games: ApiGoalieGame[] } | null
}

const POSITIONS = new Set(['F', 'D', 'C', 'LW', 'RW', 'LD', 'RD', 'G'])
const DECISIONS = new Set(['', 'W', 'L', 'OTL', 'SOL'])
const isHand = (v: unknown): v is 'L' | 'R' | null => v === 'L' || v === 'R' || v === null
const isBool = (v: unknown): v is boolean => typeof v === 'boolean'
const isCount = (v: unknown): v is number => typeof v === 'number' && Number.isInteger(v) && v >= 0 && v < 100_000
const isCode = (v: unknown): v is string => isStr(v) && /^[A-Z]{2,4}$/.test(v)
const isInstant = (v: unknown): v is string => isStr(v) && /^\d{4}-\d{2}-\d{2}T\d{2}:\d{2}:\d{2}Z$/.test(v) && !Number.isNaN(Date.parse(v))

function counts<K extends string>(v: Obj, keys: readonly K[]): Record<K, number> | null {
  const out = {} as Record<K, number>
  for (const k of keys) {
    const n = v[k]
    if (!isCount(n)) return null
    out[k] = n
  }
  return out
}

function parseRoster(v: unknown): ApiRosterSpot | null {
  if (!isObj(v)) return null
  const { season, teamCode, teamName, jersey, position, rookie } = v
  if (!isId(season) || !isCode(teamCode) || !isStr(teamName) || teamName === '') return null
  if (!isStr(jersey) || !isStr(position) || !POSITIONS.has(position) || !isBool(rookie)) return null
  return { season, teamCode, teamName, jersey, position, rookie }
}

function parsePlayer(v: unknown): ApiProfilePlayer | null {
  if (!isObj(v)) return null
  const { id, firstName, lastName, shoots, catches, birthdate, heightIn } = v
  if (!isId(id) || !isStr(firstName) || !isStr(lastName) || lastName === '') return null
  if (!isHand(shoots) || !isHand(catches)) return null
  if (birthdate !== null && !isIsoDate(birthdate)) return null
  if (heightIn !== null && !(isCount(heightIn) && heightIn >= 48 && heightIn <= 84)) return null
  let roster: ApiRosterSpot | null = null
  if (v.roster !== null) {
    roster = parseRoster(v.roster)
    if (!roster) return null
  }
  return { id, firstName, lastName, shoots, catches, birthdate, heightIn, roster }
}

function parseGame(v: Obj): ApiGame | null {
  const { gameId, startAt, team, opponent, home, result, teamGoals, opponentGoals, overtime, shootout } = v
  if (!isId(gameId) || !isInstant(startAt) || !isCode(team) || !isCode(opponent) || team === opponent) return null
  if (!isBool(home) || !isBool(overtime) || !isBool(shootout) || (shootout && !overtime)) return null
  if (!isCount(teamGoals) || !isCount(opponentGoals) || teamGoals === opponentGoals) return null
  // The result must agree with the score.
  const expected = teamGoals > opponentGoals ? 'W' : 'L'
  if (result !== expected) return null
  return { gameId, startAt, team, opponent, home, result: expected, teamGoals, opponentGoals, overtime, shootout }
}

const SKATER_COUNTS = ['g', 'a', 'ppp', 'shp', 'sog', 'blk', 'hit', 'fow', 'pim'] as const
const GOALIE_COUNTS = ['seconds', 'sa', 'sv', 'ga', 'g', 'a', 'pim'] as const

export function parseSkaterGame(v: unknown): ApiSkaterGame | null {
  if (!isObj(v)) return null
  const game = parseGame(v)
  const c = counts(v, SKATER_COUNTS)
  const { position, fp } = v
  if (!game || !c || !isStr(position) || !POSITIONS.has(position) || position === 'G' || !isPoints(fp)) return null
  return { ...game, position, ...c, fp }
}

export function parseGoalieGame(v: unknown): ApiGoalieGame | null {
  if (!isObj(v)) return null
  const game = parseGame(v)
  const c = counts(v, GOALIE_COUNTS)
  const { started, decision, so, fp } = v
  if (!game || !c || !isBool(started) || !isBool(so) || !isPoints(fp)) return null
  if (!isStr(decision) || !DECISIONS.has(decision) || c.sv + c.ga !== c.sa || (so && c.ga !== 0)) return null
  return { ...game, ...c, started, decision: decision as ApiGoalieGame['decision'], so, fp }
}

function section<T, G>(
  v: unknown,
  totals: (v: unknown) => T | null,
  game: (v: unknown) => G | null,
): { totals: T; games: G[] } | null | undefined {
  if (v === null) return null
  if (!isObj(v)) return undefined
  const t = totals(v.totals)
  const games = all(v.games, game)
  if (!t || !games || games.length === 0) return undefined
  return { totals: t, games }
}

export function parsePlayerProfile(body: unknown): PlayerBody | null {
  if (!isObj(body)) return null
  const player = parsePlayer(body.player)
  const seasons = all(body.seasons, (s) => (isId(s) ? s : null))
  const season = body.season
  if (!player || !seasons || !(season === null || isId(season))) return null
  // undefined means the section was present but broken.
  const skater = section(body.skater, parseSkaterLeader, parseSkaterGame)
  const goalie = section(body.goalie, parseGoalieLeader, parseGoalieGame)
  if (skater === undefined || goalie === undefined) return null
  if (season === null && (skater || goalie)) return null
  // Totals must be the sum of the games shown.
  if (skater && skater.totals.gp !== skater.games.length) return null
  if (goalie && goalie.totals.gp !== goalie.games.length) return null
  return { player, seasons, season, skater, goalie }
}

/** One player's profile; season 0 (the default) means her newest season. */
export function fetchPlayer(
  id: number,
  season = 0,
  signal?: AbortSignal,
  fetchFn: typeof fetch = fetch,
): Promise<Result<PlayerBody>> {
  const query = season > 0 ? `?season=${encodeURIComponent(season)}` : ''
  return getJson(`/api/players/${encodeURIComponent(id)}${query}`, parsePlayerProfile, signal, fetchFn)
}
