// Copyright 2026 Harrison Kyle Wiseman
// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0

import { useCallback, useEffect, useState, type ReactNode } from 'react'
import { FlowForm } from './FlowForm'
import { getFlow, startFlow, submitFlow, type Flow, type FlowKind, type FlowResult } from './kratos'

type State =
  | { kind: 'loading' }
  | { kind: 'ready'; flow: Flow; version: number }
  | { kind: 'error' }

/** Sends the browser somewhere. Tests replace it. */
export const browser = {
  go(url: string) {
    window.location.assign(url)
  },
}

/** The ?return_to= to pass on, if it's a path on this site. */
function returnTo(search: string): string | null {
  const value = new URLSearchParams(search).get('return_to')
  if (!value?.startsWith('/') || value.startsWith('//')) return null
  return window.location.origin + value
}

/** What a page gets to draw a ready flow its own way (the account page). */
export type FlowView = {
  flow: Flow
  /** Changes with each flow Kratos sends; use it in keys to reset forms. */
  version: number
  busy: boolean
  onSubmit: (values: Record<string, string>) => void
}

/**
 * Runs one Kratos browser flow: starts it (or picks it up from ?flow= after
 * a reload or a redirect from Kratos), shows the form, sends it, and goes
 * on once Kratos is happy.
 */
export function AuthFlowPage({
  kind,
  title,
  submitLabel,
  footer,
  render,
  wide = false,
}: {
  kind: FlowKind
  title: string
  /** Label for the main button; may depend on the flow's step. */
  submitLabel?: string | ((flow: Flow) => string)
  footer?: ReactNode
  /** Draws the ready flow instead of the single card. */
  render?: (view: FlowView) => ReactNode
  /** A wider page, for the account settings cards. */
  wide?: boolean
}) {
  const [state, setState] = useState<State>({ kind: 'loading' })
  const [busy, setBusy] = useState(false)

  const show = useCallback((result: FlowResult, restart: () => void) => {
    switch (result.kind) {
      case 'flow': {
        // Keep the flow id in the URL so a reload picks the same form back up.
        const url = new URL(window.location.href)
        url.searchParams.set('flow', result.flow.id)
        window.history.replaceState(null, '', url)
        setState((prev) => ({ kind: 'ready', flow: result.flow, version: prev.kind === 'ready' ? prev.version + 1 : 0 }))
        return
      }
      case 'signed-in':
        browser.go('/')
        return
      case 'signed-out': {
        // Account settings need a signed-in person: sign in, then come back.
        const back = window.location.pathname
        browser.go(`/sign-in?return_to=${encodeURIComponent(back)}`)
        return
      }
      case 'redirect':
        browser.go(result.to)
        return
      case 'restart':
        restart()
        return
      default:
        setState({ kind: 'error' })
    }
  }, [])

  const begin = useCallback(async () => {
    setState({ kind: 'loading' })
    show(await startFlow(kind, returnTo(window.location.search)), () => setState({ kind: 'error' }))
  }, [kind, show])

  useEffect(() => {
    let cancelled = false
    const id = new URLSearchParams(window.location.search).get('flow')
    const load = id ? getFlow(kind, id) : startFlow(kind, returnTo(window.location.search))
    void load.then((result) => {
      if (!cancelled) show(result, () => void begin())
    })
    return () => {
      cancelled = true
    }
  }, [kind, show, begin])

  async function handleSubmit(values: Record<string, string>) {
    if (state.kind !== 'ready') return
    setBusy(true)
    const result = await submitFlow(state.flow, values)
    setBusy(false)
    switch (result.kind) {
      case 'done':
        browser.go(result.redirectTo)
        return
      case 'redirect':
        browser.go(result.to)
        return
      case 'flow':
        show({ kind: 'flow', flow: result.flow }, () => void begin())
        return
      case 'signed-in':
        browser.go('/')
        return
      case 'restart':
        void begin()
        return
      default:
        setState({ kind: 'error' })
    }
  }

  const onSubmit = (values: Record<string, string>) => void handleSubmit(values)
  const pageClass = wide ? 'auth-page auth-page--wide' : 'auth-page'

  if (state.kind === 'ready' && render) {
    return (
      <div className={pageClass}>
        <h1>{title}</h1>
        {render({ flow: state.flow, version: state.version, busy, onSubmit })}
        {footer && <div className="auth-page__footer">{footer}</div>}
      </div>
    )
  }

  const label = typeof submitLabel === 'function' && state.kind === 'ready' ? submitLabel(state.flow) : submitLabel
  return (
    <div className={pageClass}>
      <h1>{title}</h1>
      <div className="card">
        <div className="card__body">
          {state.kind === 'loading' && <p role="status">Loading…</p>}
          {state.kind === 'error' && (
            <div role="alert">
              <p>This page isn&rsquo;t available right now. Please try again in a minute.</p>
              <button type="button" className="btn btn--secondary" onClick={() => void begin()}>
                Try again
              </button>
            </div>
          )}
          {state.kind === 'ready' && (
            <FlowForm
              key={state.version}
              flow={state.flow}
              submitLabel={typeof label === 'string' ? label : 'Continue'}
              busy={busy}
              onSubmit={onSubmit}
            />
          )}
        </div>
      </div>
      {footer && <div className="auth-page__footer">{footer}</div>}
    </div>
  )
}
