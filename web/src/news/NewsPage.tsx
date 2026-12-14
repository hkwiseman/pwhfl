// Copyright 2026 Harrison Kyle Wiseman
// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0

import './news.css'
import { useEffect, useState } from 'react'
import { fetchNews, type ApiStory } from '../api/news'
import { Card } from '../ui/Card'
import { PillNav } from '../ui/PillNav'
import { StoryList } from './StoryList'

type State =
  | { kind: 'loading' }
  | { kind: 'failed' }
  | { kind: 'ok'; stories: ApiStory[]; next: string | null; loadingMore: boolean; moreFailed: boolean }

export type NewsView = 'all' | 'articles' | 'videos'

const VIEWS: Record<NewsView, { href: string; label: string; heading: string; type?: 'articles' | 'videos'; empty: string; more: string }> = {
  all: { href: '/news', label: 'All', heading: 'Latest', empty: 'No headlines or videos yet. They will appear here once sources are switched on.', more: 'More stories' },
  articles: { href: '/news/articles', label: 'Articles', heading: 'Articles', type: 'articles', empty: 'No headlines yet. Stories will appear here once publishers are switched on.', more: 'More articles' },
  videos: { href: '/news/videos', label: 'Videos', heading: 'Highlights and press conferences', type: 'videos', empty: 'No videos yet. Highlights and press conferences will appear here once YouTube channels are switched on.', more: 'More videos' },
}

/**
 * /news, /news/articles and /news/videos: the latest headlines and YouTube
 * videos from sources that have agreed to be listed.
 */
export function NewsPage({ view = 'all' }: { view?: NewsView }) {
  const v = VIEWS[view]
  const [state, setState] = useState<State>({ kind: 'loading' })
  const [now] = useState(() => new Date())

  useEffect(() => {
    document.title = 'News · PWHL Fantasy'
    const controller = new AbortController()
    fetchNews({ type: v.type }, controller.signal).then(
      (r) =>
        setState(
          r.kind === 'ok'
            ? { kind: 'ok', stories: r.data.stories, next: r.data.next, loadingMore: false, moreFailed: false }
            : { kind: 'failed' },
        ),
      () => {}, // aborted because the page changed
    )
    return () => controller.abort()
  }, [v.type])

  async function loadMore() {
    if (state.kind !== 'ok' || !state.next || state.loadingMore) return
    setState({ ...state, loadingMore: true, moreFailed: false })
    const r = await fetchNews({ type: v.type, before: state.next })
    setState((s) => {
      if (s.kind !== 'ok') return s
      if (r.kind !== 'ok') return { ...s, loadingMore: false, moreFailed: true }
      const seen = new Set(s.stories.map((x) => x.id))
      const fresh = r.data.stories.filter((x) => !seen.has(x.id))
      return { kind: 'ok', stories: [...s.stories, ...fresh], next: r.data.next, loadingMore: false, moreFailed: false }
    })
  }

  return (
    <>
      <h1>News</h1>
      <p className="news-note">
        Headlines link to the publishers&rsquo; own sites. We don&rsquo;t copy their articles. Videos play from YouTube.
      </p>
      <PillNav
        label="News type"
        items={(Object.keys(VIEWS) as NewsView[]).map((k) => ({ href: VIEWS[k].href, label: VIEWS[k].label }))}
        current={v.href}
      />
      {state.kind === 'loading' && <p role="status">Loading the news…</p>}
      {state.kind === 'failed' && (
        <p role="alert">The news couldn&rsquo;t be loaded right now. Please try again in a minute.</p>
      )}
      {state.kind === 'ok' && (
        <Card title={v.heading}>
          {state.stories.length === 0 ? (
            <p>{v.empty}</p>
          ) : (
            <>
              <StoryList stories={state.stories} now={now} />
              {state.next && (
                <div className="news-more">
                  <button type="button" className="btn btn--secondary" onClick={loadMore} disabled={state.loadingMore}>
                    {state.loadingMore ? 'Loading…' : v.more}
                  </button>
                </div>
              )}
              {state.moreFailed && <p role="alert">{v.more} couldn&rsquo;t be loaded. Please try again.</p>}
            </>
          )}
        </Card>
      )}
    </>
  )
}
