// Copyright 2026 Harrison Kyle Wiseman
// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0

import { describe, expect, it, vi } from 'vitest'
import { fetchHealth, parseHealth } from './health'

function jsonResponse(status: number, body: unknown): Response {
  return new Response(JSON.stringify(body), {
    status,
    headers: { 'Content-Type': 'application/json' },
  })
}

describe('parseHealth', () => {
  it('accepts a healthy body', () => {
    expect(parseHealth({ status: 'ok', database: 'ok' })).toEqual({ status: 'ok', database: 'ok' })
  })

  it('accepts a degraded body', () => {
    expect(parseHealth({ status: 'degraded', database: 'unavailable' })).toEqual({
      status: 'degraded',
      database: 'unavailable',
    })
  })

  it('drops fields we do not know about', () => {
    expect(parseHealth({ status: 'ok', database: 'ok', extra: 1 })).toEqual({
      status: 'ok',
      database: 'ok',
    })
  })

  it.each([
    ['null', null],
    ['a string', 'ok'],
    ['an array', []],
    ['a missing database field', { status: 'ok' }],
    ['an unknown status', { status: 'great', database: 'ok' }],
    ['a wrong type', { status: 'ok', database: true }],
  ])('rejects %s', (_label, body) => {
    expect(parseHealth(body)).toBeNull()
  })
})

describe('fetchHealth', () => {
  it('returns health for a 200', async () => {
    const fetchFn = vi.fn().mockResolvedValue(jsonResponse(200, { status: 'ok', database: 'ok' }))
    await expect(fetchHealth(undefined, fetchFn)).resolves.toEqual({
      kind: 'ok',
      health: { status: 'ok', database: 'ok' },
    })
    expect(fetchFn).toHaveBeenCalledWith('/api/health', expect.anything())
  })

  it('reads the body of a 503 so we can show which part is down', async () => {
    const fetchFn = vi
      .fn()
      .mockResolvedValue(jsonResponse(503, { status: 'degraded', database: 'unavailable' }))
    await expect(fetchHealth(undefined, fetchFn)).resolves.toEqual({
      kind: 'ok',
      health: { status: 'degraded', database: 'unavailable' },
    })
  })

  it('reports unreachable on a network error', async () => {
    const fetchFn = vi.fn().mockRejectedValue(new TypeError('Failed to fetch'))
    await expect(fetchHealth(undefined, fetchFn)).resolves.toEqual({ kind: 'unreachable' })
  })

  it('reports unreachable on an unexpected status, such as a proxy 502', async () => {
    const fetchFn = vi.fn().mockResolvedValue(new Response('Bad Gateway', { status: 502 }))
    await expect(fetchHealth(undefined, fetchFn)).resolves.toEqual({ kind: 'unreachable' })
  })

  it('reports invalid when the body is not JSON', async () => {
    const fetchFn = vi.fn().mockResolvedValue(new Response('<html>', { status: 200 }))
    await expect(fetchHealth(undefined, fetchFn)).resolves.toEqual({ kind: 'invalid' })
  })

  it('reports unreachable when the API takes too long', async () => {
    // A fetch that only settles when its signal aborts, like a hung server.
    const fetchFn = vi.fn(
      (_url: RequestInfo | URL, init?: RequestInit) =>
        new Promise<Response>((_resolve, reject) => {
          init?.signal?.addEventListener('abort', () => reject(init.signal?.reason))
        }),
    )
    await expect(fetchHealth(undefined, fetchFn, 20)).resolves.toEqual({ kind: 'unreachable' })
  })

  it('throws when the caller cancels, so stale results are dropped', async () => {
    const controller = new AbortController()
    const fetchFn = vi.fn(
      (_url: RequestInfo | URL, init?: RequestInit) =>
        new Promise<Response>((_resolve, reject) => {
          init?.signal?.addEventListener('abort', () => reject(init.signal?.reason))
        }),
    )
    const pending = fetchHealth(controller.signal, fetchFn)
    controller.abort()
    await expect(pending).rejects.toThrow()
  })

  it('throws when the caller cancels while the body is being read', async () => {
    const controller = new AbortController()
    const res = new Response('{}', { status: 200 })
    vi.spyOn(res, 'json').mockImplementation(() => {
      controller.abort()
      return Promise.reject(new DOMException('aborted', 'AbortError'))
    })
    const fetchFn = vi.fn().mockResolvedValue(res)
    await expect(fetchHealth(controller.signal, fetchFn)).rejects.toThrow()
  })

  it('reports unreachable when the body takes too long to arrive', async () => {
    const res = new Response('{}', { status: 200 })
    vi.spyOn(res, 'json').mockImplementation(
      () => new Promise((_resolve, reject) => setTimeout(() => reject(new Error('timed out')), 50)),
    )
    const fetchFn = vi.fn().mockResolvedValue(res)
    await expect(fetchHealth(undefined, fetchFn, 10)).resolves.toEqual({ kind: 'unreachable' })
  })

  it('reports invalid when the JSON has the wrong shape', async () => {
    const fetchFn = vi.fn().mockResolvedValue(jsonResponse(200, { healthy: true }))
    await expect(fetchHealth(undefined, fetchFn)).resolves.toEqual({ kind: 'invalid' })
  })
})
