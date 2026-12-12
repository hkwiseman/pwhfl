import { useEffect, useState } from 'react'
import { fetchHealth, type HealthResult } from '../api/health'

type State = { kind: 'loading' } | HealthResult

const LABELS = { ok: 'Up', unavailable: 'Down' } as const

/** Shows whether the API and the database are reachable. */
export function HealthStatus() {
  const [state, setState] = useState<State>({ kind: 'loading' })

  useEffect(() => {
    const controller = new AbortController()
    fetchHealth(controller.signal)
      .then(setState)
      .catch(() => {
        // Only an abort reaches here, when the component unmounts.
      })
    return () => controller.abort()
  }, [])

  return (
    <section aria-labelledby="health-heading">
      <h2 id="health-heading">System status</h2>
      {/* role="status" makes screen readers announce the result when it loads. */}
      <div role="status">
        <StatusBody state={state} />
      </div>
    </section>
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
