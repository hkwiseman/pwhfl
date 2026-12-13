// Copyright 2026 Harrison Kyle Wiseman
// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0

// Client for GET /api/news. Stories come from outside publishers, so every
// field is checked before the page shows it: links must be https, video
// IDs must look like YouTube IDs, and anything else makes the response
// invalid rather than partly shown.

import { getJson, type Result } from './rosters'

export type StoryKind = 'article' | 'highlight' | 'press' | 'video'

export type ApiStory = {
  id: number
  title: string
  /** The publisher's page; always https. */
  url: string
  /** Short plain-text excerpt, only for sources that allow it. */
  teaser: string | null
  kind: StoryKind
  /** ISO 8601 time. */
  publishedAt: string
  /** YouTube video ID for videos. */
  videoId: string | null
  source: { name: string; homeUrl: string }
  players: { id: number; firstName: string; lastName: string }[]
  teams: { code: string; name: string }[]
}

export type NewsBody = { stories: ApiStory[]; next: string | null }

type Obj = Record<string, unknown>
const isObj = (v: unknown): v is Obj => typeof v === 'object' && v !== null && !Array.isArray(v)
const isStr = (v: unknown): v is string => typeof v === 'string'
const isId = (v: unknown): v is number => typeof v === 'number' && Number.isInteger(v) && v > 0
const KINDS = new Set<string>(['article', 'highlight', 'press', 'video'])

/** True for an absolute https URL with a host. */
export function isHttpsUrl(v: unknown): v is string {
  if (!isStr(v)) return false
  try {
    const u = new URL(v)
    return u.protocol === 'https:' && u.hostname !== '' && u.username === '' && u.password === ''
  } catch {
    return false
  }
}

function parsePlayer(v: unknown) {
  if (!isObj(v) || !isId(v.id) || !isStr(v.firstName) || !isStr(v.lastName) || v.lastName === '') return null
  return { id: v.id, firstName: v.firstName, lastName: v.lastName }
}

function parseTeam(v: unknown) {
  if (!isObj(v) || !isStr(v.code) || !/^[A-Z]{2,4}$/.test(v.code) || !isStr(v.name) || v.name === '') return null
  return { code: v.code, name: v.name }
}

function all<T>(v: unknown, parse: (item: unknown) => T | null): T[] | null {
  if (!Array.isArray(v)) return null
  const out: T[] = []
  for (const item of v) {
    const parsed = parse(item)
    if (parsed === null) return null
    out.push(parsed)
  }
  return out
}

export function parseStory(v: unknown): ApiStory | null {
  if (!isObj(v)) return null
  const { id, title, url, teaser, kind, publishedAt, videoId, source } = v
  if (!isId(id) || !isStr(title) || title === '' || !isHttpsUrl(url)) return null
  if (teaser !== null && !isStr(teaser)) return null
  if (!isStr(kind) || !KINDS.has(kind)) return null
  if (!isStr(publishedAt) || Number.isNaN(Date.parse(publishedAt))) return null
  if (videoId !== null && !(isStr(videoId) && /^[A-Za-z0-9_-]{11}$/.test(videoId))) return null
  if ((kind === 'article') !== (videoId === null)) return null
  if (!isObj(source) || !isStr(source.name) || source.name === '' || !isHttpsUrl(source.homeUrl)) return null
  const players = all(v.players, parsePlayer)
  const teams = all(v.teams, parseTeam)
  if (!players || !teams) return null
  return {
    id, title, url, teaser, kind: kind as StoryKind, publishedAt, videoId,
    source: { name: source.name, homeUrl: source.homeUrl }, players, teams,
  }
}

export function parseNews(body: unknown): NewsBody | null {
  if (!isObj(body)) return null
  const stories = all(body.stories, parseStory)
  const { next } = body
  if (!stories || !(next === null || isStr(next))) return null
  return { stories, next }
}

export type NewsFilter = { team?: string; player?: number; type?: 'videos' | 'articles'; before?: string }

/** Builds the /api/news URL for a filter. */
export function newsUrl(f: NewsFilter = {}): string {
  const q = new URLSearchParams()
  if (f.team) q.set('team', f.team)
  if (f.player) q.set('player', String(f.player))
  if (f.type) q.set('type', f.type)
  if (f.before) q.set('before', f.before)
  const s = q.toString()
  return s ? `/api/news?${s}` : '/api/news'
}

/** One page of stories, newest first. */
export function fetchNews(f: NewsFilter = {}, signal?: AbortSignal, fetchFn: typeof fetch = fetch): Promise<Result<NewsBody>> {
  return getJson(newsUrl(f), parseNews, signal, fetchFn)
}
