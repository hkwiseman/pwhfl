// Copyright 2026 Harrison Kyle Wiseman
// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0

// Client for GET /api/teams and GET /api/teams/{code}/roster.
//
// Like api/health.ts, every response is checked field by field before the
// page uses it, so a changed or broken API shows up as a clear error
// instead of as wrong names or numbers on screen.

export type ApiTeam = {
  code: string
  name: string
  city: string
  nickname: string
  conference: string
}

export type ApiPlayer = {
  id: number
  firstName: string
  lastName: string
  /** Text, because "00" and "0" are different numbers. */
  jersey: string
  /** C, LW, RW, LD, RD or G this season; F, D or G in older seasons. */
  position: string
  shoots: 'L' | 'R' | null
  /** Goalies only. */
  catches: 'L' | 'R' | null
  /** YYYY-MM-DD */
  birthdate: string | null
  heightIn: number | null
  rookie: boolean
}

export type ApiStaff = { id: number; firstName: string; lastName: string; role: string }

export type TeamsBody = { season: number; teams: ApiTeam[] }
export type RosterBody = { season: number; team: ApiTeam; players: ApiPlayer[]; staff: ApiStaff[] }

export type Result<T> = { kind: 'ok'; data: T } | { kind: 'not-found' } | { kind: 'unreachable' } | { kind: 'invalid' }

const POSITIONS = new Set(['F', 'D', 'C', 'LW', 'RW', 'LD', 'RD', 'G'])

type Obj = Record<string, unknown>
const isObj = (v: unknown): v is Obj => typeof v === 'object' && v !== null && !Array.isArray(v)
const isStr = (v: unknown): v is string => typeof v === 'string'
const isId = (v: unknown): v is number => typeof v === 'number' && Number.isInteger(v) && v > 0
const isHand = (v: unknown): v is 'L' | 'R' | null => v === 'L' || v === 'R' || v === null

/** True for a real calendar date written YYYY-MM-DD. */
export function isIsoDate(v: unknown): v is string {
  if (typeof v !== 'string' || !/^\d{4}-\d{2}-\d{2}$/.test(v)) return false
  const d = new Date(`${v}T00:00:00Z`)
  return !Number.isNaN(d.getTime()) && d.toISOString().startsWith(v)
}

export function parseTeam(v: unknown): ApiTeam | null {
  if (!isObj(v)) return null
  const { code, name, city, nickname, conference } = v
  if (!isStr(code) || !/^[A-Z]{2,4}$/.test(code)) return null
  if (!isStr(name) || name === '' || !isStr(city) || !isStr(nickname) || !isStr(conference)) return null
  return { code, name, city, nickname, conference }
}

export function parsePlayer(v: unknown): ApiPlayer | null {
  if (!isObj(v)) return null
  const { id, firstName, lastName, jersey, position, shoots, catches, birthdate, heightIn, rookie } = v
  if (!isId(id) || !isStr(firstName) || !isStr(lastName) || lastName === '') return null
  if (!isStr(jersey) || !isStr(position) || !POSITIONS.has(position)) return null
  if (!isHand(shoots) || !isHand(catches) || typeof rookie !== 'boolean') return null
  if (birthdate !== null && !isIsoDate(birthdate)) return null
  if (heightIn !== null && !(typeof heightIn === 'number' && Number.isInteger(heightIn) && heightIn >= 48 && heightIn <= 84)) return null
  return { id, firstName, lastName, jersey, position, shoots, catches, birthdate, heightIn, rookie }
}

export function parseStaff(v: unknown): ApiStaff | null {
  if (!isObj(v)) return null
  const { id, firstName, lastName, role } = v
  if (!isId(id) || !isStr(firstName) || !isStr(lastName) || !isStr(role) || role === '') return null
  return { id, firstName, lastName, role }
}

/** Parses every item, or returns null if any item is bad. */
function all<T>(v: unknown, parse: (item: unknown) => T | null): T[] | null {
  if (!Array.isArray(v)) return null
  const out: T[] = []
  for (const item of v) {
    const parsed = parse(item)
    if (parsed === null) return null
    out.push(parsed)
  }
  return out
}

export function parseTeams(body: unknown): TeamsBody | null {
  if (!isObj(body) || !isId(body.season)) return null
  const teams = all(body.teams, parseTeam)
  return teams ? { season: body.season, teams } : null
}

export function parseRoster(body: unknown): RosterBody | null {
  if (!isObj(body) || !isId(body.season)) return null
  const team = parseTeam(body.team)
  const players = all(body.players, parsePlayer)
  const staff = all(body.staff, parseStaff)
  if (!team || !players || !staff) return null
  return { season: body.season, team, players, staff }
}

export const TIMEOUT_MS = 8_000

/** GETs `url` and checks the body with `parse`. Shared by the other API clients. */
export async function getJson<T>(
  url: string,
  parse: (body: unknown) => T | null,
  signal: AbortSignal | undefined,
  fetchFn: typeof fetch,
): Promise<Result<T>> {
  const timeout = AbortSignal.timeout(TIMEOUT_MS)
  const combined = signal ? AbortSignal.any([signal, timeout]) : timeout
  let res: Response
  try {
    res = await fetchFn(url, { signal: combined, headers: { Accept: 'application/json' } })
  } catch (err) {
    if (signal?.aborted) throw err
    return { kind: 'unreachable' }
  }
  if (res.status === 404) return { kind: 'not-found' }
  if (!res.ok) return { kind: 'unreachable' }
  let body: unknown
  try {
    body = await res.json()
  } catch (err) {
    if (signal?.aborted) throw err
    if (timeout.aborted) return { kind: 'unreachable' }
    return { kind: 'invalid' }
  }
  const data = parse(body)
  return data ? { kind: 'ok', data } : { kind: 'invalid' }
}

/** The newest imported season's teams. */
export function fetchTeams(signal?: AbortSignal, fetchFn: typeof fetch = fetch): Promise<Result<TeamsBody>> {
  return getJson('/api/teams', parseTeams, signal, fetchFn)
}

/** One team's roster for the newest imported season. */
export function fetchRoster(code: string, signal?: AbortSignal, fetchFn: typeof fetch = fetch): Promise<Result<RosterBody>> {
  return getJson(`/api/teams/${encodeURIComponent(code)}/roster`, parseRoster, signal, fetchFn)
}
