// Copyright 2026 Harrison Kyle Wiseman
// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0

import { act, fireEvent, render, screen, within } from '@testing-library/react'
import { afterEach, describe, expect, it, vi } from 'vitest'
import { route } from '../App'
import { LeadersPage, leadersView } from './LeadersPage'

const skater = (id: number, first: string, last: string, position: string, teams: string[], fp: number, gp = 30) => ({
  id, firstName: first, lastName: last, position, teams,
  gp, g: 10, a: 12, ppp: 3, shp: 0, sog: 80, blk: 15, hit: 10, fow: 0, pim: 6, hatTricks: 0,
  fp, fpPerGame: Math.round((fp / gp) * 100) / 100,
})
const body = {
  season: 8,
  // Deliberately not in points order: the table sorts by FP itself.
  skaters: [
    skater(21, 'Taylor', 'Fox', 'C', ['MIN'], 352.6),
    skater(23, 'Kelly', 'Pannek', 'C', ['MIN'], 397.6),
    skater(44, 'Ella', 'Shelton', 'D', ['TOR', 'MIN'], 200.4, 28),
  ],
  goalies: [
    { id: 28, firstName: 'Ann-Renée', lastName: 'Desbiens', teams: ['MTL'], gp: 25, gs: 25, w: 19, l: 4, otl: 2, so: 7, sv: 600, ga: 28, g: 0, a: 0, pim: 0, fp: 273.6, fpPerGame: 10.94 },
    { id: 22, firstName: 'Aerin', lastName: 'Frankel', teams: ['BOS'], gp: 26, gs: 26, w: 19, l: 5, otl: 2, so: 8, sv: 700, ga: 35, g: 0, a: 0, pim: 0, fp: 279.3, fpPerGame: 10.74 },
  ],
}

function mockApi(status = 200, payload: unknown = body) {
  const fetchFn = vi.fn(() => Promise.resolve(new Response(JSON.stringify(payload), { status })))
  vi.stubGlobal('fetch', fetchFn)
  return fetchFn
}

afterEach(() => {
  vi.unstubAllGlobals()
  window.history.replaceState(null, '', '/')
})

const names = (table: HTMLElement) =>
  within(table)
    .getAllByRole('rowheader')
    .map((cell) => within(cell).getByRole('button').querySelector('.player-cell__name')?.textContent)

describe('route', () => {
  it('sends leader URLs to the leaders page', () => {
    expect(route('/leaders').props).toEqual({ view: 'skaters' })
    expect(route('/leaders/').props).toEqual({ view: 'skaters' })
    expect(route('/leaders/goalies').props).toEqual({ view: 'goalies' })
    expect(route('/leaders/goalies/').props).toEqual({ view: 'goalies' })
    expect(route('/leaders/other').type).not.toBe(LeadersPage)
    expect(leadersView('/leaders//')).toBeNull()
    expect(leadersView('/')).toBeNull()
  })
})

describe('LeadersPage', () => {
  it('lists skaters by fantasy points, most first', async () => {
    const fetchFn = mockApi()
    render(<LeadersPage view="skaters" />)
    expect(fetchFn).toHaveBeenCalledWith('/api/leaders?season=8', expect.anything())
    expect(screen.getByRole('heading', { level: 1 })).toHaveTextContent('Fantasy leaders')
    expect(screen.getByText('2025–26 regular season, standard scoring.')).toBeInTheDocument()

    const table = await screen.findByRole('table', { name: /2025–26 skaters by fantasy points/ })
    await within(table).findByText('Kelly Pannek')
    expect(names(table)).toEqual(['Kelly Pannek', 'Taylor Fox', 'Ella Shelton'])
    expect(within(table).getByRole('columnheader', { name: 'FP' })).toHaveAttribute('aria-sort', 'descending')
    expect(within(table).getByText('397.6')).toBeInTheDocument()
    expect(within(table).getByText('D · TOR, MIN')).toBeInTheDocument()
    expect(screen.getByRole('link', { name: 'Skaters' })).toHaveAttribute('aria-current', 'page')
    expect(document.title).toBe('Skater leaders · PWHL Fantasy')
  })

  it('sorts by another column and says so', async () => {
    mockApi()
    render(<LeadersPage view="skaters" />)
    const table = await screen.findByRole('table')
    await within(table).findByText('Kelly Pannek')
    fireEvent.click(within(table).getByRole('button', { name: 'FP/G' }))
    expect(names(table)).toEqual(['Kelly Pannek', 'Taylor Fox', 'Ella Shelton'])
    fireEvent.click(within(table).getByRole('button', { name: 'FP/G' }))
    expect(names(table)).toEqual(['Ella Shelton', 'Taylor Fox', 'Kelly Pannek'])
    expect(screen.getByText('Sorted by Fantasy points per game, ascending')).toBeInTheDocument()
  })

  it('shows goalies on the goalies view', async () => {
    mockApi()
    render(<LeadersPage view="goalies" />)
    const table = await screen.findByRole('table', { name: /goalies by fantasy points/ })
    await within(table).findByText('Aerin Frankel')
    expect(names(table)).toEqual(['Aerin Frankel', 'Ann-Renée Desbiens'])
    expect(within(table).getByText('19–5–2')).toBeInTheDocument()
    expect(within(table).getByText('.952')).toBeInTheDocument() // 700 / 735
    expect(screen.getByRole('link', { name: 'Goalies' })).toHaveAttribute('aria-current', 'page')
  })

  it('opens the player card from a name', async () => {
    mockApi()
    HTMLDialogElement.prototype.showModal ??= function (this: HTMLDialogElement) {
      this.open = true
    }
    render(<LeadersPage view="skaters" />)
    fireEvent.click(await screen.findByRole('button', { name: /Ella Shelton/ }))
    const card = await screen.findByRole('dialog', { hidden: true })
    expect(card).toHaveTextContent('Defense · Toronto Sceptres, then Minnesota Frost')
    expect(card).toHaveTextContent('200.4')
  })

  it('explains when the leaders cannot be loaded', async () => {
    mockApi(500, { error: 'something went wrong' })
    render(<LeadersPage view="skaters" />)
    expect(await screen.findByRole('alert')).toHaveTextContent('The 2025–26 leaders couldn’t be loaded right now')
    expect(screen.queryByRole('table')).not.toBeInTheDocument()
  })

  it('says when the season has no games', async () => {
    mockApi(404, { error: 'no games have been imported for that season' })
    render(<LeadersPage view="skaters" />)
    expect(await screen.findByRole('alert')).toHaveTextContent('We couldn’t find the 2025–26 leaders.')
  })

  it('switches to goalies in place, without loading the page again', async () => {
    const fetchFn = mockApi()
    window.history.replaceState(null, '', '/leaders')
    render(<LeadersPage view="skaters" />)
    await screen.findByText('Kelly Pannek')

    const goalies = screen.getByRole('link', { name: 'Goalies' })
    // fireEvent returns false when the click's default (following the link) was prevented.
    expect(fireEvent.click(goalies)).toBe(false)
    const table = screen.getByRole('table', { name: /goalies by fantasy points/ })
    expect(names(table)).toEqual(['Aerin Frankel', 'Ann-Renée Desbiens'])
    expect(window.location.pathname).toBe('/leaders/goalies')
    expect(goalies).toHaveAttribute('aria-current', 'page')
    expect(screen.getByRole('link', { name: 'Skaters' })).not.toHaveAttribute('aria-current')
    expect(document.title).toBe('Goalie leaders · PWHL Fantasy')
    expect(fetchFn).toHaveBeenCalledTimes(1)
  })

  it('follows Back and Forward between the views', async () => {
    mockApi()
    window.history.replaceState(null, '', '/leaders')
    render(<LeadersPage view="skaters" />)
    await screen.findByText('Kelly Pannek')
    fireEvent.click(screen.getByRole('link', { name: 'Goalies' }))
    expect(screen.getByRole('table', { name: /goalies/ })).toBeInTheDocument()

    // What the browser does on Back: change the URL, then fire popstate.
    window.history.replaceState(null, '', '/leaders')
    act(() => {
      window.dispatchEvent(new PopStateEvent('popstate'))
    })
    expect(screen.getByRole('table', { name: /skaters/ })).toBeInTheDocument()
    expect(screen.getByRole('link', { name: 'Skaters' })).toHaveAttribute('aria-current', 'page')
  })

  it('leaves modified clicks to the browser, for new tabs', async () => {
    mockApi()
    window.history.replaceState(null, '', '/leaders')
    render(<LeadersPage view="skaters" />)
    await screen.findByText('Kelly Pannek')
    const goalies = screen.getByRole('link', { name: 'Goalies' })
    expect(fireEvent.click(goalies, { ctrlKey: true })).toBe(true)
    expect(fireEvent.click(goalies, { metaKey: true })).toBe(true)
    expect(fireEvent.click(goalies, { button: 1 })).toBe(true)
    expect(window.location.pathname).toBe('/leaders')
    expect(screen.getByRole('table', { name: /skaters/ })).toBeInTheDocument()
  })

  it('starts each view with a fresh table, sorted by fantasy points', async () => {
    mockApi()
    window.history.replaceState(null, '', '/leaders')
    render(<LeadersPage view="skaters" />)
    const skaters = await screen.findByRole('table', { name: /skaters/ })
    await within(skaters).findByText('Kelly Pannek')
    fireEvent.click(within(skaters).getByRole('button', { name: 'G' })) // goals: skaters only
    expect(screen.getByText(/Sorted by Goals/)).toBeInTheDocument()

    fireEvent.click(screen.getByRole('link', { name: 'Goalies' }))
    const goalies = screen.getByRole('table', { name: /goalies/ })
    expect(within(goalies).getByRole('columnheader', { name: 'FP' })).toHaveAttribute('aria-sort', 'descending')
    expect(names(goalies)).toEqual(['Aerin Frankel', 'Ann-Renée Desbiens'])
    expect(screen.queryByText(/Sorted by Goals/)).not.toBeInTheDocument()
  })
})
