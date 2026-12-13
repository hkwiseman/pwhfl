// Copyright 2026 Harrison Kyle Wiseman
// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0

import { useEffect, useRef, useState, type FormEvent } from 'react'
import { TextField } from '../ui/forms'
import type { AnyNode, Flow, UiNode, UiText } from './kratos'

/*
 * Draws a Kratos flow's form with our own form controls. Kratos decides
 * which fields there are (so turning on Google, say, needs no code here);
 * this decides how they look and read.
 */

/** Field ids are stable so error links and tests can find them. */
export function fieldId(name: string) {
  return `auth-${name.replace(/[^a-zA-Z0-9_-]/g, '-')}`
}

/*
 * Plainer button wording than Kratos's defaults ("Unlink TOTP
 * Authenticator App" and so on). Keyed by the button's field name.
 */
const BUTTON_TEXT: Record<string, string> = {
  totp_unlink: 'Turn off authenticator app',
  lookup_secret_regenerate: 'Create new backup codes',
  lookup_secret_confirm: "I've saved these codes",
  lookup_secret_reveal: 'Show backup codes',
  lookup_secret_disable: 'Turn off backup codes',
  email: 'Send a new code',
}

/*
 * When a form offers more than one way to finish (the second sign-in step
 * with both an authenticator code and a backup code), the other ways are
 * named by what they use.
 */
const METHOD_TEXT: Record<string, string> = {
  lookup_secret: 'Use backup code',
  totp: 'Use authenticator code',
}

/** Buttons that turn a protection off get the warning style. */
const DANGER = new Set(['totp_unlink', 'lookup_secret_disable'])

const FIELD_TEXT: Record<string, string> = {
  totp_code: 'Code from your authenticator app',
  lookup_secret: 'Backup code',
  code: 'Code from the email',
}

/** One-time code fields: number keypad on phones, and autofill from SMS/email. */
const CODE_FIELDS = new Set(['totp_code', 'code'])

/** Friendlier labels than Kratos's defaults for a few fields and buttons. */
function labelFor(node: UiNode, submitLabel: string, main?: UiNode): string {
  if (node.inputType === 'submit') {
    if (node.group === 'oidc') return `Continue with ${providerName(node.value)}`
    if (node.name === 'method') return node === main || !main ? submitLabel : (METHOD_TEXT[node.group] ?? submitLabel)
    return BUTTON_TEXT[node.name] ?? node.label ?? node.name
  }
  return FIELD_TEXT[node.name] ?? node.label ?? node.name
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
  if (CODE_FIELDS.has(node.name)) {
    return { type: 'text', inputMode: 'numeric' as const, autoComplete: 'one-time-code', spellCheck: false }
  }
  if (node.name === 'lookup_secret') return { type: 'text', autoComplete: 'off', spellCheck: false }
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
  1010004: 'Two-step sign-in is on for this account. Enter a code to finish signing in.',
}

/** A message in our wording, if we have one for it. */
export function friendly(m: UiText): UiText {
  return { ...m, text: MESSAGE_TEXT[m.id] ?? m.text }
}

function errorsOf(messages: UiText[]): UiText[] {
  return messages.filter((m) => m.type === 'error').map(friendly)
}

function isInput(n: AnyNode): n is UiNode {
  return n.kind === 'input'
}

/** Fields that never come back prefilled, even if a flow carried them back. */
function isSecret(n: UiNode) {
  return n.inputType === 'password' || CODE_FIELDS.has(n.name) || n.name === 'lookup_secret'
}

function initialValues(nodes: UiNode[]): Record<string, string> {
  const values: Record<string, string> = {}
  for (const n of nodes) {
    if (n.inputType !== 'submit' && n.inputType !== 'hidden' && !isSecret(n)) values[n.name] = n.value
  }
  return values
}

export type FlowFormProps = {
  flow: Flow
  /** Label for the main button, such as "Sign in". */
  submitLabel: string
  busy: boolean
  onSubmit: (values: Record<string, string>) => void
  /**
   * Only draw these Kratos groups (the account page draws one card per
   * group). Hidden fields such as the CSRF token are always sent.
   */
  groups?: string[]
  /** Show the flow's own messages here. Off when the page shows them once at the top. */
  showFlowMessages?: boolean
}

export function FlowForm({ flow, submitLabel, busy, onSubmit, groups, showFlowMessages = true }: FlowFormProps) {
  const shown = groups ? flow.nodes.filter((n) => groups.includes(n.group)) : flow.nodes
  const inputs = shown.filter(isInput)
  const hidden = flow.nodes.filter(isInput).filter((n) => n.inputType === 'hidden')
  const fields = inputs.filter((n) => n.inputType !== 'hidden' && n.inputType !== 'submit')
  const oidcButtons = inputs.filter((n) => n.group === 'oidc' && n.inputType === 'submit')
  const submits = inputs.filter((n) => n.inputType === 'submit' && n.group !== 'oidc')
  // The main button sends the typed fields; the others (resend code, turn
  // off 2FA and so on) are actions of their own.
  const main = submits.find((n) => n.name === 'method')

  // The parent remounts this (with a new key) for each flow Kratos sends, so
  // fields start from what Kratos sent back.
  const [values, setValues] = useState(() => initialValues(inputs))
  const summaryRef = useRef<HTMLDivElement>(null)
  // The group of the field typed in last, so Enter in the backup code
  // field uses the backup code, not the authenticator code.
  const lastGroup = useRef<string | null>(null)

  const flowErrors = showFlowMessages ? errorsOf(flow.messages) : []
  const fieldErrors = fields.filter((n) => errorsOf(n.messages).length > 0)
  const hasErrors = flowErrors.length + fieldErrors.length > 0
  // Move focus to the list of problems, so keyboard and screen reader
  // users land on them.
  useEffect(() => {
    if (hasErrors) summaryRef.current?.focus()
  }, [hasErrors])

  function send(button: UiNode) {
    const body: Record<string, string> = {}
    for (const n of hidden) body[n.name] = n.value
    if (button.group === 'oidc') {
      // Google doesn't need the typed fields.
      body.method = 'oidc'
      body[button.name] = button.value
    } else if (button.name === 'method') {
      // Only this button's own fields, plus shared ones such as the email
      // on sign-in, so saving a password never sends a half-typed code.
      for (const n of fields) {
        if (n.group === button.group || n.group === 'default') body[n.name] = values[n.name] ?? ''
      }
      body.method = button.value
    } else {
      body.method = button.group
      body[button.name] = button.value
    }
    onSubmit(body)
  }

  function handleSubmit(e: FormEvent<HTMLFormElement>) {
    e.preventDefault()
    // Enter in a field acts like that field's own button, else the main one.
    const own = submits.find((n) => n.name === 'method' && n.group === lastGroup.current)
    const button = own ?? main
    if (button) send(button)
  }

  const notices = showFlowMessages ? flow.messages.filter((m) => m.type !== 'error').map(friendly) : []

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
                    {labelFor(n, submitLabel)}: {errorsOf(n.messages)[0]?.text}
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

      {shown.map((n) => {
        if (n.kind === 'img') {
          return (
            <figure key={n.id} className="auth-qr">
              <img src={n.src} width={n.width ?? 256} height={n.height ?? 256} alt="QR code to scan with your authenticator app" />
            </figure>
          )
        }
        if (n.kind === 'text') {
          if (n.codes.length > 0) {
            return (
              <div key={n.id} className="auth-codes">
                <p>Save these backup codes somewhere safe. Each one signs you in once if you lose your phone.</p>
                <ul aria-label="Backup codes">
                  {n.codes.map((c) => (
                    <li key={c}>
                      <code>{c}</code>
                    </li>
                  ))}
                </ul>
              </div>
            )
          }
          return (
            <div key={n.id} className="auth-secret">
              <p>Can&rsquo;t scan the code? Type this key into your authenticator app instead:</p>
              <code>{n.text}</code>
            </div>
          )
        }
        if (n.kind === 'a') {
          return (
            <p key={n.id}>
              <a className="btn btn--primary btn--block" href={n.href}>
                {n.label}
              </a>
            </p>
          )
        }
        if (n.inputType === 'hidden' || n.inputType === 'submit') return null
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
              lastGroup.current = n.group
              setValues((prev) => ({ ...prev, [n.name]: v }))
            }}
          />
        )
      })}

      {submits.map((n) => {
        const isMain = n === main
        const style = isMain ? 'btn--primary' : DANGER.has(n.name) ? 'btn--danger' : 'btn--secondary'
        return (
          <button
            key={`${n.name}-${n.value}`}
            type={isMain ? 'submit' : 'button'}
            className={`btn ${style} btn--block auth-button`}
            disabled={busy}
            onClick={isMain ? undefined : () => send(n)}
          >
            {busy && isMain ? 'Working…' : labelFor(n, submitLabel, main)}
          </button>
        )
      })}
    </form>
  )
}
