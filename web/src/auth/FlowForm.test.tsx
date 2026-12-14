// Copyright 2026 Harrison Kyle Wiseman
// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0

import { fireEvent, render, screen } from '@testing-library/react'
import { describe, expect, it, vi } from 'vitest'
import { FlowForm, fieldId } from './FlowForm'
import { inputsOf, parseFlow, type Flow } from './kratos'
import loginFixture from './fixtures/login.json'
import loginInvalid from './fixtures/login-invalid.json'
import registrationFixture from './fixtures/registration.json'
import registrationDuplicate from './fixtures/registration-duplicate.json'
import registrationInvalid from './fixtures/registration-invalid.json'
import registrationShort from './fixtures/registration-short-password.json'

const ORIGIN = 'http://localhost:5173'

function flowOf(body: unknown): Flow {
  const f = parseFlow(body, ORIGIN)
  if (!f) throw new Error('fixture did not parse')
  return f
}

/** The sign-in flow with "Continue with Google" turned on, as Kratos sends it. */
function withGoogle(): Flow {
  const body = structuredClone(loginFixture) as { ui: { nodes: unknown[] } }
  body.ui.nodes.push({
    type: 'input',
    group: 'oidc',
    attributes: { name: 'provider', type: 'submit', value: 'google', node_type: 'input' },
    messages: [],
    meta: { label: { id: 1010002, text: 'Sign in with google', type: 'info' } },
  })
  return flowOf(body)
}

describe('FlowForm', () => {
  it('draws the sign-in form with labelled fields', () => {
    render(<FlowForm flow={flowOf(loginFixture)} submitLabel="Sign in" busy={false} onSubmit={() => {}} />)
    const email = screen.getByLabelText('Email')
    expect(email).toHaveAttribute('type', 'email')
    expect(email).toHaveAttribute('autocomplete', 'username')
    expect(email).toBeRequired()
    const password = screen.getByLabelText('Password')
    expect(password).toHaveAttribute('type', 'password')
    expect(password).toHaveAttribute('autocomplete', 'current-password')
    expect(screen.getByRole('button', { name: 'Sign in' })).toHaveAttribute('type', 'submit')
    expect(screen.queryByText('test-csrf-token')).toBeNull()
    expect(screen.queryByRole('alert')).toBeNull()
  })

  it('uses new-password on sign-up so password managers offer a strong one', () => {
    render(<FlowForm flow={flowOf(registrationFixture)} submitLabel="Create account" busy={false} onSubmit={() => {}} />)
    expect(screen.getByLabelText('Email')).toHaveAttribute('autocomplete', 'email')
    expect(screen.getByLabelText('Password')).toHaveAttribute('autocomplete', 'new-password')
    expect(screen.getByRole('button', { name: 'Create account' })).toBeInTheDocument()
  })

  it('sends every field, the CSRF token and the method', () => {
    const onSubmit = vi.fn()
    render(<FlowForm flow={flowOf(loginFixture)} submitLabel="Sign in" busy={false} onSubmit={onSubmit} />)
    fireEvent.change(screen.getByLabelText('Email'), { target: { value: 'ann@example.com' } })
    fireEvent.change(screen.getByLabelText('Password'), { target: { value: 'hunter2-hunter2' } })
    fireEvent.click(screen.getByRole('button', { name: 'Sign in' }))
    expect(onSubmit).toHaveBeenCalledWith({
      csrf_token: 'test-csrf-token',
      identifier: 'ann@example.com',
      password: 'hunter2-hunter2',
      method: 'password',
    })
  })

  it('shows a wrong-password message in an alert that takes focus', () => {
    const invalid = flowOf(loginInvalid)
    render(<FlowForm flow={invalid} submitLabel="Sign in" busy={false} onSubmit={() => {}} />)
    const alert = screen.getByRole('alert')
    expect(alert).toHaveTextContent("That email and password don't match.")
    expect(alert).toHaveFocus()
    // The email is kept, the password is not.
    expect(screen.getByLabelText('Email')).toHaveValue(inputsOf(invalid).find((n) => n.name === 'identifier')?.value)
    expect(screen.getByLabelText('Password')).toHaveValue('')
  })

  it('rewords the duplicate-account message without usernames or phone numbers', () => {
    render(<FlowForm flow={flowOf(registrationDuplicate)} submitLabel="Create account" busy={false} onSubmit={() => {}} />)
    expect(screen.getByRole('alert')).toHaveTextContent('An account with this email already exists.')
    expect(screen.getByRole('alert')).not.toHaveTextContent(/phone|username/)
  })

  it('ties field errors to their fields and links to them from the summary', () => {
    render(<FlowForm flow={flowOf(registrationInvalid)} submitLabel="Create account" busy={false} onSubmit={() => {}} />)
    const email = screen.getByLabelText('Email')
    expect(email).toHaveAttribute('aria-invalid', 'true')
    expect(email).toHaveAccessibleDescription(/Enter a valid email address/)
    const link = screen.getByRole('link', { name: /Email: Enter a valid email address/ })
    expect(link).toHaveAttribute('href', `#${fieldId('traits.email')}`)
    expect(email).toHaveAttribute('id', fieldId('traits.email'))
  })

  it('shows the password length rule', () => {
    render(<FlowForm flow={flowOf(registrationShort)} submitLabel="Create account" busy={false} onSubmit={() => {}} />)
    expect(screen.getByLabelText('Password')).toHaveAccessibleDescription(/at least 10 characters/)
  })

  it('shows Google only when Kratos offers it, and sends just the provider', () => {
    const onSubmit = vi.fn()
    const { unmount } = render(<FlowForm flow={flowOf(loginFixture)} submitLabel="Sign in" busy={false} onSubmit={onSubmit} />)
    expect(screen.queryByRole('button', { name: /Google/ })).toBeNull()
    unmount()

    render(<FlowForm flow={withGoogle()} submitLabel="Sign in" busy={false} onSubmit={onSubmit} />)
    fireEvent.change(screen.getByLabelText('Email'), { target: { value: 'ann@example.com' } })
    fireEvent.click(screen.getByRole('button', { name: 'Continue with Google' }))
    expect(onSubmit).toHaveBeenCalledWith({ csrf_token: 'test-csrf-token', method: 'oidc', provider: 'google' })
  })

  it('disables the form while sending', () => {
    render(<FlowForm flow={flowOf(loginFixture)} submitLabel="Sign in" busy onSubmit={() => {}} />)
    expect(screen.getByRole('button', { name: 'Working…' })).toBeDisabled()
    expect(screen.getByLabelText('Email')).toBeDisabled()
  })
})
