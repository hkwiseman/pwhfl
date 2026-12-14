// Copyright 2026 Harrison Kyle Wiseman
// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0

// Shared by the API clients: one way to fetch JSON, with a timeout, and
// small type checks for validating response bodies field by field.

export type Result<T> = { kind: 'ok'; data: T } | { kind: 'not-found' } | { kind: 'unreachable' } | { kind: 'invalid' }

export type Obj = Record<string, unknown>
export const isObj = (v: unknown): v is Obj => typeof v === 'object' && v !== null && !Array.isArray(v)
export const isStr = (v: unknown): v is string => typeof v === 'string'
export const isId = (v: unknown): v is number => typeof v === 'number' && Number.isInteger(v) && v > 0

/** Parses every item, or returns null if any item is bad. */
export function all<T>(v: unknown, parse: (item: unknown) => T | null): T[] | null {
  if (!Array.isArray(v)) return null
  const out: T[] = []
  for (const item of v) {
    const parsed = parse(item)
    if (parsed === null) return null
    out.push(parsed)
  }
  return out
}

export const TIMEOUT_MS = 8_000

export async function getJson<T>(
  url: string,
  parse: (body: unknown) => T | null,
  signal: AbortSignal | undefined,
  fetchFn: typeof fetch,
): Promise<Result<T>> {
  const timeout = AbortSignal.timeout(TIMEOUT_MS)
  const combined = signal ? AbortSignal.any([signal, timeout]) : timeout
  let res: Response
  try {
    res = await fetchFn(url, { signal: combined, headers: { Accept: 'application/json' } })
  } catch (err) {
    if (signal?.aborted) throw err
    return { kind: 'unreachable' }
  }
  if (res.status === 404) return { kind: 'not-found' }
  if (!res.ok) return { kind: 'unreachable' }
  let body: unknown
  try {
    body = await res.json()
  } catch (err) {
    if (signal?.aborted) throw err
    if (timeout.aborted) return { kind: 'unreachable' }
    return { kind: 'invalid' }
  }
  const data = parse(body)
  return data ? { kind: 'ok', data } : { kind: 'invalid' }
}
