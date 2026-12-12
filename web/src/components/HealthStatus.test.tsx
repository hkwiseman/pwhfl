import { render, screen } from '@testing-library/react'
import { describe, expect, it, vi } from 'vitest'
import { HealthStatus } from './HealthStatus'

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
})
