// Copyright 2026 Harrison Kyle Wiseman
// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0

import { type CSSProperties, useId, useRef } from 'react'

/**
 * Snowflakes that fall onto "Fantasy". Fixed values (not random per render)
 * so the animation looks the same every time and in tests.
 * x: across the word (%), land: where the flake stops (em from the top of
 * the line, roughly the top of the letter below it), delay: seconds,
 * drift: sideways start offset (em), size: em.
 */
const FLAKES = [
  { x: 4, land: 0.22, delay: 0.31, drift: 0.12, size: 0.11 },
  { x: 9, land: 0.22, delay: 0.05, drift: -0.2, size: 0.09 },
  { x: 13, land: 0.48, delay: 0.52, drift: 0.25, size: 0.13 },
  { x: 24, land: 0.48, delay: 0.18, drift: -0.08, size: 0.11 },
  { x: 29, land: 0.48, delay: 0.64, drift: 0.18, size: 0.09 },
  { x: 33, land: 0.3, delay: 0.09, drift: 0.05, size: 0.13 },
  { x: 40, land: 0.48, delay: 0.42, drift: -0.22, size: 0.11 },
  { x: 44, land: 0.48, delay: 0.27, drift: 0.28, size: 0.09 },
  { x: 52, land: 0.48, delay: 0.58, drift: -0.12, size: 0.13 },
  { x: 57, land: 0.48, delay: 0.0, drift: 0.1, size: 0.11 },
  { x: 63, land: 0.48, delay: 0.36, drift: -0.25, size: 0.09 },
  { x: 68, land: 0.3, delay: 0.14, drift: 0.22, size: 0.11 },
  { x: 74, land: 0.48, delay: 0.69, drift: -0.05, size: 0.13 },
  { x: 79, land: 0.48, delay: 0.23, drift: 0.15, size: 0.09 },
  { x: 86, land: 0.48, delay: 0.47, drift: -0.18, size: 0.11 },
  { x: 92, land: 0.48, delay: 0.11, drift: 0.2, size: 0.13 },
]

const WORD = 'Fantasy'

/** sessionStorage key set once the logo has played in this browser tab. */
const PLAYED_KEY = 'pwhfl:wordmark-played'

/** Decided once per page load, so re-renders (and StrictMode) agree. */
let playOnLoad: boolean | undefined

/**
 * True only on the first page of a visit (one browser tab session). Every
 * tab in the site is a full page load, so without this the logo would replay
 * each time someone changes tabs. If storage is blocked, it plays every time.
 */
function isFirstPageOfVisit(): boolean {
  if (playOnLoad === undefined) {
    try {
      playOnLoad = sessionStorage.getItem(PLAYED_KEY) === null
      sessionStorage.setItem(PLAYED_KEY, '1')
    } catch {
      playOnLoad = true
    }
  }
  return playOnLoad
}

/**
 * Header logo: "PWHL", an ice crystal, and "Fantasy" with snow on it.
 *
 * On the first page of a visit (and again on hover or keyboard focus) the
 * crystal draws itself in and turns, flakes fall, and snow builds up on the
 * upward-facing edges of the letters. Later pages in the same visit show the
 * finished logo. With Reduce Motion on, only the finished, snowy logo shows.
 *
 * "Fantasy" stays real text (made transparent) so it keeps its place on the
 * line, can be selected, and gives the link its name. The colored letters and
 * the snow are drawn by an SVG on top, hidden from screen readers.
 */
export function Wordmark() {
  const linkRef = useRef<HTMLAnchorElement>(null)
  const maskId = `${useId()}snow`

  /** Restarts the animation by taking the class off and putting it back. */
  function replay() {
    const link = linkRef.current
    if (!link) return
    link.classList.remove('wordmark--play')
    void link.offsetWidth // forces a reflow so the browser sees a fresh start
    link.classList.add('wordmark--play')
  }

  return (
    <a
      ref={linkRef}
      className={`site-header__brand wordmark${isFirstPageOfVisit() ? ' wordmark--play' : ''}`}
      href="/"
      onMouseEnter={replay}
      onFocus={replay}
    >
      PWHL{' '}
      <svg className="wordmark__crystal" viewBox="0 0 20 20" aria-hidden="true" focusable="false">
        <path
          className="wordmark__arms"
          pathLength={1}
          d="M10 10V2M10 10v8M10 10L3.1 6M10 10l6.9 4M10 10L3.1 14M10 10l6.9-4"
        />
        <path
          className="wordmark__tips"
          pathLength={1}
          d="M8 3.6l2 1.6 2-1.6M8 16.4l2-1.6 2 1.6M3.6 8.6l2.5-.4-.9-2.4M16.4 11.4l-2.5.4.9 2.4M3.6 11.4l2.5.4-.9 2.4M16.4 8.6l-2.5-.4.9-2.4"
        />
      </svg>
      <span className="wordmark__word">
        <span className="wordmark__text">{WORD}</span>
        <svg className="wordmark__art" aria-hidden="true" focusable="false">
          <defs>
            {/* Snow = the word minus the same word shifted down: only the
                letters' top edges are left. */}
            <mask id={maskId} maskUnits="userSpaceOnUse" x="-10%" y="-50%" width="120%" height="200%">
              <text className="wordmark__glyphs" x="0" y="0.987em" fill="#fff">
                {WORD}
              </text>
              <text className="wordmark__glyphs wordmark__cut" x="0" y="0.987em" fill="#000">
                {WORD}
              </text>
            </mask>
          </defs>
          <text className="wordmark__glyphs wordmark__ice" x="0" y="0.987em">
            {WORD}
          </text>
          <rect
            className="wordmark__snow"
            x="-10%"
            y="-50%"
            width="120%"
            height="200%"
            mask={`url(#${maskId})`}
          />
        </svg>
        <span className="wordmark__flakes" aria-hidden="true">
          {FLAKES.map((f) => (
            <i
              key={f.x}
              style={
                {
                  '--x': `${f.x}%`,
                  '--land': `${f.land}em`,
                  '--delay': `${f.delay}s`,
                  '--drift': `${f.drift}em`,
                  '--size': `${f.size}em`,
                } as CSSProperties
              }
            />
          ))}
        </span>
      </span>
    </a>
  )
}
