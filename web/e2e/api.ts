// Copyright 2026 Harrison Kyle Wiseman
// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0

import type { Page } from '@playwright/test'
import { foxProfile, kirkProfile } from '../src/players/testProfiles'

// Fixed answers for every /api request the pages make, in the same shapes
// the Go API sends (the pages check each field, so a wrong shape here shows
// up as an error message on the page rather than passing quietly).
//
// Team names and codes match web/src/ui/teams.ts. Players and staff are a
// small sample, enough to fill each table section.

const team = (code: string, name: string, city: string, nickname: string, conference: string) => ({
  code,
  name,
  city,
  nickname,
  conference,
})

const EAST = 'Eastern Conference'
const WEST = 'Western Conference'

export const TEAMS = [
  team('BOS', 'Boston Fleet', 'Boston', 'Fleet', EAST),
  team('MTL', 'Montréal Victoire', 'Montréal', 'Victoire', EAST),
  team('NY', 'New York Sirens', 'New York', 'Sirens', EAST),
  team('OTT', 'Ottawa Charge', 'Ottawa', 'Charge', EAST),
  team('TOR', 'Toronto Sceptres', 'Toronto', 'Sceptres', EAST),
  team('MIN', 'Minnesota Frost', 'Minnesota', 'Frost', WEST),
  team('SEA', 'Seattle Torrent', 'Seattle', 'Torrent', WEST),
  team('VAN', 'Vancouver Goldeneyes', 'Vancouver', 'Goldeneyes', WEST),
]

const SEASON = 11

const player = (id: number, jersey: string, firstName: string, lastName: string, position: string, extra = {}) => ({
  id,
  firstName,
  lastName,
  jersey,
  position,
  shoots: 'L',
  catches: null,
  birthdate: '1995-06-15',
  heightIn: 67,
  rookie: false,
  ...extra,
})

const ROSTER = {
  season: SEASON,
  team: TEAMS[1],
  players: [
    player(31, '29', 'Marie-Philip', 'Poulin', 'C'),
    player(32, '17', 'Laura', 'Stacey', 'LW'),
    player(33, '19', 'Abby', 'Boreen', 'RW', { shoots: 'R' }),
    player(34, '6', 'Erin', 'Ambrose', 'LD'),
    player(35, '2', 'Zoe', 'Uens', 'RD', { rookie: true, shoots: 'R' }),
    player(28, '35', 'Ann-Renée', 'Desbiens', 'G', { shoots: null, catches: 'L', heightIn: 70 }),
  ],
  staff: [
    { id: 500, firstName: 'Kori', lastName: 'Cheverie', role: 'Head Coach' },
    { id: 501, firstName: 'Danièle', lastName: 'Sauvageau', role: 'General Manager' },
  ],
}

/** Answers every /api request on `page` from the data above. */
export async function mockApi(page: Page): Promise<void> {
  await page.route('**/api/**', (route) => {
    const path = new URL(route.request().url()).pathname
    if (path === '/api/health') return route.fulfill({ json: { status: 'ok', database: 'ok' } })
    if (path === '/api/teams') return route.fulfill({ json: { season: SEASON, teams: TEAMS } })
    if (path === `/api/teams/${ROSTER.team.code}/roster`) return route.fulfill({ json: ROSTER })
    // Real player API answers (see src/players/testProfiles.ts).
    if (path === '/api/players/21') return route.fulfill({ json: foxProfile })
    if (path === '/api/players/211') return route.fulfill({ json: kirkProfile })
    // Anything else is a test bug: a page asked for data we don't provide.
    return route.fulfill({ status: 404, json: { error: `no fixture for ${path}` } })
  })
}
