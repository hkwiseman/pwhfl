// Copyright 2026 Harrison Kyle Wiseman
// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0

import { fireEvent, render, screen, waitFor } from '@testing-library/react'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { browser } from './AuthFlowPage'
import { HeaderAccount } from './HeaderAccount'
import { SignInPage } from './pages'
import loginFixture from './fixtures/login.json'
import loginInvalid from './fixtures/login-invalid.json'
import loginSuccess from './fixtures/login-success.json'
import alreadySignedIn from './fixtures/login-already-signed-in.json'
import logoutFixture from './fixtures/logout.json'

// The fixtures were captured on localhost:5173; point them at the test page's origin.
function here<T>(fixture: T): T {
  return JSON.parse(JSON.stringify(fixture).replaceAll('http://localhost:5173', window.location.origin)) as T
}

function json(status: number, body: unknown) {
  return new Response(JSON.stringify(body), { status, headers: { 'Content-Type': 'application/json' } })
}

let go: ReturnType<typeof vi.spyOn>
beforeEach(() => {
  window.history.replaceState(null, '', '/sign-in')
  go = vi.spyOn(browser, 'go').mockImplementation(() => {})
})
afterEach(() => {
  vi.unstubAllGlobals()
})

describe('SignInPage', () => {
  it('starts a flow, shows the form and keeps the flow id in the URL', async () => {
    const fetchFn = vi.fn<typeof fetch>().mockResolvedValue(json(200, here(loginFixture)))
    vi.stubGlobal('fetch', fetchFn)
    render(<SignInPage />)
    expect(await screen.findByLabelText('Email')).toBeInTheDocument()
    expect(screen.getByRole('heading', { level: 1, name: 'Sign in' })).toBeInTheDocument()
    expect(new URLSearchParams(window.location.search).get('flow')).toBe(loginFixture.id)
    expect(screen.getByRole('link', { name: 'Create an account' })).toHaveAttribute('href', '/sign-up')
  })

  it('picks up an existing flow after a reload', async () => {
    window.history.replaceState(null, '', `/sign-in?flow=${loginFixture.id}`)
    const fetchFn = vi.fn<typeof fetch>().mockResolvedValue(json(200, here(loginFixture)))
    vi.stubGlobal('fetch', fetchFn)
    render(<SignInPage />)
    await screen.findByLabelText('Email')
    expect(fetchFn.mock.calls[0]?.[0]).toBe(`/auth/self-service/login/flows?id=${loginFixture.id}`)
  })

  it('passes a same-site return_to on to Kratos, and drops any other', async () => {
    window.history.replaceState(null, '', '/sign-in?return_to=/leaders')
    // A fresh Response each call: a body can only be read once.
    const fetchFn = vi.fn<typeof fetch>().mockImplementation(() => Promise.resolve(json(200, here(loginFixture))))
    vi.stubGlobal('fetch', fetchFn)
    const { unmount } = render(<SignInPage />)
    await screen.findByLabelText('Email')
    expect(fetchFn.mock.calls[0]?.[0]).toContain(`return_to=${encodeURIComponent(`${window.location.origin}/leaders`)}`)
    unmount()

    window.history.replaceState(null, '', '/sign-in?return_to=//evil.example/')
    fetchFn.mockClear()
    render(<SignInPage />)
    await screen.findAllByLabelText('Email')
    expect(fetchFn.mock.calls[0]?.[0]).toBe('/auth/self-service/login/browser')
  })

  it('shows Kratos errors, then goes home after a good sign-in', async () => {
    const fetchFn = vi
      .fn<typeof fetch>()
      .mockResolvedValueOnce(json(200, here(loginFixture)))
      .mockResolvedValueOnce(json(400, here(loginInvalid)))
      .mockResolvedValueOnce(json(200, loginSuccess))
    vi.stubGlobal('fetch', fetchFn)
    render(<SignInPage />)
    fireEvent.change(await screen.findByLabelText('Email'), { target: { value: 'ann@example.com' } })
    fireEvent.change(screen.getByLabelText('Password'), { target: { value: 'wrong-one-1' } })
    fireEvent.click(screen.getByRole('button', { name: 'Sign in' }))
    expect(await screen.findByRole('alert')).toHaveTextContent("email and password don't match")

    fireEvent.change(screen.getByLabelText('Password'), { target: { value: 'right-one-1' } })
    fireEvent.click(screen.getByRole('button', { name: 'Sign in' }))
    await waitFor(() => expect(go).toHaveBeenCalledWith('/'))
  })

  it('goes home if already signed in', async () => {
    vi.stubGlobal('fetch', vi.fn<typeof fetch>().mockResolvedValue(json(400, alreadySignedIn)))
    render(<SignInPage />)
    await waitFor(() => expect(go).toHaveBeenCalledWith('/'))
  })

  it('says so when Kratos is down, and can try again', async () => {
    const fetchFn = vi
      .fn<typeof fetch>()
      .mockRejectedValueOnce(new TypeError('Failed to fetch'))
      .mockResolvedValueOnce(json(200, here(loginFixture)))
    vi.stubGlobal('fetch', fetchFn)
    render(<SignInPage />)
    expect(await screen.findByRole('alert')).toHaveTextContent('isn’t available right now')
    fireEvent.click(screen.getByRole('button', { name: 'Try again' }))
    expect(await screen.findByLabelText('Email')).toBeInTheDocument()
  })
})

describe('HeaderAccount', () => {
  it('offers sign-in when signed out', async () => {
    vi.stubGlobal('fetch', vi.fn<typeof fetch>().mockResolvedValue(json(401, {})))
    render(<HeaderAccount />)
    expect(await screen.findByRole('link', { name: 'Sign in' })).toHaveAttribute('href', '/sign-in')
  })

  it('shows who is signed in and signs out', async () => {
    const fetchFn = vi
      .fn<typeof fetch>()
      .mockResolvedValueOnce(json(200, { active: true, identity: { traits: { email: 'ann@example.com' } } }))
      .mockResolvedValueOnce(json(200, here(logoutFixture)))
    vi.stubGlobal('fetch', fetchFn)
    render(<HeaderAccount />)
    expect(await screen.findByRole('link', { name: 'Account settings (signed in as ann@example.com)' })).toHaveAttribute('href', '/account')
    fireEvent.click(screen.getByRole('button', { name: 'Sign out' }))
    await waitFor(() => expect(go).toHaveBeenCalledWith(here(logoutFixture).logout_url))
  })

  it('falls back to "Sign in" if the check fails', async () => {
    vi.stubGlobal('fetch', vi.fn<typeof fetch>().mockRejectedValue(new TypeError('down')))
    render(<HeaderAccount />)
    expect(await screen.findByRole('link', { name: 'Sign in' })).toBeInTheDocument()
  })
})
