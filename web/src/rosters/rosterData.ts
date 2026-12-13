// Copyright 2026 Harrison Kyle Wiseman
// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0

/**
 * Turns the API's roster into what the roster table and player card show.
 * Pure functions, so ages and groupings are unit-tested.
 */
import type { ApiPlayer, ApiTeam } from '../api/rosters'
import type { PlayerCardData } from '../ui/PlayerCard'
import { feetInches, type RosterGroup, type RosterPlayer } from '../ui/RosterTable'

const POSITION_NAMES: Record<string, string> = {
  C: 'Center',
  LW: 'Left wing',
  RW: 'Right wing',
  F: 'Forward',
  LD: 'Left defense',
  RD: 'Right defense',
  D: 'Defense',
  G: 'Goalie',
}

export function positionName(code: string): string {
  return POSITION_NAMES[code] ?? code
}

/**
 * Whole years old on `today`, from a YYYY-MM-DD birthdate. Someone whose
 * birthday is later this year hasn't had it yet. Compares calendar dates
 * only, so time zones can't shift the answer by a day.
 */
export function ageOn(birthdate: string, today: Date): number {
  const [y, m, d] = birthdate.split('-').map(Number) as [number, number, number]
  let age = today.getFullYear() - y
  const month = today.getMonth() + 1
  if (month < m || (month === m && today.getDate() < d)) age -= 1
  return age
}

/** "1991-03-28" -> "March 28, 1991", without going through a time zone. */
export function longDate(iso: string): string {
  const [y, m, d] = iso.split('-').map(Number) as [number, number, number]
  return new Date(Date.UTC(y, m - 1, d)).toLocaleDateString('en-US', {
    year: 'numeric',
    month: 'long',
    day: 'numeric',
    timeZone: 'UTC',
  })
}

export const fullName = (p: { firstName: string; lastName: string }) => `${p.firstName} ${p.lastName}`.trim()

function group(position: string): 'Forwards' | 'Defense' | 'Goalies' {
  if (position === 'G') return 'Goalies'
  if (position === 'D' || position === 'LD' || position === 'RD') return 'Defense'
  return 'Forwards'
}

/**
 * Forwards, Defense, Goalies, in that order, each keeping the API's order
 * (by jersey number). Empty groups are left out.
 */
export function groupRoster(players: ApiPlayer[], today: Date): RosterGroup[] {
  const groups: Record<string, RosterPlayer[]> = { Forwards: [], Defense: [], Goalies: [] }
  for (const p of players) {
    groups[group(p.position)]!.push({
      id: String(p.id),
      number: p.jersey,
      name: fullName(p),
      position: p.position,
      shoots: p.position === 'G' ? p.catches : p.shoots,
      age: p.birthdate ? ageOn(p.birthdate, today) : null,
      heightIn: p.heightIn,
      tags: p.rookie ? [{ code: 'R', meaning: 'Rookie' }] : undefined,
    })
  }
  return Object.entries(groups)
    .filter(([, list]) => list.length > 0)
    .map(([label, list]) => ({ label, players: list }))
}

const hand = (h: 'L' | 'R' | null) => (h === 'L' ? 'Left' : h === 'R' ? 'Right' : 'Not listed')

/** The player card for one rostered player. */
export function playerCard(p: ApiPlayer, team: ApiTeam, today: Date): PlayerCardData {
  const goalie = p.position === 'G'
  // Spelled out (not a dash) so screen readers say it too.
  const age = p.birthdate ? String(ageOn(p.birthdate, today)) : 'Not listed'
  const height = p.heightIn === null ? 'Not listed' : feetInches(p.heightIn)
  return {
    name: fullName(p),
    subtitle: `${p.jersey === '' ? '' : `#${p.jersey} · `}${positionName(p.position)} · ${team.name}`,
    highlights: [
      { label: 'Age', value: age },
      { label: 'Height', value: height },
      { label: goalie ? 'Catches' : 'Shoots', value: goalie ? hand(p.catches) : hand(p.shoots) },
    ],
    statsTitle: 'Details',
    href: `/players/${p.id}`,
    stats: [
      { label: 'Position', value: positionName(p.position) },
      { label: 'Born', value: p.birthdate ? longDate(p.birthdate) : 'Not listed' },
      { label: 'Rookie', value: p.rookie ? 'Yes' : 'No' },
    ],
  }
}
