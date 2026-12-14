// Copyright 2026 Harrison Kyle Wiseman
// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0

import type { Page } from '@playwright/test'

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

// Leaders sample. Counts are made up; fantasy points are worked out from
// them with the standard scoring (api/internal/scoring), so the page shows
// numbers that add up. Rounded to hundredths like the API.
const round2 = (n: number) => Math.round(n * 100) / 100

const skater = (id: number, firstName: string, lastName: string, position: string, teams: string[], c: Record<string, number>) => {
  const defender = position === 'D' || position === 'LD' || position === 'RD'
  const fp = round2(
    8 * c.g + 6 * c.a + (defender ? 1.5 : 1) * c.sog + c.blk + 0.2 * c.hit + 0.2 * c.fow - 0.5 * c.pim + c.ppp + c.shp + 4 * c.hatTricks,
  )
  return { id, firstName, lastName, position, teams, ...c, fp, fpPerGame: round2(fp / c.gp) }
}

const goalie = (id: number, firstName: string, lastName: string, teams: string[], c: Record<string, number>) => {
  const fp = round2(6 * c.w + 2 * c.otl + 0.3 * c.sv - 2 * c.ga + 4 * c.so + 8 * c.g + 6 * c.a - 0.5 * c.pim)
  return { id, firstName, lastName, teams, ...c, fp, fpPerGame: round2(fp / c.gp) }
}

const LEADERS = {
  season: 8,
  skaters: [
    skater(31, 'Marie-Philip', 'Poulin', 'F', ['MTL'], { gp: 30, g: 15, a: 13, ppp: 8, shp: 1, sog: 110, blk: 12, hit: 20, fow: 300, pim: 10, hatTricks: 1 }),
    skater(32, 'Laura', 'Stacey', 'F', ['MTL'], { gp: 30, g: 12, a: 10, ppp: 5, shp: 0, sog: 90, blk: 15, hit: 30, fow: 10, pim: 8, hatTricks: 0 }),
    skater(34, 'Erin', 'Ambrose', 'D', ['MTL'], { gp: 28, g: 4, a: 16, ppp: 7, shp: 0, sog: 70, blk: 40, hit: 25, fow: 0, pim: 14, hatTricks: 0 }),
    skater(40, 'Sample', 'Traded', 'D', ['TOR', 'MIN'], { gp: 29, g: 3, a: 9, ppp: 2, shp: 0, sog: 50, blk: 35, hit: 40, fow: 0, pim: 6, hatTricks: 0 }),
  ],
  goalies: [
    goalie(28, 'Ann-Renée', 'Desbiens', ['MTL'], { gp: 25, gs: 25, w: 17, l: 5, otl: 3, so: 5, sv: 620, ga: 45, g: 0, a: 1, pim: 0 }),
    goalie(29, 'Sample', 'Backup', ['MTL'], { gp: 6, gs: 5, w: 2, l: 2, otl: 1, so: 0, sv: 130, ga: 14, g: 0, a: 0, pim: 2 }),
  ],
}

/** News page stories; dates sit around the screenshot tests' frozen clock. */
export const NEWS = {
  stories: [
    {
      id: 3,
      title: 'Montréal Victoire sign forward to a three-year deal',
      url: 'https://www.thepwhl.com/en/news/sample-3',
      teaser: 'The Victoire announced today that they have signed a forward through 2029.',
      kind: 'article',
      publishedAt: '2026-01-15T15:00:00Z',
      videoId: null,
      source: { name: 'PWHL', homeUrl: 'https://www.thepwhl.com' },
      players: [{ id: 31, firstName: 'Marie-Philip', lastName: 'Poulin' }],
      teams: [{ code: 'MTL', name: 'Montréal Victoire' }],
    },
    {
      id: 2,
      title: 'Victoire edge Sceptres in a shootout',
      url: 'https://www.theicegarden.com/sample-2',
      teaser: null,
      kind: 'article',
      publishedAt: '2026-01-14T03:00:00Z',
      videoId: null,
      source: { name: 'The Ice Garden', homeUrl: 'https://www.theicegarden.com' },
      players: [],
      teams: [
        { code: 'MTL', name: 'Montréal Victoire' },
        { code: 'TOR', name: 'Toronto Sceptres' },
      ],
    },
  ],
  next: null,
}

/** The videos view: one highlight and one press conference. */
export const VIDEOS = {
  stories: [
    {
      id: 5,
      title: 'HIGHLIGHTS | Toronto Sceptres at Montréal Victoire',
      url: 'https://www.youtube.com/watch?v=sample00001',
      teaser: null,
      kind: 'highlight',
      publishedAt: '2026-01-15T05:00:00Z',
      videoId: 'sample00001',
      source: { name: 'PWHL', homeUrl: 'https://www.youtube.com/@thepwhl' },
      players: [],
      teams: [
        { code: 'MTL', name: 'Montréal Victoire' },
        { code: 'TOR', name: 'Toronto Sceptres' },
      ],
    },
    {
      id: 4,
      title: 'Postgame press conference: Victoire',
      url: 'https://www.youtube.com/watch?v=sample00002',
      teaser: null,
      kind: 'press',
      publishedAt: '2026-01-15T04:30:00Z',
      videoId: 'sample00002',
      source: { name: 'PWHL', homeUrl: 'https://www.youtube.com/@thepwhl' },
      players: [],
      teams: [{ code: 'MTL', name: 'Montréal Victoire' }],
    },
  ],
  next: null,
}

// A flat stand-in for YouTube thumbnails, so tests never reach i.ytimg.com.
const THUMBNAIL =
  '<svg xmlns="http://www.w3.org/2000/svg" width="320" height="180"><rect width="320" height="180" fill="#3b6b8f"/></svg>'

/** Answers every /api request on `page` from the data above. */
export async function mockApi(page: Page): Promise<void> {
  await page.route('**/api/**', (route) => {
    const path = new URL(route.request().url()).pathname
    if (path === '/api/health') return route.fulfill({ json: { status: 'ok', database: 'ok' } })
    if (path === '/api/teams') return route.fulfill({ json: { season: SEASON, teams: TEAMS } })
    if (path === `/api/teams/${ROSTER.team.code}/roster`) return route.fulfill({ json: ROSTER })
    if (path === '/api/leaders') return route.fulfill({ json: LEADERS })
    if (path === '/api/news') {
      const type = new URL(route.request().url()).searchParams.get('type')
      return route.fulfill({ json: type === 'videos' ? VIDEOS : NEWS })
    }
    // Anything else is a test bug: a page asked for data we don't provide.
    return route.fulfill({ status: 404, json: { error: `no fixture for ${path}` } })
  })
  await page.route('https://i.ytimg.com/**', (route) => route.fulfill({ contentType: 'image/svg+xml', body: THUMBNAIL }))
}
