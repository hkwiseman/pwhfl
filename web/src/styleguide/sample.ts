/**
 * Sample data for the style guide. The players and their numbers are made
 * up. Team names are real; team colors were read from each team's page on
 * thepwhl.com on 2026-12-12 and are placeholders until the importer brings
 * verified colors (Montréal reported the same navy as New York there, which
 * may be a site default).
 */
import type { Team } from '../ui/TeamChip'

export const TEAMS = {
  BOS: { code: 'BOS', name: 'Boston Fleet', color: '#051c2c' },
  DET: { code: 'DET', name: 'Detroit Clutch', color: '#a6192e' },
  HAM: { code: 'HAM', name: 'Hamilton Havoc', color: '#64111d' },
  MIN: { code: 'MIN', name: 'Minnesota Frost', color: '#250e62' },
  MTL: { code: 'MTL', name: 'Montréal Victoire', color: '#041e42' },
  NY: { code: 'NY', name: 'New York Sirens', color: '#041e42' },
  OTT: { code: 'OTT', name: 'Ottawa Charge', color: '#a6192e' },
  SJ: { code: 'SJ', name: 'San Jose Sea Lions', color: '#0072ce' },
  SEA: { code: 'SEA', name: 'Seattle Torrent', color: '#0a5458' },
  TOR: { code: 'TOR', name: 'Toronto Sceptres', color: '#0e1d38' },
  VAN: { code: 'VAN', name: 'Vancouver Goldeneyes', color: '#10457f' },
  VGS: { code: 'VGS', name: 'Vegas Vanguards', color: '#686f12' },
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
