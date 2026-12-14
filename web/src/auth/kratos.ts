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

export type FlowKind = 'login' | 'registration' | 'recovery' | 'verification' | 'settings'

export type UiText = { id: number; text: string; type: 'error' | 'info' | 'success' }

/** One form field or button. */
export type UiNode = {
  kind: 'input'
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

/** Text to show, such as an authenticator secret or backup codes. */
export type UiTextNode = {
  kind: 'text'
  group: string
  id: string
  label?: string
  text: string
  /** Each backup code on its own, for backup code lists. */
  codes: string[]
}

/** An image Kratos made, such as the authenticator QR code. Always a PNG data URL. */
export type UiImageNode = { kind: 'img'; group: string; id: string; label?: string; src: string; width?: number; height?: number }

/** A link, such as "Continue" after verifying an email. Always on our site. */
export type UiLinkNode = { kind: 'a'; group: string; id: string; label: string; href: string }

export type AnyNode = UiNode | UiTextNode | UiImageNode | UiLinkNode

export type Flow = {
  id: string
  /**
   * Where the form posts: always under /auth/self-service/ on our origin.
   * Empty for a finished flow that has nothing to send.
   */
  action: string
  /** What step the flow is at, such as "sent_email" or "success". */
  state: string
  messages: UiText[]
  nodes: AnyNode[]
}

/** The form fields and buttons of a flow, without text, images and links. */
export function inputsOf(flow: Flow): UiNode[] {
  return flow.nodes.filter((n): n is UiNode => n.kind === 'input')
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

function textOf(v: unknown): string | undefined {
  return isRecord(v) && typeof v.text === 'string' ? v.text : undefined
}

function numberOr(v: unknown): number | undefined {
  return typeof v === 'number' && v > 0 && v < 2000 ? v : undefined
}

/**
 * Returns the node if it is well formed, undefined to skip a node type we
 * don't draw (such as scripts), and null if it is malformed.
 */
function parseNode(v: unknown, origin: string): AnyNode | undefined | null {
  if (!isRecord(v) || typeof v.group !== 'string' || !isRecord(v.attributes)) return null
  const a = v.attributes
  const meta = isRecord(v.meta) ? v.meta : {}
  const label = textOf(meta.label)
  const id = typeof a.id === 'string' ? a.id : ''
  if (v.type === 'text') {
    const text = isRecord(a.text) ? a.text : null
    if (!text || typeof text.text !== 'string') return null
    const ctx = isRecord(text.context) ? text.context : {}
    const codes = Array.isArray(ctx.secrets) ? ctx.secrets.map(textOf).filter((c): c is string => c !== undefined) : []
    return { kind: 'text', group: v.group, id, label, text: text.text, codes }
  }
  if (v.type === 'img') {
    // Only a PNG drawn by Kratos itself; never load an image from elsewhere.
    if (typeof a.src !== 'string' || !a.src.startsWith('data:image/png;base64,')) return null
    return { kind: 'img', group: v.group, id, label, src: a.src, width: numberOr(a.width), height: numberOr(a.height) }
  }
  if (v.type === 'a') {
    if (typeof a.href !== 'string' || !isSafeRedirect(a.href, origin)) return null
    const u = new URL(a.href, origin)
    if (u.origin !== origin) return null
    return { kind: 'a', group: v.group, id, label: textOf(a.title) ?? label ?? 'Continue', href: u.pathname + u.search + u.hash }
  }
  if (v.type !== 'input') return undefined
  if (typeof a.name !== 'string' || typeof a.type !== 'string') return null
  const messages = parseTexts(v.messages)
  if (!messages) return null
  const value = typeof a.value === 'string' || typeof a.value === 'number' ? String(a.value) : ''
  return {
    kind: 'input',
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
  if (typeof action !== 'string' || (method !== 'POST' && method !== 'GET') || !Array.isArray(nodes)) return null
  const messages = parseTexts(body.ui.messages)
  if (!messages) return null
  const parsed: AnyNode[] = []
  for (const n of nodes) {
    const node = parseNode(n, origin)
    if (node === null) return null
    if (node) parsed.push(node)
  }
  const state = typeof body.state === 'string' ? body.state : ''
  if (method === 'GET') {
    // A finished flow (such as "email verified") is a message and a
    // "Continue" link, with nothing to send. Keep it only if that's all it is.
    if (parsed.some((n) => n.kind === 'input' && n.inputType !== 'hidden')) return null
    return { id: body.id, action: '', state, messages, nodes: parsed }
  }
  if (!isOwnAuthURL(action, origin)) return null
  return { id: body.id, action, state, messages, nodes: parsed }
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
  /** This page needs a signed-in person (account settings). */
  | { kind: 'signed-out' }
  /** Kratos needs the browser elsewhere first, such as signing in again. */
  | { kind: 'redirect'; to: string }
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

/** A same-site (or Google) redirect Kratos asked for in an error answer, if any. */
function redirectIn(body: unknown, origin: string): string | undefined {
  const to = isRecord(body) ? body.redirect_browser_to : undefined
  return typeof to === 'string' && isSafeRedirect(to, origin) ? to : undefined
}

function flowResult(status: number, body: unknown, origin: string): FlowResult {
  if (status === 200) {
    const flow = parseFlow(body, origin)
    return flow ? { kind: 'flow', flow } : { kind: 'error' }
  }
  if (errorId(body) === 'session_already_available') return { kind: 'signed-in' }
  if (status === 401) return { kind: 'signed-out' }
  const to = redirectIn(body, origin)
  if (to) return { kind: 'redirect', to }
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
  /**
   * Show this flow: it has problems to fix, or it moved to its next step
   * (code sent, settings saved, and so on).
   */
  | { kind: 'flow'; flow: Flow }
  /** Kratos needs the browser elsewhere, such as Google's sign-in page. */
  | { kind: 'redirect'; to: string }
  | { kind: 'signed-in' }
  | { kind: 'restart' }
  | { kind: 'error' }

/** A path on our own site, or undefined. */
function ownPath(url: unknown, origin: string): string | undefined {
  if (typeof url !== 'string' || !isSafeRedirect(url, origin)) return undefined
  const u = new URL(url, origin)
  return u.origin === origin ? u.pathname + u.search + u.hash : undefined
}

/**
 * Where to go after signing in or up. A new account first goes to the
 * page that asks for the code Kratos just emailed; otherwise Kratos's
 * redirect (the return_to), or home.
 */
function doneRedirect(body: unknown, origin: string): string {
  if (!isRecord(body) || !Array.isArray(body.continue_with)) return '/'
  let redirect: string | undefined
  for (const c of body.continue_with) {
    if (!isRecord(c)) continue
    if (c.action === 'show_verification_ui' && isRecord(c.flow)) {
      const verify = ownPath(c.flow.url, origin)
      if (verify) return verify
    }
    if (c.action === 'redirect_browser_to') redirect ??= ownPath(c.redirect_browser_to, origin)
  }
  return redirect ?? '/'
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
    case 200: {
      // Sign-in and sign-up answer with a session when done; the other
      // flows answer with the flow at its next step.
      const next = parseFlow(body, origin)
      return next ? { kind: 'flow', flow: next } : { kind: 'done', redirectTo: doneRedirect(body, origin) }
    }
    case 400: {
      if (errorId(body) === 'session_already_available') return { kind: 'signed-in' }
      const next = parseFlow(body, origin)
      return next ? { kind: 'flow', flow: next } : { kind: 'error' }
    }
    case 422: {
      const to = redirectIn(body, origin)
      return to ? { kind: 'redirect', to } : { kind: 'error' }
    }
    case 403: {
      // Changing a password or 2FA needs a recent sign-in; Kratos says
      // where to go. Otherwise a CSRF problem: start a fresh form.
      const to = redirectIn(body, origin)
      return to ? { kind: 'redirect', to } : { kind: 'restart' }
    }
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
