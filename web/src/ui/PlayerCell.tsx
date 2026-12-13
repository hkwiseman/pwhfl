// Copyright 2026 Harrison Kyle Wiseman
// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0

import { initials } from './format'

type PlayerCellProps = {
  name: string
  /** Second line, such as "F · MIN". */
  detail: string
  /** Opens the player card. */
  onSelect: () => void
}

/**
 * The player column: initials avatar, name, and position and team below.
 * The whole cell is one button that opens the player card, so it's a big
 * tap target on phones. aria-haspopup tells screen readers a dialog opens.
 */
export function PlayerCell({ name, detail, onSelect }: PlayerCellProps) {
  return (
    <button type="button" className="player-cell" aria-haspopup="dialog" onClick={onSelect}>
      <span className="avatar" aria-hidden="true">
        {initials(name)}
      </span>
      <span className="player-cell__text">
        <span className="player-cell__name">{name}</span>
        <span className="player-cell__detail">{detail}</span>
      </span>
    </button>
  )
}
