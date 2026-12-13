// Copyright 2026 Harrison Kyle Wiseman
// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0

import type { ReactNode } from 'react'

export type RosterPlayer = {
  id: string
  /** Jersey number as text, because "00" and "0" differ. */
  number: string
  name: string
  position: string
  /** Null when the league hasn't published it; shown as a dash. */
  shoots: 'L' | 'R' | null
  age: number | null
  /** Height in inches. */
  heightIn: number | null
  /** Fantasy points per game, formatted. Only shown when `fantasy` is on. */
  fpg?: string
  /** Short tags beside the name, such as C (captain) or IR (injured reserve). */
  tags?: { code: string; meaning: string; tone?: 'alert' }[]
}

export type RosterGroup = { label: string; players: RosterPlayer[] }

/** Shown for a value the league hasn't published. Screen readers hear "not listed". */
function Missing() {
  return (
    <>
      <span aria-hidden="true">—</span>
      <span className="visually-hidden">not listed</span>
    </>
  )
}

/** 68 -> 5′8″ (prime and double-prime marks, not quotes). */
export function feetInches(totalInches: number): string {
  const feet = Math.floor(totalInches / 12)
  const inches = totalInches % 12
  return `${feet}′${inches}″`
}

/**
 * A team roster grouped by position. Each group is its own <tbody> with a
 * row header scoped to the group, so screen readers can say "Defense" when
 * moving into those rows.
 */
export function RosterTable({
  caption,
  groups,
  title,
  onSelect,
  fantasy = true,
}: {
  caption: string
  groups: RosterGroup[]
  title?: ReactNode
  /** Show the FP/G column. Off until fantasy points exist. */
  fantasy?: boolean
  /**
   * Opens the player card. Columns hidden on phones (shoots, height) must
   * appear in that card. Without it, names are plain text.
   */
  onSelect?: (player: RosterPlayer) => void
}) {
  return (
    <div className="stat-table">
      {title}
      <table>
        <caption className="visually-hidden">{caption}</caption>
        <thead>
          <tr>
            <th scope="col">Player</th>
            <th scope="col">
              <abbr title="Position">Pos</abbr>
            </th>
            <th scope="col" className="wide-only">
              <abbr title="Shooting hand (catching hand for goalies)">Hand</abbr>
            </th>
            <th scope="col" className="num">
              Age
            </th>
            <th scope="col" className="num wide-only">
              <abbr title="Height">Ht</abbr>
            </th>
            {fantasy && (
              <th scope="col" className="num highlight">
                <abbr title="Fantasy points per game">FP/G</abbr>
              </th>
            )}
          </tr>
        </thead>
        {groups.map((group) => (
          <tbody key={group.label}>
            <tr className="roster-group">
              <th scope="rowgroup" colSpan={fantasy ? 6 : 5}>
                {group.label}
              </th>
            </tr>
            {group.players.map((p) => (
              <tr key={p.id}>
                <th scope="row">
                  <span className="jersey">
                    <span className="visually-hidden">Number </span>
                    {p.number === '' ? <Missing /> : p.number}
                  </span>
                  {onSelect ? (
                    <button type="button" className="roster-name" aria-haspopup="dialog" onClick={() => onSelect(p)}>
                      {p.name}
                    </button>
                  ) : (
                    p.name
                  )}
                  {p.tags?.map((tag) => (
                    <abbr
                      key={tag.code}
                      className={`tag${tag.tone === 'alert' ? ' tag--alert' : ''}`}
                      title={tag.meaning}
                    >
                      {tag.code}
                    </abbr>
                  ))}
                </th>
                <td>{p.position}</td>
                <td className="wide-only">{p.shoots ?? <Missing />}</td>
                <td className="num">{p.age ?? <Missing />}</td>
                <td className="num wide-only">{p.heightIn === null ? <Missing /> : feetInches(p.heightIn)}</td>
                {fantasy && <td className="num highlight">{p.fpg ?? <Missing />}</td>}
              </tr>
            ))}
          </tbody>
        ))}
      </table>
    </div>
  )
}
