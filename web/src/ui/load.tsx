// Copyright 2026 Harrison Kyle Wiseman
// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0

// Loading API data into a page, and the status line shown while it loads
// or when it fails. Shared by every page that reads the API.

import { useEffect, useState } from 'react'
import type { Result } from '../api/http'

export type Load<T> = Result<T> | { kind: 'loading' }

/** Loads with `fetcher` and cancels the request if the page changes first. */
export function useLoad<T>(fetcher: (signal: AbortSignal) => Promise<Result<T>>, key: string): Load<T> {
  const [state, setState] = useState<{ key: string; result: Load<T> }>({ key, result: { kind: 'loading' } })
  useEffect(() => {
    const controller = new AbortController()
    fetcher(controller.signal).then(
      (result) => setState({ key, result }),
      () => {}, // aborted because the page changed; nothing to show
    )
    return () => controller.abort()
    // `fetcher` is rebuilt each render; `key` says when it really changed.
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [key])
  return state.key === key ? state.result : { kind: 'loading' }
}

/** A polite status line for loading and error states. */
export function Status({ load, what }: { load: Load<unknown>; what: string }) {
  if (load.kind === 'loading') return <p role="status">Loading {what}…</p>
  if (load.kind === 'not-found') return <p role="alert">We couldn&rsquo;t find {what}.</p>
  return (
    <p role="alert">
      {what[0]!.toUpperCase() + what.slice(1)} couldn&rsquo;t be loaded right now. Please try again in a minute.
    </p>
  )
}
