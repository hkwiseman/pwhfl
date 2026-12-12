export type Team = {
  /** Short code, such as "MIN". */
  code: string
  /** Full name, such as "Minnesota Frost". */
  name: string
  /** Team color as #rrggbb. Decorative only: the code is always shown. */
  color: string
}

/**
 * A small square in the team's color with its code inside. The full team
 * name is the accessible name, so screen readers say "Minnesota Frost",
 * not "M I N".
 */
export function TeamChip({ team }: { team: Team }) {
  return (
    <span className="team-chip" style={{ backgroundColor: team.color }} role="img" aria-label={team.name}>
      <span aria-hidden="true">{team.code}</span>
    </span>
  )
}
