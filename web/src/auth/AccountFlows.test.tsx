// Copyright 2026 Harrison Kyle Wiseman
// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0

import { fireEvent, render, screen, waitFor, within } from '@testing-library/react'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { AccountSettings } from './AccountPage'
import { browser } from './AuthFlowPage'
import { FlowForm } from './FlowForm'
import { inputsOf, parseFlow, submitFlow, type Flow } from './kratos'
import { AccountPage, ResetPasswordPage, VerifyPage } from './pages'
import settingsFixture from './fixtures/settings.json'
import settingsTotpOn from './fixtures/settings-totp-on.json'
import settingsTotpInvalid from './fixtures/settings-totp-invalid.json'
import settingsLookupGenerated from './fixtures/settings-lookup-generated.json'
import settingsPasswordInvalid from './fixtures/settings-password-invalid.json'
import verificationFixture from './fixtures/verification.json'
import verificationSent from './fixtures/verification-sent.json'
import verificationInvalid from './fixtures/verification-invalid.json'
import verificationDone from './fixtures/verification-done.json'
import recoveryFixture from './fixtures/recovery.json'
import recoverySent from './fixtures/recovery-sent.json'
import recoveryDone from './fixtures/recovery-done.json'
import loginNeeds2fa from './fixtures/login-aal1-needs-2fa.json'
import loginAal2 from './fixtures/login-aal2.json'

const ORIGIN = 'http://localhost:5173'

function flowOf(body: unknown, origin = ORIGIN): Flow {
  const f = parseFlow(body, origin)
  if (!f) throw new Error('fixture did not parse')
  return f
}

// The fixtures were captured on localhost:5173; point them at the test page's origin.
function here<T>(fixture: T): T {
  return JSON.parse(JSON.stringify(fixture).replaceAll(ORIGIN, window.location.origin)) as T
}

function json(status: number, body: unknown) {
  return new Response(JSON.stringify(body), { status, headers: { 'Content-Type': 'application/json' } })
}

function view(body: unknown, onSubmit = vi.fn()) {
  return { flow: flowOf(body), version: 0, busy: false, onSubmit }
}

let go: ReturnType<typeof vi.spyOn>
beforeEach(() => {
  go = vi.spyOn(browser, 'go').mockImplementation(() => {})
})
afterEach(() => {
  vi.unstubAllGlobals()
})

describe('parseFlow for 2FA and email flows', () => {
  it('reads the authenticator QR code, secret and step', () => {
    const flow = flowOf(settingsFixture)
    expect(flow.state).toBe('show_form')
    const qr = flow.nodes.find((n) => n.kind === 'img')
    expect(qr?.kind === 'img' && qr.src.startsWith('data:image/png;base64,')).toBe(true)
    const secret = flow.nodes.find((n) => n.kind === 'text')
    expect(secret?.kind === 'text' && secret.text).toBe('JBSWY3DPEHPK3PXPJBSWY3DPEHPK3PXP')
  })

  it('reads each backup code', () => {
    const codes = flowOf(settingsLookupGenerated).nodes.find((n) => n.kind === 'text' && n.codes.length > 0)
    expect(codes?.kind === 'text' && codes.codes).toHaveLength(12)
  })

  it('refuses a QR image that is not a PNG data URL', () => {
    const body = structuredClone(settingsFixture) as { ui: { nodes: { type: string; attributes: { src?: string } }[] } }
    const img = body.ui.nodes.find((n) => n.type === 'img')
    if (img) img.attributes.src = 'https://evil.example/track.png'
    expect(parseFlow(body, ORIGIN)).toBeNull()
  })

  it('reads a finished verification as a message and a link, with nothing to send', () => {
    const flow = flowOf(verificationDone)
    expect(flow.state).toBe('passed_challenge')
    expect(flow.action).toBe('')
  })

  it('keeps the "continue" link only when it stays on our site', () => {
    const link = flowOf(verificationDone).nodes.find((n) => n.kind === 'a')
    expect(link?.kind === 'a' && link.href).toBe('/')
    const body = structuredClone(verificationDone) as { ui: { nodes: { type: string; attributes: { href?: string } }[] } }
    const a = body.ui.nodes.find((n) => n.type === 'a')
    if (a) a.attributes.href = 'https://evil.example/'
    expect(parseFlow(body, ORIGIN)).toBeNull()
  })
})

describe('submitFlow for 2FA and email flows', () => {
  it('returns the next step of a flow (code sent)', async () => {
    const fetchFn = vi.fn<typeof fetch>().mockResolvedValue(json(200, recoverySent))
    const result = await submitFlow(flowOf(recoveryFixture), { method: 'code' }, fetchFn, ORIGIN)
    expect(result.kind).toBe('flow')
    if (result.kind === 'flow') expect(result.flow.state).toBe('sent_email')
  })

  it('shows the finished verification instead of leaving the page', async () => {
    const fetchFn = vi.fn<typeof fetch>().mockResolvedValue(json(200, verificationDone))
    const result = await submitFlow(flowOf(verificationSent), { method: 'code', code: '123456' }, fetchFn, ORIGIN)
    expect(result.kind === 'flow' && result.flow.state).toBe('passed_challenge')
  })

  it('follows a right recovery code to the account page', async () => {
    const fetchFn = vi.fn<typeof fetch>().mockResolvedValue(json(422, recoveryDone))
    const result = await submitFlow(flowOf(recoverySent), { method: 'code', code: '123456' }, fetchFn, ORIGIN)
    expect(result).toEqual({ kind: 'redirect', to: recoveryDone.redirect_browser_to })
  })

  it('asks for the second step when 2FA is on', async () => {
    const fetchFn = vi.fn<typeof fetch>().mockResolvedValue(json(422, loginNeeds2fa))
    const result = await submitFlow(flowOf(recoveryFixture), { method: 'password' }, fetchFn, ORIGIN)
    expect(result).toEqual({ kind: 'redirect', to: `${ORIGIN}/auth/self-service/login/browser?aal=aal2` })
  })
})

describe('FlowForm for codes and 2FA', () => {
  it('sends the code with the main button, and only the email with "Send a new code"', () => {
    const onSubmit = vi.fn()
    render(<FlowForm flow={flowOf(verificationSent)} submitLabel="Verify email" busy={false} onSubmit={onSubmit} />)
    const code = screen.getByLabelText('Code from the email')
    expect(code).toHaveAttribute('inputmode', 'numeric')
    expect(code).toHaveAttribute('autocomplete', 'one-time-code')
    fireEvent.change(code, { target: { value: '123456' } })
    fireEvent.click(screen.getByRole('button', { name: 'Verify email' }))
    expect(onSubmit).toHaveBeenLastCalledWith({ csrf_token: 'test-csrf-token', method: 'code', code: '123456' })
    fireEvent.click(screen.getByRole('button', { name: 'Send a new code' }))
    const email = inputsOf(flowOf(verificationSent)).find((n) => n.name === 'email')?.value
    expect(onSubmit).toHaveBeenLastCalledWith({ csrf_token: 'test-csrf-token', method: 'code', email })
  })

  it('shows a wrong code as an error and does not keep the code', () => {
    render(<FlowForm flow={flowOf(verificationInvalid)} submitLabel="Verify email" busy={false} onSubmit={() => {}} />)
    expect(screen.getByRole('alert')).toHaveFocus()
    expect(screen.getByLabelText('Code from the email')).toHaveValue('')
  })

  it('offers the "continue" link once the email is verified', () => {
    render(<FlowForm flow={flowOf(verificationDone)} submitLabel="Verify email" busy={false} onSubmit={() => {}} />)
    expect(screen.getByRole('status')).toHaveTextContent('You successfully verified your email address.')
    expect(screen.getByRole('link', { name: 'Continue' })).toHaveAttribute('href', '/')
  })

  it('asks for the authenticator code at the second sign-in step', () => {
    const onSubmit = vi.fn()
    render(<FlowForm flow={flowOf(loginAal2)} submitLabel="Sign in" busy={false} onSubmit={onSubmit} />)
    expect(screen.getByRole('status')).toHaveTextContent('Two-step sign-in is on for this account.')
    fireEvent.change(screen.getByLabelText('Code from your authenticator app'), { target: { value: '654321' } })
    fireEvent.click(screen.getByRole('button', { name: 'Sign in' }))
    expect(onSubmit).toHaveBeenCalledWith({ csrf_token: 'test-csrf-token', method: 'totp', totp_code: '654321' })
  })
})

/** The second sign-in step when the person has backup codes too, as Kratos sends it. */
function aal2WithBackupCodes(): Flow {
  const body = structuredClone(loginAal2) as { ui: { nodes: unknown[] } }
  body.ui.nodes.push(
    { type: 'input', group: 'lookup_secret', attributes: { name: 'lookup_secret', type: 'text', value: '', required: true, node_type: 'input' }, messages: [], meta: { label: { id: 1010010, text: 'Backup recovery code', type: 'info' } } },
    { type: 'input', group: 'lookup_secret', attributes: { name: 'method', type: 'submit', value: 'lookup_secret', node_type: 'input' }, messages: [], meta: { label: { id: 1010009, text: 'Use backup recovery code', type: 'info' } } },
  )
  return flowOf(body)
}

describe('second sign-in step with backup codes', () => {
  it('names each way to finish, and sends only that way\'s code', () => {
    const onSubmit = vi.fn()
    render(<FlowForm flow={aal2WithBackupCodes()} submitLabel="Sign in" busy={false} onSubmit={onSubmit} />)
    fireEvent.change(screen.getByLabelText('Backup code'), { target: { value: 'abcd1234' } })
    fireEvent.click(screen.getByRole('button', { name: 'Use backup code' }))
    expect(onSubmit).toHaveBeenLastCalledWith({ csrf_token: 'test-csrf-token', method: 'lookup_secret', lookup_secret: 'abcd1234' })
  })

  it('uses the backup code when Enter is pressed in its field', () => {
    const onSubmit = vi.fn()
    const { container } = render(<FlowForm flow={aal2WithBackupCodes()} submitLabel="Sign in" busy={false} onSubmit={onSubmit} />)
    fireEvent.change(screen.getByLabelText('Backup code'), { target: { value: 'abcd1234' } })
    const form = container.querySelector('form')
    if (form) fireEvent.submit(form)
    expect(onSubmit).toHaveBeenLastCalledWith({ csrf_token: 'test-csrf-token', method: 'lookup_secret', lookup_secret: 'abcd1234' })
  })
})

describe('AccountSettings', () => {
  it('draws one card per setting, with the QR code and secret for the app', () => {
    render(<AccountSettings {...view(settingsFixture)} />)
    for (const name of ['Email', 'Password', 'Authenticator app', 'Backup codes']) {
      expect(screen.getByRole('region', { name })).toBeInTheDocument()
    }
    const app = screen.getByRole('region', { name: 'Authenticator app' })
    expect(within(app).getByRole('img', { name: /QR code/ })).toBeInTheDocument()
    expect(within(app).getByText('JBSWY3DPEHPK3PXPJBSWY3DPEHPK3PXP')).toBeInTheDocument()
    expect(within(app).getByRole('button', { name: 'Turn on authenticator app' })).toBeInTheDocument()
  })

  it('sends only the password card\'s field when changing the password', () => {
    const onSubmit = vi.fn()
    render(<AccountSettings {...view(settingsFixture, onSubmit)} />)
    const card = screen.getByRole('region', { name: 'Password' })
    fireEvent.change(within(card).getByLabelText('Password'), { target: { value: 'a-new-long-password' } })
    fireEvent.click(within(card).getByRole('button', { name: 'Change password' }))
    expect(onSubmit).toHaveBeenCalledWith({ csrf_token: 'test-csrf-token', method: 'password', password: 'a-new-long-password' })
  })

  it('turns on the authenticator app with its code', () => {
    const onSubmit = vi.fn()
    render(<AccountSettings {...view(settingsFixture, onSubmit)} />)
    const card = screen.getByRole('region', { name: 'Authenticator app' })
    fireEvent.change(within(card).getByLabelText('Code from your authenticator app'), { target: { value: '111222' } })
    fireEvent.click(within(card).getByRole('button', { name: 'Turn on authenticator app' }))
    expect(onSubmit).toHaveBeenCalledWith({ csrf_token: 'test-csrf-token', method: 'totp', totp_code: '111222' })
  })

  it('shows "saved" once at the top, and offers to turn the app off', () => {
    const onSubmit = vi.fn()
    render(<AccountSettings {...view(settingsTotpOn, onSubmit)} />)
    expect(screen.getAllByText('Your changes have been saved!')).toHaveLength(1)
    const off = screen.getByRole('button', { name: 'Turn off authenticator app' })
    expect(off).toHaveClass('btn--danger')
    fireEvent.click(off)
    expect(onSubmit).toHaveBeenCalledWith({ csrf_token: 'test-csrf-token', method: 'totp', totp_unlink: 'true' })
  })

  it('marks a wrong authenticator code on its field', () => {
    render(<AccountSettings {...view(settingsTotpInvalid)} />)
    const card = screen.getByRole('region', { name: 'Authenticator app' })
    expect(within(card).getByLabelText('Code from your authenticator app')).toHaveAttribute('aria-invalid', 'true')
  })

  it('marks a weak new password on its field', () => {
    render(<AccountSettings {...view(settingsPasswordInvalid)} />)
    const card = screen.getByRole('region', { name: 'Password' })
    expect(within(card).getByLabelText('Password')).toHaveAttribute('aria-invalid', 'true')
  })

  it('lists new backup codes and asks to confirm they are saved', () => {
    const onSubmit = vi.fn()
    render(<AccountSettings {...view(settingsLookupGenerated, onSubmit)} />)
    const card = screen.getByRole('region', { name: 'Backup codes' })
    expect(within(within(card).getByRole('list', { name: 'Backup codes' })).getAllByRole('listitem')).toHaveLength(12)
    fireEvent.click(within(card).getByRole('button', { name: "I've saved these codes" }))
    expect(onSubmit).toHaveBeenCalledWith({ csrf_token: 'test-csrf-token', method: 'lookup_secret', lookup_secret_confirm: 'true' })
  })
})

describe('account pages', () => {
  it('sends a signed-out visitor to sign in, then back to the account page', async () => {
    window.history.replaceState(null, '', '/account')
    vi.stubGlobal('fetch', vi.fn<typeof fetch>().mockResolvedValue(json(401, { error: { id: 'session_inactive', code: 401 } })))
    render(<AccountPage />)
    await waitFor(() => expect(go).toHaveBeenCalledWith('/sign-in?return_to=%2Faccount'))
  })

  it('shows account settings for a signed-in person', async () => {
    window.history.replaceState(null, '', '/account')
    vi.stubGlobal('fetch', vi.fn<typeof fetch>().mockResolvedValue(json(200, here(settingsFixture))))
    render(<AccountPage />)
    expect(await screen.findByRole('region', { name: 'Authenticator app' })).toBeInTheDocument()
    expect(screen.getByRole('heading', { level: 1, name: 'Your account' })).toBeInTheDocument()
  })

  it('walks through a password reset: email, code, then the account page', async () => {
    window.history.replaceState(null, '', '/reset-password')
    const fetchFn = vi
      .fn<typeof fetch>()
      .mockResolvedValueOnce(json(200, here(recoveryFixture)))
      .mockResolvedValueOnce(json(200, here(recoverySent)))
      .mockResolvedValueOnce(json(422, here(recoveryDone)))
    vi.stubGlobal('fetch', fetchFn)
    render(<ResetPasswordPage />)
    fireEvent.change(await screen.findByLabelText('Email'), { target: { value: 'ann@example.com' } })
    fireEvent.click(screen.getByRole('button', { name: 'Email me a code' }))
    fireEvent.change(await screen.findByLabelText('Code from the email'), { target: { value: '123456' } })
    fireEvent.click(screen.getByRole('button', { name: 'Continue' }))
    await waitFor(() => expect(go).toHaveBeenCalledWith(here(recoveryDone).redirect_browser_to))
  })

  it('asks for the code on the verify page', async () => {
    window.history.replaceState(null, '', `/verify?flow=${verificationSent.id}`)
    vi.stubGlobal('fetch', vi.fn<typeof fetch>().mockResolvedValue(json(200, here(verificationSent))))
    render(<VerifyPage />)
    expect(await screen.findByRole('button', { name: 'Verify email' })).toBeInTheDocument()
    expect(verificationFixture.id).not.toBe('')
  })
})
