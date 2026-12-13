// Copyright 2026 Harrison Kyle Wiseman
// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0

import { describe, expect, it, vi } from 'vitest'
import { getFlow, inputsOf, isOwnAuthURL, isSafeRedirect, logoutURL, parseFlow, startFlow, submitFlow, whoami, type Flow } from './kratos'
// Real answers captured from Kratos v26.2.0 running our kratos/kratos.yml
// (CSRF and logout tokens replaced with placeholders).
import loginFixture from './fixtures/login.json'
import loginInvalid from './fixtures/login-invalid.json'
import loginSuccess from './fixtures/login-success.json'
import alreadySignedIn from './fixtures/login-already-signed-in.json'
import registrationFixture from './fixtures/registration.json'
import registrationInvalid from './fixtures/registration-invalid.json'
import registrationDuplicate from './fixtures/registration-duplicate.json'
import registrationShort from './fixtures/registration-short-password.json'
import registrationSuccess from './fixtures/registration-success.json'
import logoutFixture from './fixtures/logout.json'
import notFound from './fixtures/flow-not-found.json'

const ORIGIN = 'http://localhost:5173'

function reply(status: number, body: unknown) {
  return vi.fn<typeof fetch>().mockResolvedValue(
    new Response(JSON.stringify(body), { status, headers: { 'Content-Type': 'application/json' } }),
  )
}

function flowOf(body: unknown): Flow {
  const f = parseFlow(body, ORIGIN)
  if (!f) throw new Error('fixture did not parse')
  return f
}

describe('parseFlow', () => {
  it('reads a real sign-in flow', () => {
    const flow = flowOf(loginFixture)
    const nodes = inputsOf(flow)
    expect(flow.id).toBe(loginFixture.id)
    expect(flow.action).toBe(`${ORIGIN}/auth/self-service/login?flow=${loginFixture.id}`)
    expect(nodes.map((n) => [n.group, n.name, n.inputType])).toEqual([
      ['default', 'csrf_token', 'hidden'],
      ['default', 'identifier', 'text'],
      ['password', 'password', 'password'],
      ['password', 'method', 'submit'],
    ])
    expect(nodes[1]?.label).toBe('Email')
    expect(nodes[0]?.value).toBe('test-csrf-token')
  })

  it('reads a real sign-up flow', () => {
    const names = inputsOf(flowOf(registrationFixture)).map((n) => n.name)
    expect(names).toEqual(['csrf_token', 'traits.email', 'password', 'method'])
  })

  it('keeps flow-level and field-level messages', () => {
    expect(flowOf(loginInvalid).messages[0]?.id).toBe(4000006)
    expect(flowOf(registrationDuplicate).messages[0]?.text).toMatch(/exists already/)
    const email = inputsOf(flowOf(registrationInvalid)).find((n) => n.name === 'traits.email')
    expect(email?.messages).toEqual([{ id: 4000040, text: 'Enter a valid email address', type: 'error' }])
    const pw = inputsOf(flowOf(registrationShort)).find((n) => n.name === 'password')
    expect(pw?.messages[0]?.text).toMatch(/at least 10 characters/)
  })

  it('skips node types it does not draw yet', () => {
    const body = structuredClone(loginFixture) as { ui: { nodes: unknown[] } }
    body.ui.nodes.push({ type: 'script', group: 'webauthn', attributes: { id: 'x', src: 'https://example.com/x.js' }, messages: [], meta: {} })
    expect(flowOf(body).nodes).toHaveLength(4)
  })

  // The fixture's shape, loosely typed so each case can break one part.
  type Loose = { id?: string; ui: { action: string; method: string; messages: unknown[]; nodes: { attributes: unknown; messages: unknown[] }[] } }
  it.each<[string, (b: Loose) => void]>([
    ['another origin', (b) => (b.ui.action = 'https://evil.example/auth/self-service/login?flow=1')],
    ['outside /auth/self-service', (b) => (b.ui.action = `${ORIGIN}/api/me`)],
    ['GET form', (b) => (b.ui.method = 'GET')],
    ['missing id', (b) => delete b.id],
    ['node without attributes', (b) => (b.ui.nodes[1]!.attributes = null)],
    ['message without text', (b) => (b.ui.messages = [{ id: 1, type: 'error' }])],
    ['unknown message type', (b) => (b.ui.nodes[1]!.messages = [{ id: 1, text: 'x', type: 'loud' }])],
  ])('rejects %s', (_, change) => {
    const body = structuredClone(loginFixture) as unknown as Loose
    change(body)
    expect(parseFlow(body, ORIGIN)).toBeNull()
  })
})

describe('URL checks', () => {
  it.each([
    [`${ORIGIN}/auth/self-service/login?flow=1`, true],
    ['/auth/self-service/registration?flow=1', true],
    [`${ORIGIN}/auth/sessions/whoami`, false],
    ['https://evil.example/auth/self-service/login', false],
    ['//evil.example/auth/self-service/login', false],
    ['javascript:alert(1)', false],
  ])('isOwnAuthURL(%s) = %s', (url, want) => {
    expect(isOwnAuthURL(url, ORIGIN)).toBe(want)
  })

  it.each([
    [`${ORIGIN}/`, true],
    ['/leaders', true],
    ['https://accounts.google.com/o/oauth2/v2/auth?x=1', true],
    ['http://accounts.google.com/', false],
    ['https://accounts.google.com.evil.example/', false],
    ['https://evil.example/', false],
    ['javascript:alert(1)', false],
  ])('isSafeRedirect(%s) = %s', (url, want) => {
    expect(isSafeRedirect(url, ORIGIN)).toBe(want)
  })
})

describe('startFlow and getFlow', () => {
  it('starts a flow with JSON and same-origin cookies, passing return_to', async () => {
    const fetchFn = reply(200, loginFixture)
    const result = await startFlow('login', `${ORIGIN}/leaders`, fetchFn, ORIGIN)
    expect(result.kind).toBe('flow')
    const [url, init] = fetchFn.mock.calls[0]!
    expect(url).toBe('/auth/self-service/login/browser?return_to=http%3A%2F%2Flocalhost%3A5173%2Fleaders')
    expect(init?.credentials).toBe('same-origin')
    expect(new Headers(init?.headers).get('Accept')).toBe('application/json')
  })

  it('reports an existing session', async () => {
    expect(await startFlow('login', null, reply(400, alreadySignedIn), ORIGIN)).toEqual({ kind: 'signed-in' })
  })

  it('restarts when a flow is gone', async () => {
    expect(await getFlow('login', 'nope', reply(404, notFound), ORIGIN)).toEqual({ kind: 'restart' })
    expect(await getFlow('login', 'old', reply(410, { error: { id: 'self_service_flow_expired' } }), ORIGIN)).toEqual({ kind: 'restart' })
  })

  it('treats network failures and bad answers as errors', async () => {
    expect(await startFlow('login', null, vi.fn<typeof fetch>().mockRejectedValue(new TypeError('down')), ORIGIN)).toEqual({ kind: 'error' })
    expect(await startFlow('login', null, reply(200, { nope: true }), ORIGIN)).toEqual({ kind: 'error' })
    expect(await startFlow('login', null, reply(502, {}), ORIGIN)).toEqual({ kind: 'error' })
  })
})

describe('submitFlow', () => {
  const flow = flowOf(loginFixture)
  const values = { csrf_token: 'test-csrf-token', identifier: 'a@example.com', password: 'pw', method: 'password' }

  it('posts JSON to the flow action', async () => {
    const fetchFn = reply(200, loginSuccess)
    await submitFlow(flow, values, fetchFn, ORIGIN)
    const [url, init] = fetchFn.mock.calls[0]!
    expect(url).toBe(flow.action)
    expect(init?.method).toBe('POST')
    expect(JSON.parse(init?.body as string)).toEqual(values)
  })

  it('finishes sign-in, going home by default', async () => {
    expect(await submitFlow(flow, values, reply(200, loginSuccess), ORIGIN)).toEqual({ kind: 'done', redirectTo: '/' })
  })

  it('finishes sign-up on the page that asks for the emailed code', async () => {
    const verifyId = registrationSuccess.continue_with[1]?.flow?.id
    expect(await submitFlow(flow, values, reply(200, registrationSuccess), ORIGIN)).toEqual({ kind: 'done', redirectTo: `/verify?flow=${verifyId}` })
    const offsite = { continue_with: [{ action: 'show_verification_ui', flow: { id: '1', url: 'https://evil.example/verify' } }] }
    expect(await submitFlow(flow, values, reply(200, offsite), ORIGIN)).toEqual({ kind: 'done', redirectTo: '/' })
  })

  it('finishes sign-up, following a same-site redirect only', async () => {
    const toLeaders = { continue_with: [{ action: 'redirect_browser_to', redirect_browser_to: `${ORIGIN}/leaders?s=8` }] }
    expect(await submitFlow(flow, values, reply(200, toLeaders), ORIGIN)).toEqual({ kind: 'done', redirectTo: '/leaders?s=8' })
    const elsewhere = { continue_with: [{ action: 'redirect_browser_to', redirect_browser_to: 'https://evil.example/' }] }
    expect(await submitFlow(flow, values, reply(200, elsewhere), ORIGIN)).toEqual({ kind: 'done', redirectTo: '/' })
  })

  it('returns the flow with messages when Kratos finds problems', async () => {
    const result = await submitFlow(flow, values, reply(400, loginInvalid), ORIGIN)
    expect(result.kind).toBe('flow')
    if (result.kind === 'flow') expect(result.flow.messages[0]?.id).toBe(4000006)
  })

  it('follows a redirect to Google, but not elsewhere', async () => {
    const google = 'https://accounts.google.com/o/oauth2/v2/auth?client_id=x'
    expect(await submitFlow(flow, values, reply(422, { redirect_browser_to: google }), ORIGIN)).toEqual({ kind: 'redirect', to: google })
    expect(await submitFlow(flow, values, reply(422, { redirect_browser_to: 'https://evil.example/' }), ORIGIN)).toEqual({ kind: 'error' })
  })

  it('restarts on CSRF problems and expired flows', async () => {
    expect(await submitFlow(flow, values, reply(403, {}), ORIGIN)).toEqual({ kind: 'restart' })
    expect(await submitFlow(flow, values, reply(410, {}), ORIGIN)).toEqual({ kind: 'restart' })
  })

  it('never posts to another origin', async () => {
    const fetchFn = reply(200, loginSuccess)
    const evil = { ...flow, action: 'https://evil.example/auth/self-service/login' }
    expect(await submitFlow(evil, values, fetchFn, ORIGIN)).toEqual({ kind: 'error' })
    expect(fetchFn).not.toHaveBeenCalled()
  })
})

describe('whoami and logoutURL', () => {
  it('reads the signed-in email', async () => {
    const session = { active: true, identity: { id: 'x', traits: { email: 'ann@example.com' } } }
    expect(await whoami(reply(200, session))).toEqual({ email: 'ann@example.com' })
  })
  it('is null when signed out or 2FA is still needed', async () => {
    expect(await whoami(reply(401, {}))).toBeNull()
    expect(await whoami(reply(403, {}))).toBeNull()
    expect(await whoami(reply(200, { active: false }))).toBeNull()
  })
  it('throws when Kratos is down', async () => {
    await expect(whoami(reply(502, {}))).rejects.toThrow()
  })
  it('gives the sign-out link only if it is ours', async () => {
    expect(await logoutURL(reply(200, logoutFixture), ORIGIN)).toBe(logoutFixture.logout_url)
    expect(await logoutURL(reply(200, { logout_url: 'https://evil.example/x' }), ORIGIN)).toBeNull()
    expect(await logoutURL(reply(401, {}), ORIGIN)).toBeNull()
  })
})
