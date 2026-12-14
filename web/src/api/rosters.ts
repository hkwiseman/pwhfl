// Copyright 2026 Harrison Kyle Wiseman
// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0

// Client for GET /api/teams and GET /api/teams/{code}/roster.
//
// Like api/health.ts, every response is checked field by field before the
// page uses it, so a changed or broken API shows up as a clear error
// instead of as wrong names or numbers on screen.

import { all, getJson, isId, isObj, isStr, type Result } from './http'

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


const POSITIONS = new Set(['F', 'D', 'C', 'LW', 'RW', 'LD', 'RD', 'G'])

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

/** The newest imported season's teams. */
export function fetchTeams(signal?: AbortSignal, fetchFn: typeof fetch = fetch): Promise<Result<TeamsBody>> {
  return getJson('/api/teams', parseTeams, signal, fetchFn)
}

/** One team's roster for the newest imported season. */
export function fetchRoster(code: string, signal?: AbortSignal, fetchFn: typeof fetch = fetch): Promise<Result<RosterBody>> {
  return getJson(`/api/teams/${encodeURIComponent(code)}/roster`, parseRoster, signal, fetchFn)
}
