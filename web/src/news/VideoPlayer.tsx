// Copyright 2026 Harrison Kyle Wiseman
// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0

import { useState } from 'react'

const VIDEO_ID = /^[A-Za-z0-9_-]{11}$/

/** YouTube's medium thumbnail (320×180) for a video. */
export function thumbnailUrl(videoId: string): string {
  return `https://i.ytimg.com/vi/${videoId}/mqdefault.jpg`
}

/** YouTube's privacy-enhanced player, started on load because the reader asked for it. */
export function embedUrl(videoId: string): string {
  return `https://www.youtube-nocookie.com/embed/${videoId}?autoplay=1&rel=0`
}

/**
 * A YouTube video that loads only when the reader asks. Until then it is
 * a thumbnail button, so no YouTube player or cookies load with the page.
 * The player is YouTube's own, with its branding, as the API terms require.
 */
export function VideoPlayer({ videoId, title }: { videoId: string; title: string }) {
  const [playing, setPlaying] = useState(false)
  if (!VIDEO_ID.test(videoId)) return null
  if (playing) {
    return (
      <div className="video">
        <iframe
          className="video__frame"
          src={embedUrl(videoId)}
          title={`YouTube video player: ${title}`}
          allow="autoplay; encrypted-media; picture-in-picture; fullscreen"
          allowFullScreen
          referrerPolicy="strict-origin-when-cross-origin"
        />
      </div>
    )
  }
  return (
    <div className="video">
      <button type="button" className="video__start" onClick={() => setPlaying(true)}>
        <img className="video__thumb" src={thumbnailUrl(videoId)} alt="" width={320} height={180} loading="lazy" />
        <span className="video__play" aria-hidden="true">
          <svg viewBox="0 0 24 24" width="20" height="20" focusable="false">
            <path d="M8 5v14l11-7z" fill="currentColor" />
          </svg>
        </span>
        <span className="visually-hidden">Play video: {title}</span>
      </button>
      <p className="video__credit">Plays from YouTube</p>
    </div>
  )
}
