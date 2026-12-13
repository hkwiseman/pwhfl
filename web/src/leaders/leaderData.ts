// Copyright 2026 Harrison Kyle Wiseman
// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0

/**
 * Turns the leaders API's rows into what the leaders tables and player
 * card show. Pure functions, so they're unit-tested.
 */
import type { ApiGoalieLeader, ApiSkaterLeader } from '../api/leaders'
import { decimal, savePct } from '../ui/format'
import type { PlayerCardData } from '../ui/PlayerCard'
import { TEAMS } from '../ui/teams'
import { fullName, positionName } from '../rosters/rosterData'

/**
 * The season the leaders page shows. Season IDs are the feed's; bump this
 * when a new season is over.
 */
export const LAST_SEASON = { id: 8, label: '2025–26' }

/** "Montréal Victoire" for MTL, or the code itself if we don't know it. */
export function teamName(code: string): string {
  return (TEAMS as Record<string, { name: string }>)[code]?.name ?? code
}

/** The line under a player's name: "F · MIN", or "D · TOR, MIN" after a trade. */
export function detailLine(position: string, teams: string[]): string {
  return `${position} · ${teams.join(', ')}`
}

/** Save percentage as a fraction, or null with no shots faced. */
export function savePercentage(g: Pick<ApiGoalieLeader, 'sv' | 'ga'>): number | null {
  const shots = g.sv + g.ga
  return shots === 0 ? null : g.sv / shots
}

const teamsText = (teams: string[]) => teams.map(teamName).join(', then ')
// Standard scoring only produces tenths of a point (0.2, 0.3, 0.5 values),
// so season totals show one decimal and per-game averages two.
const total = (n: number) => decimal(n, 1)
const perGame = (n: number) => decimal(n)

export function skaterCard(p: ApiSkaterLeader): PlayerCardData {
  return {
    name: fullName(p),
    subtitle: `${positionName(p.position)} · ${teamsText(p.teams)}`,
    highlights: [
      { label: 'FP', value: total(p.fp) },
      { label: 'FP/G', value: perGame(p.fpPerGame) },
      { label: 'GP', value: String(p.gp) },
    ],
    statsTitle: `${LAST_SEASON.label} stats`,
    href: `/players/${p.id}`,
    stats: [
      { label: 'Goals', value: String(p.g) },
      { label: 'Assists', value: String(p.a) },
      { label: 'Points', value: String(p.g + p.a) },
      { label: 'Power-play points', value: String(p.ppp) },
      { label: 'Short-handed points', value: String(p.shp) },
      { label: 'Shots on goal', value: String(p.sog) },
      { label: 'Blocked shots', value: String(p.blk) },
      { label: 'Hits', value: String(p.hit) },
      { label: 'Faceoffs won', value: String(p.fow) },
      { label: 'Penalty minutes', value: String(p.pim) },
      { label: 'Hat tricks', value: String(p.hatTricks) },
    ],
  }
}

export function goalieCard(g: ApiGoalieLeader): PlayerCardData {
  const pct = savePercentage(g)
  const stats = [
    { label: 'Games started', value: String(g.gs) },
    { label: 'Wins', value: String(g.w) },
    { label: 'Losses', value: String(g.l) },
    { label: 'Overtime and shootout losses', value: String(g.otl) },
    { label: 'Shutouts', value: String(g.so) },
    { label: 'Saves', value: String(g.sv) },
    { label: 'Goals against', value: String(g.ga) },
    { label: 'Save percentage', value: pct === null ? 'None' : savePct(pct) },
  ]
  // Rare for goalies, so only listed when there's something to show.
  if (g.g > 0) stats.push({ label: 'Goals', value: String(g.g) })
  if (g.a > 0) stats.push({ label: 'Assists', value: String(g.a) })
  if (g.pim > 0) stats.push({ label: 'Penalty minutes', value: String(g.pim) })
  return {
    name: fullName(g),
    subtitle: `Goalie · ${teamsText(g.teams)}`,
    highlights: [
      { label: 'FP', value: total(g.fp) },
      { label: 'FP/G', value: perGame(g.fpPerGame) },
      { label: 'GP', value: String(g.gp) },
    ],
    statsTitle: `${LAST_SEASON.label} stats`,
    href: `/players/${g.id}`,
    stats,
  }
}
