// Copyright 2026 Harrison Kyle Wiseman
// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0

import { fireEvent, render, screen, within } from '@testing-library/react'
import { afterEach, describe, expect, it, vi } from 'vitest'
import { route } from '../App'
import { SchedulePage } from './SchedulePage'
import { StandingsPage } from './StandingsPage'

const MTL = { code: 'MTL', name: 'Montréal Victoire' }
const SJ = { code: 'SJ', name: 'San Jose Sea Lions' }
const BOS = { code: 'BOS', name: 'Boston Fleet' }
const OTT = { code: 'OTT', name: 'Ottawa Charge' }

const base = { timeTbd: false, overtime: false, shootout: false, takeover: false, venue: '' }
const games = [
  // Final, from the saved 2026-27 schedule (game 379, 2 pm Eastern).
  { ...base, id: 379, start: '2026-12-12T19:00:00Z', home: MTL, visitor: SJ, homeGoals: 3, visitorGoals: 2, state: 'final', statusText: 'Final OT', overtime: true },
  { ...base, id: 380, start: '2026-12-13T00:00:00Z', home: BOS, visitor: OTT, homeGoals: null, visitorGoals: null, state: 'scheduled', statusText: '7:00 pm EST' },
  { ...base, id: 404, start: '2027-01-02T17:00:00Z', home: BOS, visitor: OTT, homeGoals: null, visitorGoals: null, state: 'scheduled', statusText: '12:00 pm EST', takeover: true, venue: 'Capital One Arena | Washington' },
]

const row = (rank: number, team: object, rw: number, otw: number, sow: number, otl: number, sol: number, l: number, gf: number, ga: number) => ({
  rank, team, gp: rw + otw + sow + otl + sol + l, regulationWins: rw, overtimeWins: otw, shootoutWins: sow,
  overtimeLosses: otl, shootoutLosses: sol, losses: l, points: 3 * rw + 2 * (otw + sow) + otl + sol, goalsFor: gf, goalsAgainst: ga,
})
const standings = {
  season: 11,
  league: {
    name: 'League',
    rows: [row(1, MTL, 1, 0, 0, 0, 0, 0, 3, 2), row(2, BOS, 0, 1, 0, 0, 0, 0, 2, 1), row(3, SJ, 0, 0, 0, 1, 0, 0, 2, 3), row(4, OTT, 0, 0, 0, 0, 0, 1, 1, 2)],
  },
  conferences: [
    { name: 'Eastern Conference', rows: [row(1, MTL, 1, 0, 0, 0, 0, 0, 3, 2), row(2, BOS, 0, 1, 0, 0, 0, 0, 2, 1), row(3, OTT, 0, 0, 0, 0, 0, 1, 1, 2)] },
    { name: 'Western Conference', rows: [row(1, SJ, 0, 0, 0, 1, 0, 0, 2, 3)] },
  ],
}

function mockApi(status = 200, body: unknown = undefined) {
  vi.stubGlobal(
    'fetch',
    vi.fn((url: string) => {
      const data = body ?? (url.startsWith('/api/standings') ? standings : { season: 11, games })
      return Promise.resolve(new Response(JSON.stringify(data), { status }))
    }),
  )
}

afterEach(() => vi.unstubAllGlobals())

describe('route', () => {
  it('sends /scores to the schedule and /scores/standings to the standings', () => {
    expect(route('/scores', '?month=2027-01').type).toBe(SchedulePage)
    expect(route('/scores', '?month=2027-01').props).toEqual({ search: '?month=2027-01' })
    expect(route('/scores/standings').type).toBe(StandingsPage)
  })
})

describe('SchedulePage', () => {
  const ET = 'America/Toronto'
  const dec12 = new Date('2026-12-12T15:00:00Z')

  it('shows this month’s games by day, with results and start times', async () => {
    mockApi()
    render(<SchedulePage timeZone={ET} today={dec12} />)
    expect(screen.getByRole('status')).toHaveTextContent('Loading the schedule…')

    const today = await screen.findByRole('region', { name: /^Today · Saturday, December 12$/ })
    const items = within(today).getAllByRole('listitem')
    expect(items).toHaveLength(2)
    expect(items[0]).toHaveTextContent('San Jose Sea Lions 2, Montréal Victoire 3, final, in overtime.')
    expect(items[0]).toHaveTextContent('Final/OT')
    expect(items[1]).toHaveTextContent('Ottawa Charge at Boston Fleet, 7:00 PM EST.')
    // January's Takeover Tour game isn't on December's page.
    expect(screen.queryByText(/Takeover Tour/)).toBeNull()

    const months = screen.getByRole('navigation', { name: 'Months' })
    expect(within(months).getByRole('link', { name: 'Dec' })).toHaveAttribute('aria-current', 'page')
    expect(within(months).getByRole('link', { name: 'Jan' })).toHaveAttribute('href', '/scores?month=2027-01')
  })

  it('shows the asked-for month and marks Takeover Tour games', async () => {
    mockApi()
    render(<SchedulePage search="?month=2027-01" timeZone={ET} today={dec12} />)
    expect(await screen.findByText('Takeover Tour · Capital One Arena, Washington')).toBeInTheDocument()
    expect(screen.getByRole('region', { name: 'Saturday, January 2' })).toBeInTheDocument()
  })

  it('filters to one team and keeps that in the month links', async () => {
    mockApi()
    render(<SchedulePage timeZone={ET} today={dec12} />)
    const select = await screen.findByLabelText('Team')
    fireEvent.change(select, { target: { value: 'MTL' } })
    const today = screen.getByRole('region', { name: /Today/ })
    expect(within(today).getAllByRole('listitem')).toHaveLength(1)
    const months = screen.getByRole('navigation', { name: 'Months' })
    expect(within(months).getByRole('link', { name: 'Jan' })).toHaveAttribute('href', '/scores?month=2027-01&team=MTL')
    expect(window.location.search).toBe('?team=MTL')
    window.history.replaceState(null, '', '/')
  })

  it('says when the schedule hasn’t been imported', async () => {
    mockApi(404, { error: 'no schedule' })
    render(<SchedulePage timeZone={ET} today={dec12} />)
    expect(await screen.findByRole('alert')).toHaveTextContent('We couldn’t find a schedule for this season.')
  })

  it('refuses a response that doesn’t add up', async () => {
    mockApi(200, { season: 11, games: [{ ...games[0], homeGoals: 2 }] }) // a tied final
    render(<SchedulePage timeZone={ET} today={dec12} />)
    expect(await screen.findByRole('alert')).toHaveTextContent('The schedule couldn’t be loaded right now.')
  })
})

describe('StandingsPage', () => {
  it('shows each conference in league order with the league’s columns', async () => {
    mockApi()
    render(<StandingsPage />)
    const east = await screen.findByRole('region', { name: 'Eastern Conference' })
    const rows = within(east).getAllByRole('row').slice(1)
    // The chip is hidden from screen readers, so each team is named once.
    const names = ['Montréal Victoire', 'Boston Fleet', 'Ottawa Charge']
    rows.forEach((r, i) => {
      expect(within(r).getByRole('rowheader')).toHaveAccessibleName(new RegExp(`^${i + 1}\\s*${names[i]}$`))
    })
    // Boston: one overtime win -> OTW 1, 2 points, +1.
    const bos = within(rows[1]!).getAllByRole('cell').map((c) => c.textContent)
    expect(bos).toEqual(['1', '0', '1', '0', '0', '2', '2', '1', '+1'])
    expect(screen.getByRole('region', { name: 'Western Conference' })).toBeInTheDocument()
    expect(screen.queryByRole('region', { name: 'League' })).toBeNull()
  })

  it('shows the whole league with ?view=league', async () => {
    mockApi()
    render(<StandingsPage search="?view=league" />)
    const league = await screen.findByRole('region', { name: 'League' })
    expect(within(league).getAllByRole('row')).toHaveLength(5)
    expect(screen.getByRole('link', { name: 'League' })).toHaveAttribute('aria-current', 'page')
  })

  it('shows one table, with no view switch, for a season without conferences', async () => {
    mockApi(200, { ...standings, conferences: [] })
    render(<StandingsPage />)
    expect(await screen.findByRole('region', { name: 'League' })).toBeInTheDocument()
    expect(screen.queryByRole('navigation', { name: 'Standings view' })).toBeNull()
  })

  it('refuses points that don’t match the results', async () => {
    const bad = structuredClone(standings)
    bad.league.rows[0]!.points = 4
    mockApi(200, bad)
    render(<StandingsPage />)
    expect(await screen.findByRole('alert')).toHaveTextContent('The standings couldn’t be loaded right now.')
  })
})
