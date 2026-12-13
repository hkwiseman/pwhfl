// Copyright 2026 Harrison Kyle Wiseman
// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0

// Client for the Go API's GET /api/health endpoint.
//
// We check the response shape ourselves instead of trusting it, so a bad or
// unexpected response shows up as a clear error rather than as wrong data.

export type ComponentStatus = 'ok' | 'unavailable'

export type Health = {
  status: 'ok' | 'degraded'
  database: ComponentStatus
}

export type HealthResult =
  | { kind: 'ok'; health: Health }
  | { kind: 'unreachable' }
  | { kind: 'invalid' }

/** Returns the body as Health if it has exactly the fields we expect. */
export function parseHealth(body: unknown): Health | null {
  if (typeof body !== 'object' || body === null) return null
  const { status, database } = body as Record<string, unknown>
  if (status !== 'ok' && status !== 'degraded') return null
  if (database !== 'ok' && database !== 'unavailable') return null
  return { status, database }
}

/** How long to wait for the API before calling it unreachable. */
export const HEALTH_TIMEOUT_MS = 5_000

/**
 * Asks the API for its health. The API answers 503 when the database is down
 * but still sends a valid body, so we read the body for both 200 and 503.
 *
 * `signal` cancels the request (for example when the page unmounts) and makes
 * this throw. A request that takes longer than HEALTH_TIMEOUT_MS is reported
 * as unreachable instead.
 */
export async function fetchHealth(
  signal?: AbortSignal,
  fetchFn: typeof fetch = fetch,
  timeoutMs: number = HEALTH_TIMEOUT_MS,
): Promise<HealthResult> {
  const timeout = AbortSignal.timeout(timeoutMs)
  const combined = signal ? AbortSignal.any([signal, timeout]) : timeout

  let res: Response
  try {
    res = await fetchFn('/api/health', {
      signal: combined,
      headers: { Accept: 'application/json' },
    })
  } catch (err) {
    if (signal?.aborted) throw err
    return { kind: 'unreachable' }
  }

  if (res.status !== 200 && res.status !== 503) return { kind: 'unreachable' }

  let body: unknown
  try {
    body = await res.json()
  } catch (err) {
    // The signal also cancels reading the body, so tell the cases apart.
    if (signal?.aborted) throw err
    if (timeout.aborted) return { kind: 'unreachable' }
    return { kind: 'invalid' }
  }
  const health = parseHealth(body)
  return health ? { kind: 'ok', health } : { kind: 'invalid' }
}
