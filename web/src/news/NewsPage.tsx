// Copyright 2026 Harrison Kyle Wiseman
// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0

import './news.css'
import { useEffect, useState } from 'react'
import { fetchNews, type ApiStory } from '../api/news'
import { Card } from '../ui/Card'
import { StoryList } from './StoryList'

type State =
  | { kind: 'loading' }
  | { kind: 'failed' }
  | { kind: 'ok'; stories: ApiStory[]; next: string | null; loadingMore: boolean; moreFailed: boolean }

/** /news: the latest headlines from publishers that have agreed to be listed. */
export function NewsPage() {
  const [state, setState] = useState<State>({ kind: 'loading' })
  const [now] = useState(() => new Date())

  useEffect(() => {
    document.title = 'News · PWHL Fantasy'
    const controller = new AbortController()
    fetchNews({}, controller.signal).then(
      (r) =>
        setState(
          r.kind === 'ok'
            ? { kind: 'ok', stories: r.data.stories, next: r.data.next, loadingMore: false, moreFailed: false }
            : { kind: 'failed' },
        ),
      () => {}, // aborted because the page changed
    )
    return () => controller.abort()
  }, [])

  async function loadMore() {
    if (state.kind !== 'ok' || !state.next || state.loadingMore) return
    setState({ ...state, loadingMore: true, moreFailed: false })
    const r = await fetchNews({ before: state.next })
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
      <p className="news-note">Headlines link to the publishers&rsquo; own sites. We don&rsquo;t copy their articles.</p>
      {state.kind === 'loading' && <p role="status">Loading the news…</p>}
      {state.kind === 'failed' && (
        <p role="alert">The news couldn&rsquo;t be loaded right now. Please try again in a minute.</p>
      )}
      {state.kind === 'ok' && (
        <Card title="Latest">
          {state.stories.length === 0 ? (
            <p>No headlines yet. Stories will appear here once publishers are switched on.</p>
          ) : (
            <>
              <StoryList stories={state.stories} now={now} />
              {state.next && (
                <div className="news-more">
                  <button type="button" className="btn btn--secondary" onClick={loadMore} disabled={state.loadingMore}>
                    {state.loadingMore ? 'Loading…' : 'More stories'}
                  </button>
                </div>
              )}
              {state.moreFailed && <p role="alert">More stories couldn&rsquo;t be loaded. Please try again.</p>}
            </>
          )}
        </Card>
      )}
    </>
  )
}
