// Copyright 2026 Harrison Kyle Wiseman
// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0

import { useEffect, useRef, useState, type FormEvent } from 'react'
import { TextField } from '../ui/forms'
import type { Flow, UiNode, UiText } from './kratos'

/*
 * Draws a Kratos flow's form with our own form controls. Kratos decides
 * which fields there are (so turning on Google, say, needs no code here);
 * this decides how they look and read.
 */

/** Field ids are stable so error links and tests can find them. */
export function fieldId(name: string) {
  return `auth-${name.replace(/[^a-zA-Z0-9_-]/g, '-')}`
}

/** Friendlier labels than Kratos's defaults for a few fields and buttons. */
function labelFor(node: UiNode, submitLabel: string): string {
  if (node.inputType === 'submit') {
    if (node.group === 'oidc') return `Continue with ${providerName(node.value)}`
    if (node.name === 'method' && node.group === 'password') return submitLabel
  }
  return node.label ?? node.name
}

function providerName(id: string) {
  return id === 'google' ? 'Google' : id.charAt(0).toUpperCase() + id.slice(1)
}

/** Email-ish fields get type=email so phones show the right keyboard. */
function inputProps(node: UiNode) {
  if (node.name === 'identifier' || node.name === 'traits.email' || node.name === 'email') {
    return { type: 'email', autoComplete: node.name === 'identifier' ? 'username' : 'email' }
  }
  if (node.inputType === 'password') {
    return { type: 'password', autoComplete: node.autocomplete ?? 'current-password' }
  }
  return { type: node.inputType, autoComplete: node.autocomplete }
}

/*
 * Plainer wording for Kratos messages that mention things we don't have
 * (usernames, phone numbers). Kratos's message ids are stable; any id not
 * listed keeps Kratos's own text.
 */
const MESSAGE_TEXT: Record<number, string> = {
  4000006: "That email and password don't match. Check them and try again.",
  4000007: 'An account with this email already exists. Sign in instead, or reset your password.',
}

function errorsOf(messages: UiText[]): UiText[] {
  return messages.filter((m) => m.type === 'error').map((m) => ({ ...m, text: MESSAGE_TEXT[m.id] ?? m.text }))
}

function initialValues(flow: Flow): Record<string, string> {
  const values: Record<string, string> = {}
  for (const n of flow.nodes) {
    // Never prefill a password, even if a flow carried one back.
    if (n.inputType !== 'submit' && n.inputType !== 'password') values[n.name] = n.value
  }
  return values
}

export type FlowFormProps = {
  flow: Flow
  /** Label for the main button, such as "Sign in". */
  submitLabel: string
  busy: boolean
  onSubmit: (values: Record<string, string>) => void
}

export function FlowForm({ flow, submitLabel, busy, onSubmit }: FlowFormProps) {
  // The parent remounts this (with a new key) for each flow Kratos sends, so
  // fields start from what Kratos sent back.
  const [values, setValues] = useState(() => initialValues(flow))
  const summaryRef = useRef<HTMLDivElement>(null)

  const flowErrors = errorsOf(flow.messages)
  const fieldErrors = flow.nodes.filter((n) => n.inputType !== 'hidden' && errorsOf(n.messages).length > 0)
  const hasErrors = flowErrors.length + fieldErrors.length > 0
  // Move focus to the list of problems, so keyboard and screen reader
  // users land on them.
  useEffect(() => {
    if (hasErrors) summaryRef.current?.focus()
  }, [hasErrors])

  const oidcButtons = flow.nodes.filter((n) => n.group === 'oidc' && n.inputType === 'submit')
  const hidden = flow.nodes.filter((n) => n.inputType === 'hidden')
  const fields = flow.nodes.filter((n) => n.inputType !== 'hidden' && n.inputType !== 'submit')
  const submits = flow.nodes.filter((n) => n.inputType === 'submit' && n.group !== 'oidc')

  function send(button: UiNode) {
    const body: Record<string, string> = {}
    for (const n of hidden) body[n.name] = n.value
    if (button.group === 'oidc') {
      // Google doesn't need the typed fields.
      body.method = 'oidc'
      body[button.name] = button.value
    } else {
      Object.assign(body, values)
      body[button.name] = button.value
      if (button.name !== 'method') body.method = button.group
    }
    onSubmit(body)
  }

  function handleSubmit(e: FormEvent<HTMLFormElement>) {
    e.preventDefault()
    // Enter in a field acts like the main button.
    const main = submits[0]
    if (main) send(main)
  }

  const notices = flow.messages.filter((m) => m.type !== 'error')

  return (
    <form onSubmit={handleSubmit} noValidate aria-busy={busy}>
      {hasErrors && (
        <div className="error-summary" role="alert" tabIndex={-1} ref={summaryRef}>
          <p className="error-summary__title">
            {fieldErrors.length > 0 ? 'Check the highlighted fields' : "That didn't work"}
          </p>
          {flowErrors.length > 0 && (
            <ul>
              {flowErrors.map((m) => (
                <li key={m.id}>{m.text}</li>
              ))}
            </ul>
          )}
          {fieldErrors.length > 0 && (
            <ul>
              {fieldErrors.map((n) => (
                <li key={n.name}>
                  <a href={`#${fieldId(n.name)}`}>
                    {n.label ?? n.name}: {errorsOf(n.messages)[0]?.text}
                  </a>
                </li>
              ))}
            </ul>
          )}
        </div>
      )}
      {notices.map((m) => (
        <p key={m.id} className="auth-notice" role="status">
          {m.text}
        </p>
      ))}

      {oidcButtons.map((n) => (
        <button
          key={`${n.name}-${n.value}`}
          type="button"
          className="btn btn--secondary btn--block auth-oidc"
          disabled={busy}
          onClick={() => send(n)}
        >
          {labelFor(n, submitLabel)}
        </button>
      ))}
      {oidcButtons.length > 0 && <p className="divider">or</p>}

      {fields.map((n) => {
        const errs = errorsOf(n.messages)
        return (
          <TextField
            key={n.name}
            id={fieldId(n.name)}
            name={n.name}
            label={labelFor(n, submitLabel)}
            {...inputProps(n)}
            required={n.required}
            disabled={n.disabled || busy}
            value={values[n.name] ?? ''}
            error={errs.length > 0 ? errs.map((m) => m.text).join(' ') : undefined}
            onChange={(e) => {
              const v = e.target.value
              setValues((prev) => ({ ...prev, [n.name]: v }))
            }}
          />
        )
      })}

      {submits.map((n, i) => (
        <button
          key={`${n.name}-${n.value}`}
          type={i === 0 ? 'submit' : 'button'}
          className="btn btn--primary btn--block"
          disabled={busy}
          onClick={i === 0 ? undefined : () => send(n)}
        >
          {busy && i === 0 ? 'Working…' : labelFor(n, submitLabel)}
        </button>
      ))}
    </form>
  )
}
