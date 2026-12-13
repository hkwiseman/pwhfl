// Copyright 2026 Harrison Kyle Wiseman
// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0

// Pure helpers for the schedule and standings pages: which day and month
// a game falls in, how its time or result reads, and the league's table
// columns. Kept apart from the components so they can be unit-tested with
// fixed time zones.

import type { ApiGame, ApiStandingsRow } from '../api/schedule'

/**
 * The league's home time zone. A game whose time isn't set yet is listed
 * at midnight Eastern, so its date only makes sense read in this zone.
 */
export const LEAGUE_TIME_ZONE = 'America/Toronto'

/** The viewer's own time zone, as the browser reports it. */
export function viewerTimeZone(): string {
  return Intl.DateTimeFormat().resolvedOptions().timeZone || LEAGUE_TIME_ZONE
}

/** YYYY-MM-DD for an instant, read in a time zone. */
export function dateKey(when: Date, timeZone: string): string {
  // en-CA formats dates as YYYY-MM-DD.
  return new Intl.DateTimeFormat('en-CA', { timeZone, year: 'numeric', month: '2-digit', day: '2-digit' }).format(when)
}

/** The day a game is played on, in the viewer's time zone (Eastern for a game with no time yet). */
export function gameDay(game: ApiGame, timeZone: string): string {
  return dateKey(new Date(game.start), game.timeTbd ? LEAGUE_TIME_ZONE : timeZone)
}

export type GameDay = { day: string; games: ApiGame[] }

/** Games grouped by day, days in order, games in start order within a day. */
export function groupByDay(games: ApiGame[], timeZone: string): GameDay[] {
  const days = new Map<string, ApiGame[]>()
  for (const g of games) {
    const day = gameDay(g, timeZone)
    days.set(day, [...(days.get(day) ?? []), g])
  }
  return [...days]
    .sort(([a], [b]) => a.localeCompare(b))
    .map(([day, list]) => ({
      day,
      games: [...list].sort((a, b) => Date.parse(a.start) - Date.parse(b.start) || a.id - b.id),
    }))
}

/** Months (YYYY-MM) that have games, in order. */
export function seasonMonths(games: ApiGame[], timeZone: string): string[] {
  return [...new Set(games.map((g) => gameDay(g, timeZone).slice(0, 7)))].sort()
}

/**
 * The month to show first: this month if it has games, otherwise the next
 * month that does (for a break), or the first or last month when the
 * season hasn't started or is over.
 */
export function defaultMonth(months: string[], today: string): string | undefined {
  const now = today.slice(0, 7)
  return months.find((m) => m >= now) ?? months[months.length - 1]
}

/** "2026-12" -> "Dec" (or "December 2026" with long = true). */
export function monthLabel(month: string, long = false, locale?: string): string {
  const [y, m] = month.split('-').map(Number)
  const d = new Date(Date.UTC(y!, m! - 1, 1))
  return new Intl.DateTimeFormat(locale, long ? { month: 'long', year: 'numeric', timeZone: 'UTC' } : { month: 'short', timeZone: 'UTC' }).format(d)
}

/** "2026-12-12" -> "Saturday, December 12". */
export function dayLabel(day: string, locale?: string): string {
  const [y, m, d] = day.split('-').map(Number)
  return new Intl.DateTimeFormat(locale, { weekday: 'long', month: 'long', day: 'numeric', timeZone: 'UTC' }).format(
    new Date(Date.UTC(y!, m! - 1, d!)),
  )
}

/** Start time in the viewer's zone, such as "7:00 PM EST", or "Time TBD". */
export function startLabel(game: ApiGame, timeZone: string, locale?: string): string {
  if (game.timeTbd) return 'Time TBD'
  return new Intl.DateTimeFormat(locale, { hour: 'numeric', minute: '2-digit', timeZone, timeZoneName: 'short' }).format(
    new Date(game.start),
  )
}

/** "Final", "Final/OT" or "Final/SO" for a finished game. */
export function finalLabel(game: ApiGame): string {
  if (game.shootout) return 'Final/SO'
  if (game.overtime) return 'Final/OT'
  return 'Final'
}

/** What the status column shows: the result, the live clock, or the start time. */
export function statusLabel(game: ApiGame, timeZone: string, locale?: string): string {
  if (game.state === 'final') return finalLabel(game)
  if (game.state === 'live') return game.statusText ? `Live · ${game.statusText}` : 'Live'
  return startLabel(game, timeZone, locale)
}

/** "Capital One Arena | Washington" -> "Capital One Arena, Washington". */
export function venueLabel(venue: string): string {
  return venue
    .split('|')
    .map((part) => part.trim())
    .filter(Boolean)
    .join(', ')
}

/** One sentence that reads a game out for screen readers. */
export function gameSummary(game: ApiGame, timeZone: string, locale?: string): string {
  const v = game.visitor.name
  const h = game.home.name
  if (game.state === 'scheduled') return `${v} at ${h}, ${startLabel(game, timeZone, locale)}.`
  const score = `${v} ${game.visitorGoals}, ${h} ${game.homeGoals}`
  if (game.state === 'live') return `${score}, in progress${game.statusText ? ` (${game.statusText})` : ''}.`
  const how = game.shootout ? ', after a shootout' : game.overtime ? ', in overtime' : ''
  return `${score}, final${how}.`
}

/** Which side won a final game, or null. */
export function winner(game: ApiGame): 'home' | 'visitor' | null {
  if (game.state !== 'final' || game.homeGoals === null || game.visitorGoals === null) return null
  return game.homeGoals > game.visitorGoals ? 'home' : 'visitor'
}

/** A standings row in the league's own columns, where OTW and OTL include shootouts. */
export type TableRow = {
  rank: number
  code: string
  name: string
  gp: number
  w: number
  otw: number
  otl: number
  l: number
  pts: number
  gf: number
  ga: number
  diff: number
}

export function tableRow(r: ApiStandingsRow): TableRow {
  return {
    rank: r.rank,
    code: r.team.code,
    name: r.team.name,
    gp: r.gp,
    w: r.regulationWins,
    otw: r.overtimeWins + r.shootoutWins,
    otl: r.overtimeLosses + r.shootoutLosses,
    l: r.losses,
    pts: r.points,
    gf: r.goalsFor,
    ga: r.goalsAgainst,
    diff: r.goalsFor - r.goalsAgainst,
  }
}
