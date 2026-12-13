/**
 * The league's teams, by code, with the color their chip uses.
 *
 * The colors were read from each team's page on thepwhl.com on 2026-12-12
 * and are placeholders: Montréal reported the same navy as New York there,
 * which may be a site default. The approved jersey-based chip colors replace
 * these in their own ticket, here in one place.
 */
import type { Team } from './TeamChip'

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

/** Neutral chip for a team code we have no color for yet (AA with white text). */
export const UNKNOWN_TEAM_COLOR = '#4a4f6b'

/** A chip-ready team from a code and name, using the known color if any. */
export function chipTeam(code: string, name: string): Team {
  const known = (TEAMS as Record<string, Team>)[code]
  return { code, name, color: known?.color ?? UNKNOWN_TEAM_COLOR }
}
