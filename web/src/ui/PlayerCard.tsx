// Copyright 2026 Harrison Kyle Wiseman
// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0

import { useEffect, useId, useRef } from 'react'
import { initials } from './format'

export type PlayerCardData = {
  name: string
  /** Such as "Forward · Minnesota Frost". */
  subtitle: string
  /** Up to three big numbers at the top; the first is accented. */
  highlights: { label: string; value: string }[]
  /** Every stat, label and value. */
  stats: { label: string; value: string }[]
  /** Heading above `stats`. Default "Season stats". */
  statsTitle?: string
  /** Link to the full player page, once one exists. */
  href?: string
}

/**
 * Full stats for one player in a modal dialog: a sheet from the bottom on
 * phones, a centered panel on wider screens.
 *
 * Built on the native <dialog> element, which traps focus, closes on Esc
 * and is announced as a dialog. We also close it when the backdrop is
 * clicked, and put focus back on whatever opened it.
 */
export function PlayerCard({ player, onClose }: { player: PlayerCardData | null; onClose: () => void }) {
  const ref = useRef<HTMLDialogElement>(null)
  const opener = useRef<HTMLElement | null>(null)
  const titleId = useId()

  useEffect(() => {
    const dialog = ref.current
    if (!dialog) return
    if (player && !dialog.open) {
      opener.current = document.activeElement as HTMLElement | null
      dialog.showModal()
    } else if (!player && dialog.open) {
      dialog.close()
    }
  }, [player])

  // Clicking the dimmed backdrop closes the card too. (Keyboard users have
  // Esc and the close button.) A click whose target is the <dialog> itself,
  // not anything inside it, landed on the backdrop.
  useEffect(() => {
    const dialog = ref.current
    if (!dialog) return
    const onClick = (event: MouseEvent) => {
      if (event.target === dialog) dialog.close()
    }
    dialog.addEventListener('click', onClick)
    return () => dialog.removeEventListener('click', onClick)
  }, [])

  function handleClose() {
    onClose()
    opener.current?.focus()
  }

  return (
    <dialog
      ref={ref}
      className="player-card"
      aria-labelledby={titleId}
      onClose={handleClose}
    >
      {player && (
        <div className="player-card__inner">
          <div className="player-card__head">
            <span className="avatar avatar--large" aria-hidden="true">
              {initials(player.name)}
            </span>
            <div>
              <h2 id={titleId} className="player-card__name">
                {player.name}
              </h2>
              <p className="player-card__subtitle">{player.subtitle}</p>
            </div>
            <button
              type="button"
              className="player-card__close"
              aria-label="Close player card"
              onClick={() => ref.current?.close()}
            >
              <span aria-hidden="true">✕</span>
            </button>
          </div>
          <dl className="player-card__highlights">
            {player.highlights.map((item) => (
              <div key={item.label}>
                <dt>{item.label}</dt>
                <dd>{item.value}</dd>
              </div>
            ))}
          </dl>
          <h3 className="player-card__section">{player.statsTitle ?? 'Season stats'}</h3>
          <dl className="player-card__stats">
            {player.stats.map((item) => (
              <div key={item.label}>
                <dt>{item.label}</dt>
                <dd>{item.value}</dd>
              </div>
            ))}
          </dl>
          {player.href && (
            <a className="player-card__link" href={player.href}>
              Full player page
            </a>
          )}
        </div>
      )}
    </dialog>
  )
}
