// Copyright 2026 Harrison Kyle Wiseman
// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0

/**
 * Turns the player API's profile into what the player page shows. Pure
 * functions, so dates, labels and results are unit-tested.
 */
import type { ApiGame, ApiGoalieGame, ApiProfilePlayer } from '../api/players'
import { ageOn, fullName, longDate, positionName } from '../rosters/rosterData'
import { feetInches } from '../ui/RosterTable'

/** Season names by the feed's season ID (regular seasons only). */
const SEASON_LABELS: Record<number, string> = {
  1: '2024',
  5: '2024–25',
  8: '2025–26',
  11: '2026–27',
}

export function seasonLabel(id: number): string {
  return SEASON_LABELS[id] ?? `Season ${id}`
}

/**
 * The feed lists game times in Toronto time, so game dates are shown in
 * that zone. That keeps a late game in Vancouver on the day it was played,
 * whatever the reader's own time zone.
 */
const LEAGUE_ZONE = 'America/Toronto'
const shortFormat = new Intl.DateTimeFormat('en-US', { month: 'short', day: 'numeric', timeZone: LEAGUE_ZONE })
const longFormat = new Intl.DateTimeFormat('en-US', {
  weekday: 'long',
  month: 'long',
  day: 'numeric',
  year: 'numeric',
  timeZone: LEAGUE_ZONE,
})
const isoFormat = new Intl.DateTimeFormat('en-CA', { year: 'numeric', month: '2-digit', day: '2-digit', timeZone: LEAGUE_ZONE })

/** "Nov 21", the full "Friday, November 21, 2025", and "2025-11-21" for <time>. */
export function gameDate(startAt: string): { short: string; long: string; iso: string } {
  const d = new Date(startAt)
  return { short: shortFormat.format(d), long: longFormat.format(d), iso: isoFormat.format(d) }
}

/** "vs TOR" at home, "@ TOR" away. */
export function opponentText(g: Pick<ApiGame, 'home' | 'opponent'>): string {
  return `${g.home ? 'vs' : '@'} ${g.opponent}`
}

/** "W 5–1", "L 2–3 OT", "W 2–1 SO": her team's score first. */
export function resultText(g: Pick<ApiGame, 'result' | 'teamGoals' | 'opponentGoals' | 'overtime' | 'shootout'>): string {
  const extra = g.shootout ? ' SO' : g.overtime ? ' OT' : ''
  return `${g.result} ${g.teamGoals}–${g.opponentGoals}${extra}`
}

const DECISION_TEXT: Record<ApiGoalieGame['decision'], string> = {
  W: 'W',
  L: 'L',
  OTL: 'OTL',
  SOL: 'SOL',
  '': '—',
}

/** A goalie's decision, or a dash when the other goalie got it. */
export function decisionText(d: ApiGoalieGame['decision']): string {
  return DECISION_TEXT[d]
}

/** One game's save percentage as a fraction, or null with no shots faced. */
export function gameSavePct(g: Pick<ApiGoalieGame, 'sa' | 'sv'>): number | null {
  return g.sa === 0 ? null : g.sv / g.sa
}

const hand = (h: 'L' | 'R' | null) => (h === 'L' ? 'Left' : h === 'R' ? 'Right' : 'Not listed')

/** The line under the name: "#4 · Left defense · Toronto Sceptres". */
export function subtitle(p: ApiProfilePlayer): string {
  const r = p.roster
  if (!r) return 'Not on a current roster'
  return `${r.jersey === '' ? '' : `#${r.jersey} · `}${positionName(r.position)} · ${r.teamName}`
}

/**
 * Age, height, shoots or catches and birthdate, spelled out when missing.
 * playsGoal says she has only goalie games in the season shown; it covers a
 * goalie with no roster spot and no hand on record.
 */
export function bio(p: ApiProfilePlayer, today: Date, playsGoal = false): { label: string; value: string }[] {
  const goalie = p.roster?.position === 'G' || (p.catches !== null && p.shoots === null) || playsGoal
  return [
    { label: 'Age', value: p.birthdate ? String(ageOn(p.birthdate, today)) : 'Not listed' },
    { label: 'Height', value: p.heightIn === null ? 'Not listed' : feetInches(p.heightIn) },
    goalie ? { label: 'Catches', value: hand(p.catches) } : { label: 'Shoots', value: hand(p.shoots) },
    { label: 'Born', value: p.birthdate ? longDate(p.birthdate) : 'Not listed' },
  ]
}

export { fullName }
