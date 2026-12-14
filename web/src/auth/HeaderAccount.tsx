// Copyright 2026 Harrison Kyle Wiseman
// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0

import { useEffect, useState } from 'react'
import { browser } from './AuthFlowPage'
import { logoutURL, whoami, type Session } from './kratos'

type State = { kind: 'checking' } | { kind: 'signed-out' } | { kind: 'signed-in'; session: Session }

/**
 * The header's account corner: "Sign in" when signed out, and the person's
 * initial plus "Sign out" when signed in. While checking (and if the check
 * fails) it shows "Sign in", which is always safe.
 */
export function HeaderAccount() {
  const [state, setState] = useState<State>({ kind: 'checking' })
  const [leaving, setLeaving] = useState(false)

  useEffect(() => {
    const controller = new AbortController()
    whoami(fetch, controller.signal)
      .then((session) => setState(session ? { kind: 'signed-in', session } : { kind: 'signed-out' }))
      .catch(() => {
        if (!controller.signal.aborted) setState({ kind: 'signed-out' })
      })
    return () => controller.abort()
  }, [])

  async function signOut() {
    setLeaving(true)
    const url = await logoutURL().catch(() => null)
    // No session left to end: just show the signed-out header.
    if (url) browser.go(url)
    else {
      setLeaving(false)
      setState({ kind: 'signed-out' })
    }
  }

  if (state.kind !== 'signed-in') {
    return (
      <a className="site-header__signin" href="/sign-in">
        Sign in
      </a>
    )
  }
  const { email } = state.session
  return (
    <div className="site-header__account">
      <a className="site-header__avatar" href="/account" title={`Account settings for ${email}`}>
        <span aria-hidden="true">{(email.charAt(0) || '?').toUpperCase()}</span>
        <span className="visually-hidden">Account settings (signed in as {email})</span>
      </a>
      <button type="button" className="site-header__signout" onClick={() => void signOut()} disabled={leaving}>
        Sign out
      </button>
    </div>
  )
}
