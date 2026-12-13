// Copyright 2026 Harrison Kyle Wiseman
// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0

import { act, render, screen } from '@testing-library/react'
import { describe, expect, it, vi } from 'vitest'
import { HealthStatus, REFRESH_MS } from './HealthStatus'

function mockFetch(impl: () => Promise<Response>) {
  vi.stubGlobal('fetch', vi.fn(impl))
}

function json(status: number, body: unknown) {
  return Promise.resolve(new Response(JSON.stringify(body), { status }))
}

describe('HealthStatus', () => {
  it('shows a loading message first', () => {
    mockFetch(() => new Promise(() => {}))
    render(<HealthStatus />)
    expect(screen.getByRole('status')).toHaveTextContent('Checking…')
  })

  it('shows API and database up', async () => {
    mockFetch(() => json(200, { status: 'ok', database: 'ok' }))
    render(<HealthStatus />)
    const db = await screen.findByText('Database')
    expect(db.nextElementSibling).toHaveTextContent('Up')
  })

  it('shows the database down when the API reports it', async () => {
    mockFetch(() => json(503, { status: 'degraded', database: 'unavailable' }))
    render(<HealthStatus />)
    const db = await screen.findByText('Database')
    expect(db.nextElementSibling).toHaveTextContent('Down')
  })

  it('says when the API is not responding', async () => {
    mockFetch(() => Promise.reject(new TypeError('Failed to fetch')))
    render(<HealthStatus />)
    expect(await screen.findByText('The API is not responding.')).toBeInTheDocument()
  })

  it('has a labelled section for assistive tech', () => {
    mockFetch(() => new Promise(() => {}))
    render(<HealthStatus />)
    expect(screen.getByRole('region', { name: 'System status' })).toBeInTheDocument()
  })

  it('checks again later, so an early failure does not stick', async () => {
    vi.useFakeTimers()
    try {
      const fetchFn = vi
        .fn()
        .mockImplementationOnce(() => Promise.reject(new TypeError('Failed to fetch')))
        .mockImplementation(() => json(200, { status: 'ok', database: 'ok' }))
      vi.stubGlobal('fetch', fetchFn)
      render(<HealthStatus />)

      await act(() => vi.advanceTimersByTimeAsync(0))
      expect(screen.getByRole('status')).toHaveTextContent('The API is not responding.')

      await act(() => vi.advanceTimersByTimeAsync(REFRESH_MS))
      expect(screen.getByText('Database').nextElementSibling).toHaveTextContent('Up')
      expect(fetchFn).toHaveBeenCalledTimes(2)
    } finally {
      vi.useRealTimers()
    }
  })

  it('stops checking once it is removed from the page', async () => {
    vi.useFakeTimers()
    try {
      let resolveFirst: (r: Response) => void = () => {}
      const fetchFn = vi
        .fn()
        .mockImplementationOnce(() => new Promise<Response>((resolve) => (resolveFirst = resolve)))
        .mockImplementation(() => json(200, { status: 'ok', database: 'ok' }))
      vi.stubGlobal('fetch', fetchFn)
      const { unmount } = render(<HealthStatus />)

      unmount()
      // The in-flight request finishes after unmount; nothing should follow.
      await act(async () => {
        resolveFirst(new Response(JSON.stringify({ status: 'ok', database: 'ok' }), { status: 200 }))
      })
      await act(() => vi.advanceTimersByTimeAsync(REFRESH_MS * 3))
      expect(fetchFn).toHaveBeenCalledTimes(1)
    } finally {
      vi.useRealTimers()
    }
  })

  it('never starts a new check while one is still running', async () => {
    vi.useFakeTimers()
    try {
      let resolveFirst: (r: Response) => void = () => {}
      const fetchFn = vi
        .fn()
        .mockImplementationOnce(
          () => new Promise<Response>((resolve) => (resolveFirst = resolve)),
        )
        .mockImplementation(() => json(200, { status: 'ok', database: 'ok' }))
      vi.stubGlobal('fetch', fetchFn)
      render(<HealthStatus />)

      // Well past the refresh interval, but the first request hasn't finished.
      await act(() => vi.advanceTimersByTimeAsync(REFRESH_MS * 3))
      expect(fetchFn).toHaveBeenCalledTimes(1)

      // When it finishes, its result shows and the next check is scheduled.
      await act(async () => {
        resolveFirst(
          new Response(JSON.stringify({ status: 'degraded', database: 'unavailable' }), {
            status: 503,
          }),
        )
      })
      expect(screen.getByText('Database').nextElementSibling).toHaveTextContent('Down')

      await act(() => vi.advanceTimersByTimeAsync(REFRESH_MS))
      expect(fetchFn).toHaveBeenCalledTimes(2)
      expect(screen.getByText('Database').nextElementSibling).toHaveTextContent('Up')
    } finally {
      vi.useRealTimers()
    }
  })
})
