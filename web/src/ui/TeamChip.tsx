// Copyright 2026 Harrison Kyle Wiseman
// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0

import type { CSSProperties } from 'react'
import { chipTextColor } from './teamColors'

export type Team = {
  /** Short code, such as "MIN". */
  code: string
  /** Full name, such as "Minnesota Frost". */
  name: string
  /** Chip fill as #rrggbb: the main color of the home jersey. Decorative only: the code is always shown. */
  color: string
  /** Left stripe as #rrggbb: the jersey's accent color. */
  stripe: string
}

/**
 * A small chip in the team's jersey colors with its code inside. The full
 * team name is the accessible name, so screen readers say "Minnesota Frost",
 * not "M I N". Text is white or dark navy, whichever contrasts more.
 */
export function TeamChip({ team }: { team: Team }) {
  const style = {
    '--chip-fill': team.color,
    '--chip-stripe': team.stripe,
    '--chip-text': chipTextColor(team.color),
  } as CSSProperties
  return (
    <span className="team-chip" style={style} role="img" aria-label={team.name}>
      <span aria-hidden="true">{team.code}</span>
    </span>
  )
}
