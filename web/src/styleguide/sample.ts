// Copyright 2026 Harrison Kyle Wiseman
// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0

/**
 * Sample data for the style guide. The players and their numbers are made
 * up. Team names are real. Team chip colors follow each team's home jersey
 * (fill = main color, stripe = accent), from the PWHL jersey launch photos
 * on thepwhl.com, approved 2026-12-12. A few are shifted so every team stays
 * distinct: Hamilton uses its maroon (its gold jersey would match Toronto),
 * and Boston is a greener shade so it doesn't match Seattle's teal.
 */
import type { Team } from '../ui/TeamChip'

export const TEAMS = {
  BOS: { code: 'BOS', name: 'Boston Fleet', color: '#14502f', stripe: '#b3dfd7' },
  DET: { code: 'DET', name: 'Detroit Clutch', color: '#020202', stripe: '#cfcfce' },
  HAM: { code: 'HAM', name: 'Hamilton Havoc', color: '#64111d', stripe: '#f1a91e' },
  MIN: { code: 'MIN', name: 'Minnesota Frost', color: '#4f2d8f', stripe: '#ffffff' },
  MTL: { code: 'MTL', name: 'Montréal Victoire', color: '#0a2041', stripe: '#d0283c' },
  NY: { code: 'NY', name: 'New York Sirens', color: '#00b9b3', stripe: '#0a2041' },
  OTT: { code: 'OTT', name: 'Ottawa Charge', color: '#a51d30', stripe: '#fdb71d' },
  SJ: { code: 'SJ', name: 'San Jose Sea Lions', color: '#f78f25', stripe: '#1a5394' },
  SEA: { code: 'SEA', name: 'Seattle Torrent', color: '#066272', stripe: '#8cb7c9' },
  TOR: { code: 'TOR', name: 'Toronto Sceptres', color: '#fcd00b', stripe: '#1e6dd2' },
  VAN: { code: 'VAN', name: 'Vancouver Goldeneyes', color: '#2350a0', stripe: '#e0a070' },
  VGS: { code: 'VGS', name: 'Vegas Vanguards', color: '#687030', stripe: '#fdb71c' },
} satisfies Record<string, Team>

export type Skater = {
  id: string
  name: string
  position: 'F' | 'D'
  team: Team
  gp: number
  g: number
  a: number
  plusMinus: number
  sog: number
  pim: number
  toiSeconds: number
}

const s = (
  id: string,
  name: string,
  position: 'F' | 'D',
  team: Team,
  gp: number,
  g: number,
  a: number,
  plusMinus: number,
  sog: number,
  pim: number,
  toiSeconds: number,
): Skater => ({ id, name, position, team, gp, g, a, plusMinus, sog, pim, toiSeconds })

export const SKATERS: Skater[] = [
  s('maren-holt', 'Maren Holt', 'F', TEAMS.MIN, 30, 18, 21, 14, 112, 12, 1122),
  s('claire-dufresne', 'Claire Dufresne', 'F', TEAMS.MTL, 30, 15, 22, 9, 98, 8, 1145),
  s('ava-lindqvist', 'Ava Lindqvist', 'D', TEAMS.SEA, 30, 7, 26, 11, 74, 16, 1410),
  s('jordan-okafor', 'Jordan Okafor', 'F', TEAMS.DET, 29, 14, 17, 6, 101, 10, 1031),
  s('emma-kowalczyk', 'Emma Kowalczyk', 'F', TEAMS.OTT, 30, 12, 18, -2, 88, 6, 1008),
  s('riley-tanaka', 'Riley Tanaka', 'F', TEAMS.SJ, 28, 13, 15, 3, 95, 14, 1075),
  s('sofie-brandt', 'Sofie Brandt', 'D', TEAMS.VGS, 30, 5, 21, 8, 66, 20, 1334),
  s('hailey-mercier', 'Hailey Mercier', 'F', TEAMS.VAN, 30, 11, 14, -4, 79, 4, 930),
]

/**
 * Placeholder fantasy scoring so the FP/G column has numbers. The real
 * values are still to be decided once real stats are imported.
 */
export function sampleFantasyPointsPerGame(p: Skater): number {
  const total = 2 * p.g + 1.5 * p.a + 0.5 * p.plusMinus + 0.1 * p.sog
  return p.gp > 0 ? total / p.gp : 0
}

export type Goalie = {
  id: string
  name: string
  team: Team
  gp: number
  w: number
  l: number
  otl: number
  goalsAgainst: number
  shotsAgainst: number
  minutes: number
  shutouts: number
}

export const GOALIES: Goalie[] = [
  { id: 'kira-matsuda', name: 'Kira Matsuda', team: TEAMS.SEA, gp: 18, w: 11, l: 5, otl: 2, goalsAgainst: 35, shotsAgainst: 507, minutes: 1082, shutouts: 3 },
  { id: 'lena-brooks', name: 'Lena Brooks', team: TEAMS.BOS, gp: 20, w: 10, l: 8, otl: 2, goalsAgainst: 44, shotsAgainst: 564, minutes: 1195, shutouts: 2 },
  { id: 'paige-oduya', name: 'Paige Oduya', team: TEAMS.TOR, gp: 17, w: 8, l: 7, otl: 2, goalsAgainst: 41, shotsAgainst: 498, minutes: 1010, shutouts: 1 },
]

/** Goals against average: goals per 60 minutes. */
export function gaa(g: Goalie): number {
  return g.minutes > 0 ? (g.goalsAgainst * 60) / g.minutes : 0
}

/** Save percentage as a fraction: saves / shots against. */
export function svPct(g: Goalie): number {
  return g.shotsAgainst > 0 ? (g.shotsAgainst - g.goalsAgainst) / g.shotsAgainst : 0
}
