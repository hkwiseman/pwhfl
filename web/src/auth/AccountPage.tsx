// Copyright 2026 Harrison Kyle Wiseman
// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0

import { useEffect, useRef } from 'react'
import { Card } from '../ui/Card'
import { AuthFlowPage, type FlowView } from './AuthFlowPage'
import { FlowForm } from './FlowForm'
import type { Flow } from './kratos'

/*
 * Account settings: one card per Kratos settings group. Kratos decides
 * which buttons each card has (turn 2FA on or off, show backup codes and
 * so on), so a card changes with what the person has set up.
 */

type Section = { group: string; title: string; intro?: string; submitLabel: string }

const SECTIONS: Section[] = [
  { group: 'profile', title: 'Email', submitLabel: 'Save email', intro: 'Changing your email sends a code to the new address.' },
  { group: 'password', title: 'Password', submitLabel: 'Change password', intro: 'Use at least 10 characters.' },
  {
    group: 'totp',
    title: 'Authenticator app',
    submitLabel: 'Turn on authenticator app',
    intro: 'Optional two-step sign-in: after your password, enter a code from an app such as 1Password, Google Authenticator or Authy.',
  },
  {
    group: 'lookup_secret',
    title: 'Backup codes',
    submitLabel: 'Save',
    intro: 'One-time codes for signing in if you lose the phone with your authenticator app.',
  },
  { group: 'oidc', title: 'Connected accounts', submitLabel: 'Save' },
]

/** The flow's own messages (saved, or a problem), shown once above the cards. */
function FlowMessages({ flow }: { flow: Flow }) {
  const ref = useRef<HTMLDivElement>(null)
  const errors = flow.messages.filter((m) => m.type === 'error')
  const notices = flow.messages.filter((m) => m.type !== 'error')
  useEffect(() => {
    if (errors.length > 0) ref.current?.focus()
  }, [errors.length])
  return (
    <>
      {errors.length > 0 && (
        <div className="error-summary" role="alert" tabIndex={-1} ref={ref}>
          <p className="error-summary__title">That didn&rsquo;t work</p>
          <ul>
            {errors.map((m) => (
              <li key={m.id}>{m.text}</li>
            ))}
          </ul>
        </div>
      )}
      {notices.map((m) => (
        <p key={m.id} className="auth-notice" role="status">
          {m.text}
        </p>
      ))}
    </>
  )
}

export function AccountSettings({ flow, version, busy, onSubmit }: FlowView) {
  const sections = SECTIONS.filter((s) => flow.nodes.some((n) => n.group === s.group))
  return (
    <>
      <FlowMessages flow={flow} />
      <div className="auth-cards">
        {sections.map((s) => (
          <Card key={s.group} title={s.title}>
            {s.intro && <p className="auth-intro">{s.intro}</p>}
            <FlowForm
              key={`${version}-${s.group}`}
              flow={flow}
              groups={[s.group]}
              showFlowMessages={false}
              submitLabel={s.submitLabel}
              busy={busy}
              onSubmit={onSubmit}
            />
          </Card>
        ))}
      </div>
    </>
  )
}

export function AccountPage() {
  return <AuthFlowPage kind="settings" title="Your account" wide render={(view) => <AccountSettings {...view} />} />
}
