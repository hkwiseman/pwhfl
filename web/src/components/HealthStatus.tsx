// Copyright 2026 Harrison Kyle Wiseman
// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0

import { useEffect, useState } from 'react'
import { fetchHealth, type HealthResult } from '../api/health'
import { Card } from '../ui/Card'

type State = { kind: 'loading' } | HealthResult

const LABELS = { ok: 'Up', unavailable: 'Down' } as const

/** How often to re-check, so a failure at startup doesn't stick around. */
export const REFRESH_MS = 15_000

/** Shows whether the API and the database are reachable. */
export function HealthStatus() {
  const [state, setState] = useState<State>({ kind: 'loading' })

  useEffect(() => {
    const controller = new AbortController()
    let timer: ReturnType<typeof setTimeout> | undefined

    // Each check schedules the next one only after it finishes, so two checks
    // never overlap and an older response can't overwrite a newer one.
    // fetchHealth gives up after a few seconds, so a hung request can't stall
    // the loop either.
    const check = async () => {
      let result: HealthResult
      try {
        result = await fetchHealth(controller.signal)
      } catch {
        return // Only an abort reaches here, when the component unmounts.
      }
      // Belt and braces: never touch state or start a timer after unmount.
      if (controller.signal.aborted) return
      setState(result)
      timer = setTimeout(check, REFRESH_MS)
    }
    void check()

    return () => {
      clearTimeout(timer)
      controller.abort()
    }
  }, [])

  return (
    <Card title="System status">
      {/* role="status" makes screen readers announce the result when it loads. */}
      <div role="status">
        <StatusBody state={state} />
      </div>
    </Card>
  )
}

function StatusBody({ state }: { state: State }) {
  switch (state.kind) {
    case 'loading':
      return <p>Checking…</p>
    case 'unreachable':
      return <p className="status-bad">The API is not responding.</p>
    case 'invalid':
      return <p className="status-bad">The API sent a response we could not read.</p>
    case 'ok':
      return (
        <dl className="status-list">
          <dt>API</dt>
          <dd className="status-good">Up</dd>
          <dt>Database</dt>
          <dd className={state.health.database === 'ok' ? 'status-good' : 'status-bad'}>
            {LABELS[state.health.database]}
          </dd>
        </dl>
      )
  }
}
