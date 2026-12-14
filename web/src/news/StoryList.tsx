// Copyright 2026 Harrison Kyle Wiseman
// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0

import { useId } from 'react'
import type { ApiStory } from '../api/news'
import { TeamChip } from '../ui/TeamChip'
import { chipTeam } from '../ui/teams'
import { formatAge, formatFull } from './age'
import { VideoPlayer } from './VideoPlayer'

const KIND_LABEL: Record<ApiStory['kind'], string | null> = {
  article: null,
  highlight: 'Highlights',
  press: 'Press conference',
  video: 'Video',
}

/**
 * A list of link-out story cards: source and age, the headline linking to
 * the publisher, an optional teaser, and the teams and players it names.
 * Used on /news now and on team and player pages later.
 */
export function StoryList({ stories, now }: { stories: ApiStory[]; now: Date }) {
  return (
    <ul className="story-list">
      {stories.map((s) => (
        <li key={s.id}>
          <Story story={s} now={now} />
        </li>
      ))}
    </ul>
  )
}

function Story({ story, now }: { story: ApiStory; now: Date }) {
  const titleId = useId()
  const published = new Date(story.publishedAt)
  const host = new URL(story.url).hostname.replace(/^www\./, '')
  const kind = KIND_LABEL[story.kind]
  return (
    <article className="story" aria-labelledby={titleId}>
      <p className="story__meta">
        {kind && (
          <>
            <span className="story__kind">{kind}</span>
            <span aria-hidden="true"> · </span>
          </>
        )}
        <span className="story__source">{story.source.name}</span>
        <span aria-hidden="true"> · </span>
        <time dateTime={story.publishedAt} title={formatFull(published)}>
          {formatAge(published, now)}
        </time>
      </p>
      <h3 id={titleId} className="story__title">
        <a href={story.url} rel="noopener noreferrer">
          {story.title}{' '}
          <span className="visually-hidden">(on {host})</span>
        </a>
      </h3>
      {story.videoId && <VideoPlayer videoId={story.videoId} title={story.title} />}
      {story.teaser && <p className="story__teaser">{story.teaser}</p>}
      {(story.teams.length > 0 || story.players.length > 0) && (
        <ul className="story__tags" aria-label="Mentioned">
          {story.teams.map((t) => (
            <li key={t.code}>
              <a href={`/rosters/${t.code}`} className="story__tag">
                <TeamChip team={chipTeam(t.code, t.name)} />
              </a>
            </li>
          ))}
          {story.players.map((p) => (
            <li key={p.id} className="story__tag story__tag--player">
              {p.firstName} {p.lastName}
            </li>
          ))}
        </ul>
      )}
    </article>
  )
}
