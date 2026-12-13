// Copyright 2026 Harrison Kyle Wiseman
// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0

/**
 * The league's teams, by code, with their chip colors. Fills follow each
 * team's home jersey (fill = main color, stripe = accent), from the PWHL
 * jersey launch photos on thepwhl.com, approved 2026-12-12. A few are
 * shifted so every team stays distinct: Hamilton uses its maroon (its gold
 * jersey would match Toronto), and Boston is a greener shade so it doesn't
 * match Seattle's teal.
 */
import type { Team } from './TeamChip'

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

/** Neutral chip for a team code we have no colors for yet. */
export const UNKNOWN_TEAM_COLORS = { color: '#4a4f6b', stripe: '#c9ccd9' }

/** A chip-ready team from a code and name, using the known colors if any. */
export function chipTeam(code: string, name: string): Team {
  const known = (TEAMS as Record<string, Team>)[code]
  return { code, name, color: known?.color ?? UNKNOWN_TEAM_COLORS.color, stripe: known?.stripe ?? UNKNOWN_TEAM_COLORS.stripe }
}
