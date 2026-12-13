// Copyright 2026 Harrison Kyle Wiseman
// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0

import { describe, expect, it } from 'vitest'
import { isHttpsUrl, newsUrl, parseNews, parseStory } from './news'

export const story = (extra: Record<string, unknown> = {}) => ({
  id: 7,
  title: 'Victoire sign forward',
  url: 'https://www.thepwhl.com/en/news/7',
  teaser: null,
  kind: 'article',
  publishedAt: '2026-12-13T14:00:00Z',
  videoId: null,
  source: { name: 'PWHL', homeUrl: 'https://www.thepwhl.com' },
  players: [{ id: 31, firstName: 'Marie-Philip', lastName: 'Poulin' }],
  teams: [{ code: 'MTL', name: 'Montréal Victoire' }],
  ...extra,
})

describe('parseStory', () => {
  it('accepts a well-formed article and video', () => {
    expect(parseStory(story())).toEqual(story())
    const video = story({ kind: 'highlight', videoId: 'abcdefghijk', teaser: 'Goals from Saturday' })
    expect(parseStory(video)).toEqual(video)
  })

  it.each([
    ['an http link', { url: 'http://www.thepwhl.com/a' }],
    ['a javascript link', { url: 'javascript:alert(1)' }],
    ['a relative link', { url: '/en/news/7' }],
    ['a link with credentials', { url: 'https://user:pw@example.com/' }],
    ['an http source home', { source: { name: 'PWHL', homeUrl: 'http://www.thepwhl.com' } }],
    ['an empty title', { title: '' }],
    ['an unknown kind', { kind: 'podcast' }],
    ['a bad date', { publishedAt: 'yesterday' }],
    ['a bad video ID', { kind: 'video', videoId: '"><script>' }],
    ['an article with a video', { videoId: 'abcdefghijk' }],
    ['a video without an ID', { kind: 'press' }],
    ['a bad team code', { teams: [{ code: 'mtl', name: 'Montréal Victoire' }] }],
    ['a bad player', { players: [{ id: 0, firstName: 'A', lastName: 'B' }] }],
    ['a non-string teaser', { teaser: 5 }],
  ])('rejects %s', (_, extra) => {
    expect(parseStory(story(extra))).toBeNull()
  })
})

describe('parseNews', () => {
  it('needs a stories array and a string or null next', () => {
    expect(parseNews({ stories: [story()], next: '2026-12-13T14:00:00Z_7' })).toEqual({
      stories: [story()],
      next: '2026-12-13T14:00:00Z_7',
    })
    expect(parseNews({ stories: [], next: null })).toEqual({ stories: [], next: null })
    expect(parseNews({ stories: [story({ url: 'ftp://x' })], next: null })).toBeNull()
    expect(parseNews({ stories: [], next: 5 })).toBeNull()
    expect(parseNews([])).toBeNull()
  })
})

describe('newsUrl', () => {
  it('adds only the filters given', () => {
    expect(newsUrl()).toBe('/api/news')
    expect(newsUrl({ team: 'MTL', type: 'videos' })).toBe('/api/news?team=MTL&type=videos')
    expect(newsUrl({ player: 31, before: '2026-12-13T14:00:00Z_7' })).toBe(
      '/api/news?player=31&before=2026-12-13T14%3A00%3A00Z_7',
    )
  })
})

describe('isHttpsUrl', () => {
  it('only allows https with a host', () => {
    expect(isHttpsUrl('https://example.com/a')).toBe(true)
    expect(isHttpsUrl('HTTPS://example.com/a')).toBe(true)
    expect(isHttpsUrl('https://')).toBe(false)
    expect(isHttpsUrl(42)).toBe(false)
  })
})
