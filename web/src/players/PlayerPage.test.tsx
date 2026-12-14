// Copyright 2026 Harrison Kyle Wiseman
// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0

import { fireEvent, render, screen, waitFor, within } from '@testing-library/react'
import { afterEach, describe, expect, it, vi } from 'vitest'
import { route, seasonParam } from '../App'
import { PlayerPage } from './PlayerPage'
import { foxProfile, kirkProfile } from './testProfiles'

function mockApi(payload: unknown, status = 200) {
  const fetchFn = vi.fn(() => Promise.resolve(new Response(JSON.stringify(payload), { status })))
  vi.stubGlobal('fetch', fetchFn)
  return fetchFn
}

afterEach(() => vi.unstubAllGlobals())

const rowText = (table: HTMLElement) =>
  within(table)
    .getAllByRole('row')
    .slice(1)
    .map((row) => [...row.querySelectorAll('th, td')].map((c) => c.textContent))

describe('route', () => {
  it('sends player URLs to the player page', () => {
    expect(route('/players/21').props).toEqual({ id: 21, season: 0 })
    expect(route('/players/21/', '?season=5').props).toEqual({ id: 21, season: 5 })
    expect(route('/players/0').type).not.toBe(PlayerPage)
    expect(route('/players/abc').type).not.toBe(PlayerPage)
  })
  it('ignores an odd season', () => {
    expect(seasonParam('?season=x')).toBe(0)
    expect(seasonParam('?season=-1')).toBe(0)
    expect(seasonParam('')).toBe(0)
  })
})

describe('PlayerPage', () => {
  it('shows a skater’s details, totals and game log', async () => {
    const fetchFn = mockApi(foxProfile)
    render(<PlayerPage id={21} />)
    expect(fetchFn).toHaveBeenCalledWith('/api/players/21', expect.anything())

    expect(await screen.findByRole('heading', { level: 1, name: 'Taylor Fox' })).toBeInTheDocument()
    expect(screen.getByText('#27 · Forward · Minnesota Frost')).toBeInTheDocument()
    expect(screen.getByRole('img', { name: 'Minnesota Frost' })).toBeInTheDocument()
    await waitFor(() => expect(document.title).toBe('Taylor Fox · PWHL Fantasy'))

    const totals = screen.getByRole('region', { name: '2025–26 fantasy' })
    expect(within(totals).getByText('44.2')).toBeInTheDocument()
    expect(within(totals).getByText('11.05')).toBeInTheDocument()

    // Highlights, then the game log, then the full stat list (Kyle, 2026-12-13).
    expect(screen.getAllByRole('region').map((r) => r.getAttribute('aria-labelledby') && within(r).getByRole('heading').textContent)).toEqual([
      '2025–26 fantasy',
      'Game log',
      '2025–26 stats',
    ])
    expect(within(screen.getByRole('region', { name: '2025–26 stats' })).getByText('Faceoffs won').nextSibling).toHaveTextContent('21')

    // One season only, so no season pills.
    expect(screen.queryByRole('navigation', { name: 'Season' })).toBeNull()

    const table = screen.getByRole('table', { name: /Taylor Fox's 2025–26 games/ })
    expect(rowText(table)).toEqual([
      ['Nov 21', 'vs TOR', 'L 1–2', '0', '0', '0', '3', '0', '2', '6', '0', '4.6'],
      // 3 A 18 + PPP 1 + 2 SOG + 2 HIT 0.4 + 6 FOW 1.2 = 22.6
      ['Dec 30', '@ TOR', 'W 5–1', '0', '3', '1', '2', '0', '2', '6', '0', '22.6'],
      // A 6 + 1 SOG + HIT 0.2 + 8 FOW 1.6 - 2 PIM 1 = 7.8
      ['Jan 4', '@ MTL', 'L 2–3 OT', '0', '1', '0', '1', '0', '1', '8', '2', '7.8'],
      // G 8 + 1 SOG + 1 FOW 0.2 = 9.2
      ['Mar 18', 'vs OTT', 'W 5–0', '1', '0', '0', '1', '0', '0', '1', '0', '9.2'],
    ])
    // The game-by-game points add up to the season total.
    const sum = foxProfile.skater.games.reduce((t, g) => t + g.fp, 0)
    expect(sum.toFixed(1)).toBe('44.2')
  })

  it('shows a goalie’s log with decisions', async () => {
    mockApi(kirkProfile)
    render(<PlayerPage id={211} />)
    const table = await screen.findByRole('table', { name: /Raygan Kirk's 2025–26 games in goal/ })
    expect(rowText(table).map((r) => [r[0], r[1], r[2], r[3], r.at(-1)])).toEqual([
      ['Nov 21', '@ MIN', 'W 2–1', 'W', '13.0'],
      ['Dec 17', 'vs MTL', 'L 1–2 SO', 'SOL', '9.0'],
      ['Dec 30', 'vs MIN', 'L 1–5', '—', '2.1'],
      ['Apr 21', 'vs NY', 'L 0–1 OT', 'OTL', '9.6'],
    ])
    expect(screen.getByText('Catches')).toBeInTheDocument()
  })

  it('lets phones show every game log column', async () => {
    mockApi(kirkProfile)
    const { container } = render(<PlayerPage id={211} />)
    const toggle = await screen.findByRole('button', { name: 'Show all columns' })
    expect(toggle).toHaveAttribute('aria-pressed', 'false')
    expect(container.querySelector('.game-log--all')).toBeNull()
    fireEvent.click(toggle)
    expect(toggle).toHaveAttribute('aria-pressed', 'true')
    expect(container.querySelector('.game-log--all')).not.toBeNull()
  })

  it('says catches for a goalie with no roster spot or hand', async () => {
    mockApi({ ...kirkProfile, player: { ...kirkProfile.player, roster: null, catches: null } })
    render(<PlayerPage id={211} />)
    await screen.findByRole('table', { name: /games in goal/ })
    expect(screen.getByText('Catches')).toBeInTheDocument()
    expect(screen.queryByText('Shoots')).toBeNull()
  })

  it('offers each season she played', async () => {
    mockApi({ ...foxProfile, seasons: [8, 5] })
    render(<PlayerPage id={21} season={8} />)
    const nav = await screen.findByRole('navigation', { name: 'Season' })
    expect(within(nav).getByRole('link', { name: '2025–26' })).toHaveAttribute('aria-current', 'page')
    expect(within(nav).getByRole('link', { name: '2024–25' })).toHaveAttribute('href', '/players/21?season=5')
  })

  it('says when there are no games', async () => {
    mockApi({ ...foxProfile, seasons: [], season: null, skater: null })
    render(<PlayerPage id={21} />)
    expect(await screen.findByText('No PWHL games on record yet.')).toBeInTheDocument()
  })

  it('says when the player is unknown', async () => {
    mockApi({ error: 'no player with that id' }, 404)
    render(<PlayerPage id={999} />)
    expect(await screen.findByRole('heading', { level: 1, name: 'Player not found' })).toBeInTheDocument()
    expect(screen.getByRole('alert')).toHaveTextContent('We couldn’t find that player.')
  })
})
