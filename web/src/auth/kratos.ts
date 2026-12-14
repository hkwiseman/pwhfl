// Copyright 2026 Harrison Kyle Wiseman
// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0

// A small client for Ory Kratos's browser flows (sign-in, sign-up and so on).
//
// The browser reaches Kratos at /auth/* on our own origin (see
// kratos/README.md), so its cookies are first-party and fetch() sends them.
// We ask for JSON and draw every form ourselves.
//
// Kratos's answers are checked here before anything uses them, so a bad or
// unexpected answer becomes a clear error instead of a broken form.

export const AUTH_BASE = '/auth'

export type FlowKind = 'login' | 'registration'

export type UiText = { id: number; text: string; type: 'error' | 'info' | 'success' }

/** One form field or button. Only input nodes are drawn for now. */
export type UiNode = {
  group: string
  name: string
  inputType: string
  value: string
  required: boolean
  disabled: boolean
  autocomplete?: string
  label?: string
  messages: UiText[]
}

export type Flow = {
  id: string
  /** Where the form posts: always under /auth/self-service/ on our origin. */
  action: string
  messages: UiText[]
  nodes: UiNode[]
}

function isRecord(v: unknown): v is Record<string, unknown> {
  return typeof v === 'object' && v !== null && !Array.isArray(v)
}

function parseText(v: unknown): UiText | null {
  if (!isRecord(v)) return null
  const { id, text, type } = v
  if (typeof id !== 'number' || typeof text !== 'string') return null
  if (type !== 'error' && type !== 'info' && type !== 'success') return null
  return { id, text, type }
}

function parseTexts(v: unknown): UiText[] | null {
  if (v === undefined || v === null) return []
  if (!Array.isArray(v)) return null
  const out: UiText[] = []
  for (const item of v) {
    const t = parseText(item)
    if (!t) return null
    out.push(t)
  }
  return out
}

/** Returns the node if it is a well-formed input, undefined to skip other node types, null if malformed. */
function parseNode(v: unknown): UiNode | undefined | null {
  if (!isRecord(v) || typeof v.group !== 'string' || !isRecord(v.attributes)) return null
  if (v.type !== 'input') return undefined
  const a = v.attributes
  if (typeof a.name !== 'string' || typeof a.type !== 'string') return null
  const messages = parseTexts(v.messages)
  if (!messages) return null
  const meta = isRecord(v.meta) ? v.meta : {}
  const label = isRecord(meta.label) && typeof meta.label.text === 'string' ? meta.label.text : undefined
  const value = typeof a.value === 'string' || typeof a.value === 'number' ? String(a.value) : ''
  return {
    group: v.group,
    name: a.name,
    inputType: a.type,
    value,
    required: a.required === true,
    disabled: a.disabled === true,
    autocomplete: typeof a.autocomplete === 'string' ? a.autocomplete : undefined,
    label,
    messages,
  }
}

/**
 * True if `action` is a Kratos self-service URL on this site. We only ever
 * post passwords there, never to another origin, even if Kratos (or
 * something pretending to be it) says otherwise.
 */
export function isOwnAuthURL(action: string, origin: string): boolean {
  try {
    const u = new URL(action, origin)
    return u.origin === origin && u.pathname.startsWith(`${AUTH_BASE}/self-service/`)
  } catch {
    return false
  }
}

/** Checks a flow object from Kratos and keeps the parts we use. */
export function parseFlow(body: unknown, origin: string): Flow | null {
  if (!isRecord(body) || typeof body.id !== 'string' || !isRecord(body.ui)) return null
  const { action, method, nodes } = body.ui
  if (typeof action !== 'string' || method !== 'POST' || !Array.isArray(nodes)) return null
  if (!isOwnAuthURL(action, origin)) return null
  const messages = parseTexts(body.ui.messages)
  if (!messages) return null
  const parsed: UiNode[] = []
  for (const n of nodes) {
    const node = parseNode(n)
    if (node === null) return null
    if (node) parsed.push(node)
  }
  return { id: body.id, action, messages, nodes: parsed }
}

/** Kratos's error id from an error body, such as "session_already_available". */
function errorId(body: unknown): string | undefined {
  if (!isRecord(body) || !isRecord(body.error)) return undefined
  return typeof body.error.id === 'string' ? body.error.id : undefined
}

/**
 * True if `url` is safe to send the browser to after a flow: our own site,
 * or Google's sign-in page for "Continue with Google".
 */
export function isSafeRedirect(url: string, origin: string): boolean {
  try {
    const u = new URL(url, origin)
    if (u.origin === origin) return true
    return u.protocol === 'https:' && u.hostname === 'accounts.google.com'
  } catch {
    return false
  }
}

export type FlowResult =
  | { kind: 'flow'; flow: Flow }
  /** Already signed in, so there's nothing to do here. */
  | { kind: 'signed-in' }
  /** The flow is gone or expired; start a new one. */
  | { kind: 'restart' }
  | { kind: 'error' }

type Fetch = typeof fetch

async function readJSON(res: Response): Promise<unknown> {
  try {
    return await res.json()
  } catch {
    return undefined
  }
}

function jsonRequest(init: RequestInit = {}): RequestInit {
  return {
    ...init,
    credentials: 'same-origin',
    headers: { Accept: 'application/json', ...(init.body ? { 'Content-Type': 'application/json' } : {}) },
  }
}

function flowResult(status: number, body: unknown, origin: string): FlowResult {
  if (status === 200) {
    const flow = parseFlow(body, origin)
    return flow ? { kind: 'flow', flow } : { kind: 'error' }
  }
  if (errorId(body) === 'session_already_available') return { kind: 'signed-in' }
  if (status === 403 || status === 404 || status === 410) return { kind: 'restart' }
  return { kind: 'error' }
}

/** Starts a new flow. `returnTo` is checked by Kratos against its allow list. */
export async function startFlow(
  kind: FlowKind,
  returnTo: string | null,
  fetchFn: Fetch = fetch,
  origin = window.location.origin,
): Promise<FlowResult> {
  const qs = returnTo ? `?return_to=${encodeURIComponent(returnTo)}` : ''
  try {
    const res = await fetchFn(`${AUTH_BASE}/self-service/${kind}/browser${qs}`, jsonRequest())
    return flowResult(res.status, await readJSON(res), origin)
  } catch {
    return { kind: 'error' }
  }
}

/** Loads a flow that already exists, for example after a page reload. */
export async function getFlow(
  kind: FlowKind,
  id: string,
  fetchFn: Fetch = fetch,
  origin = window.location.origin,
): Promise<FlowResult> {
  try {
    const res = await fetchFn(`${AUTH_BASE}/self-service/${kind}/flows?id=${encodeURIComponent(id)}`, jsonRequest())
    return flowResult(res.status, await readJSON(res), origin)
  } catch {
    return { kind: 'error' }
  }
}

export type SubmitResult =
  /** Done. Go to `redirectTo` (our site), or home if Kratos gave none. */
  | { kind: 'done'; redirectTo: string }
  /** Kratos found problems; show this flow with its messages. */
  | { kind: 'invalid'; flow: Flow }
  /** Kratos needs the browser elsewhere, such as Google's sign-in page. */
  | { kind: 'redirect'; to: string }
  | { kind: 'signed-in' }
  | { kind: 'restart' }
  | { kind: 'error' }

function doneRedirect(body: unknown, origin: string): string {
  if (isRecord(body) && Array.isArray(body.continue_with)) {
    for (const c of body.continue_with) {
      if (isRecord(c) && c.action === 'redirect_browser_to' && typeof c.redirect_browser_to === 'string') {
        if (isSafeRedirect(c.redirect_browser_to, origin)) {
          const u = new URL(c.redirect_browser_to, origin)
          if (u.origin === origin) return u.pathname + u.search + u.hash
        }
      }
    }
  }
  return '/'
}

/** Sends the form. `values` holds every field, including csrf_token and method. */
export async function submitFlow(
  flow: Flow,
  values: Record<string, string>,
  fetchFn: Fetch = fetch,
  origin = window.location.origin,
): Promise<SubmitResult> {
  if (!isOwnAuthURL(flow.action, origin)) return { kind: 'error' }
  let res: Response
  try {
    res = await fetchFn(flow.action, jsonRequest({ method: 'POST', body: JSON.stringify(values) }))
  } catch {
    return { kind: 'error' }
  }
  const body = await readJSON(res)
  switch (res.status) {
    case 200:
      return { kind: 'done', redirectTo: doneRedirect(body, origin) }
    case 400: {
      if (errorId(body) === 'session_already_available') return { kind: 'signed-in' }
      const next = parseFlow(body, origin)
      return next ? { kind: 'invalid', flow: next } : { kind: 'error' }
    }
    case 422: {
      const to = isRecord(body) ? body.redirect_browser_to : undefined
      if (typeof to === 'string' && isSafeRedirect(to, origin)) return { kind: 'redirect', to }
      return { kind: 'error' }
    }
    case 403: // CSRF problem: the cookie and form no longer match
    case 404:
    case 410: // flow expired
      return { kind: 'restart' }
    default:
      return { kind: 'error' }
  }
}

export type Session = { email: string }

/** Who is signed in, or null. Throws only if the answer can't be read. */
export async function whoami(fetchFn: Fetch = fetch, signal?: AbortSignal): Promise<Session | null> {
  const res = await fetchFn(`${AUTH_BASE}/sessions/whoami`, { ...jsonRequest(), signal })
  if (res.status === 401 || res.status === 403) return null
  if (res.status !== 200) throw new Error(`whoami answered ${res.status}`)
  const body = await readJSON(res)
  if (!isRecord(body) || body.active !== true || !isRecord(body.identity)) return null
  const traits = isRecord(body.identity.traits) ? body.identity.traits : {}
  return { email: typeof traits.email === 'string' ? traits.email : '' }
}

/** Gets a sign-out link for this session. Null if there's no session. */
export async function logoutURL(fetchFn: Fetch = fetch, origin = window.location.origin): Promise<string | null> {
  const res = await fetchFn(`${AUTH_BASE}/self-service/logout/browser`, jsonRequest())
  if (res.status !== 200) return null
  const body = await readJSON(res)
  if (!isRecord(body) || typeof body.logout_url !== 'string') return null
  return isOwnAuthURL(body.logout_url, origin) ? body.logout_url : null
}
