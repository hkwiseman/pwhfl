// Copyright 2026 Harrison Kyle Wiseman
// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0

import { render, screen, within } from '@testing-library/react'
import { afterEach, describe, expect, it, vi } from 'vitest'
import { route } from '../App'
import { RostersPage } from './RostersPage'

const mtl = { code: 'MTL', name: 'Montréal Victoire', city: 'Montréal', nickname: 'Victoire', conference: 'Eastern Conference' }
const sea = { code: 'SEA', name: 'Seattle Torrent', city: 'Seattle', nickname: 'Torrent', conference: 'Western Conference' }
const player = (id: number, jersey: string, first: string, last: string, position: string, extra = {}) => ({
  id, firstName: first, lastName: last, jersey, position, shoots: 'L', catches: null,
  birthdate: '1991-03-28', heightIn: 67, rookie: false, ...extra,
})
const roster = {
  season: 11,
  team: mtl,
  players: [
    player(31, '29', 'Marie-Philip', 'Poulin', 'C'),
    player(28, '35', 'Ann-Renée', 'Desbiens', 'G', { catches: 'L', heightIn: 70, birthdate: '1994-04-10' }),
    player(400, '2', 'Zoe', 'Uens', 'LD', { rookie: true }),
  ],
  staff: [
    { id: 501, firstName: 'Danièle', lastName: 'Sauvageau', role: 'General Manager' },
    { id: 500, firstName: 'Kori', lastName: 'Cheverie', role: 'Head Coach' },
  ],
}

/** Answers /api/teams and /api/teams/{code}/roster like the Go API. */
function mockApi(rosterStatus = 200, rosterSeason = 11) {
  vi.stubGlobal(
    'fetch',
    vi.fn((url: string) => {
      const body =
        url === '/api/teams'
          ? { season: 11, teams: [mtl, sea] }
          : rosterStatus === 200
            ? { ...roster, season: rosterSeason }
            : { error: 'no such team' }
      const status = url === '/api/teams' ? 200 : rosterStatus
      return Promise.resolve(new Response(JSON.stringify(body), { status }))
    }),
  )
}

afterEach(() => vi.unstubAllGlobals())

describe('route', () => {
  it('sends roster URLs to the roster page', () => {
    expect(route('/rosters').type).toBe(RostersPage)
    expect(route('/rosters/mtl').props).toEqual({ code: 'mtl' })
    expect(route('/rosters/../etc').type).not.toBe(RostersPage)
  })
})

describe('RostersPage', () => {
  it('lists teams by conference, each linking to its roster', async () => {
    mockApi()
    render(<RostersPage />)
    expect(screen.getByRole('status')).toHaveTextContent('Loading the teams…')
    const east = await screen.findByRole('region', { name: 'Eastern Conference' })
    const link = within(east).getByRole('link', { name: /Montréal Victoire/ })
    expect(link).toHaveAttribute('href', '/rosters/MTL')
    expect(screen.getByRole('region', { name: 'Western Conference' })).toHaveTextContent('Seattle Torrent')
  })

  it('leaves out the team links if the two requests got different seasons', async () => {
    mockApi(200, 12)
    render(<RostersPage code="mtl" />)
    expect(await screen.findByRole('heading', { level: 1, name: /Montréal Victoire/ })).toBeInTheDocument()
    // Let both requests settle before checking.
    await new Promise((resolve) => setTimeout(resolve, 0))
    expect(fetch).toHaveBeenCalledTimes(2)
    expect(screen.queryByRole('navigation', { name: 'Teams' })).toBeNull()
  })

  it('shows a team roster grouped by position, without fantasy points', async () => {
    mockApi()
    render(<RostersPage code="mtl" />)
    expect(await screen.findByRole('heading', { level: 1, name: /Montréal Victoire/ })).toBeInTheDocument()
    const table = screen.getByRole('table')
    expect(within(table).getAllByRole('rowheader', { name: /Forwards|Defense|Goalies/ }).map((h) => h.textContent)).toEqual([
      'Forwards',
      'Defense',
      'Goalies',
    ])
    expect(within(table).queryByTitle('Fantasy points per game')).toBeNull()
    expect(within(table).getByTitle('Rookie')).toHaveTextContent('R')
    expect(fetch).toHaveBeenCalledWith('/api/teams/MTL/roster', expect.anything())

    const staff = screen.getByRole('region', { name: 'Coaches and staff' })
    expect(within(staff).getByText('Head Coach').nextElementSibling).toHaveTextContent('Kori Cheverie')

    // The team switcher marks this team as the current page.
    const teams = screen.getByRole('navigation', { name: 'Teams' })
    expect(within(teams).getByRole('link', { name: 'Victoire' })).toHaveAttribute('aria-current', 'page')
  })

  it('opens the player card from a name button', async () => {
    mockApi()
    HTMLDialogElement.prototype.showModal ??= function (this: HTMLDialogElement) {
      this.open = true
    }
    render(<RostersPage code="MTL" />)
    const button = await screen.findByRole('button', { name: 'Ann-Renée Desbiens' })
    button.click()
    const dialog = await screen.findByRole('dialog', { hidden: true })
    expect(dialog).toHaveTextContent('#35 · Goalie · Montréal Victoire')
    expect(dialog).toHaveTextContent('Catches')
  })

  it('says so when the team code is unknown', async () => {
    mockApi(404)
    render(<RostersPage code="XYZ" />)
    expect(await screen.findByRole('alert')).toHaveTextContent('We couldn’t find a team with the code XYZ.')
    expect(screen.getByRole('link', { name: 'All teams' })).toHaveAttribute('href', '/rosters')
  })
})
