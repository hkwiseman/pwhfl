// Copyright 2026 Harrison Kyle Wiseman
// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0

import { fireEvent, render, screen, within } from '@testing-library/react'
import { afterEach, describe, expect, it, vi } from 'vitest'
import { route } from '../App'
import { story } from '../api/news.test'
import { NewsPage } from './NewsPage'

function mockNews(pages: Record<string, unknown>, status = 200) {
  const fn = vi.fn((url: string) => Promise.resolve(new Response(JSON.stringify(pages[url] ?? { error: 'x' }), { status })))
  vi.stubGlobal('fetch', fn)
  return fn
}

afterEach(() => vi.unstubAllGlobals())

describe('route', () => {
  it('sends /news to the news page', () => {
    expect(route('/news').type).toBe(NewsPage)
    expect(route('/news/').type).toBe(NewsPage)
  })
})

describe('NewsPage', () => {
  it('shows each story as a link to the publisher with its source, tags and teaser', async () => {
    mockNews({
      '/api/news': {
        stories: [
          story(),
          story({ id: 8, title: 'Frost highlights', kind: 'highlight', videoId: 'abcdefghijk', teaser: 'Every goal', players: [], teams: [] }),
        ],
        next: null,
      },
    })
    render(<NewsPage />)
    expect(screen.getByRole('status')).toHaveTextContent('Loading the news…')

    const first = await screen.findByRole('article', { name: /Victoire sign forward/ })
    const link = within(first).getByRole('link', { name: 'Victoire sign forward (on thepwhl.com)' })
    expect(link).toHaveAttribute('href', 'https://www.thepwhl.com/en/news/7')
    expect(link).toHaveAttribute('rel', 'noopener noreferrer')
    expect(within(first).getByText('PWHL')).toBeInTheDocument()
    expect(within(first).getByRole('img', { name: 'Montréal Victoire' })).toBeInTheDocument()
    expect(within(first).getByText('Marie-Philip Poulin')).toBeInTheDocument()
    expect(first.querySelector('time')).toHaveAttribute('datetime', '2026-12-13T14:00:00Z')

    const second = screen.getByRole('article', { name: /Frost highlights/ })
    expect(within(second).getByText('Every goal')).toBeInTheDocument()
    expect(screen.queryByRole('button', { name: 'More stories' })).toBeNull()
  })

  it('loads the next page and skips stories it already shows', async () => {
    const fetchFn = mockNews({
      '/api/news': { stories: [story()], next: '2026-12-13T14:00:00Z_7' },
      '/api/news?before=2026-12-13T14%3A00%3A00Z_7': {
        stories: [story(), story({ id: 6, title: 'Older story' })],
        next: null,
      },
    })
    render(<NewsPage />)
    fireEvent.click(await screen.findByRole('button', { name: 'More stories' }))
    expect(await screen.findByRole('article', { name: /Older story/ })).toBeInTheDocument()
    expect(screen.getAllByRole('article')).toHaveLength(2)
    expect(fetchFn).toHaveBeenCalledTimes(2)
    expect(screen.queryByRole('button', { name: 'More stories' })).toBeNull()
  })

  it('explains an empty list', async () => {
    mockNews({ '/api/news': { stories: [], next: null } })
    render(<NewsPage />)
    expect(await screen.findByText(/No headlines yet/)).toBeInTheDocument()
  })

  it('says so when the news fails to load or is malformed', async () => {
    mockNews({ '/api/news': { stories: [story({ url: 'javascript:alert(1)' })], next: null } })
    render(<NewsPage />)
    expect(await screen.findByRole('alert')).toHaveTextContent("The news couldn’t be loaded")
    expect(screen.queryByRole('link', { name: /Victoire/ })).toBeNull()
  })
})
