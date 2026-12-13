// Copyright 2026 Harrison Kyle Wiseman
// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0

import './scores.css'
import { useEffect } from 'react'
import { fetchStandings, type ApiTable, type StandingsBody } from '../api/schedule'
import { Card } from '../ui/Card'
import { signed } from '../ui/format'
import { Status, useLoad } from '../ui/load'
import { PillNav } from '../ui/PillNav'
import { StatTable, type Column } from '../ui/StatTable'
import { TeamChip } from '../ui/TeamChip'
import { chipTeam } from '../ui/teams'
import { ScoresNav } from './ScoresNav'
import { tableRow, type TableRow } from './scoresData'

// Not sortable: the order is the league's, tiebreakers included.
const COLUMNS: Column<TableRow>[] = [
  { key: 'gp', label: 'GP', title: 'Games played', numeric: true, render: (r) => r.gp },
  { key: 'w', label: 'W', title: 'Regulation wins', numeric: true, render: (r) => r.w },
  { key: 'otw', label: 'OTW', title: 'Overtime and shootout wins', numeric: true, render: (r) => r.otw },
  { key: 'otl', label: 'OTL', title: 'Overtime and shootout losses', numeric: true, render: (r) => r.otl },
  { key: 'l', label: 'L', title: 'Regulation losses', numeric: true, render: (r) => r.l },
  { key: 'pts', label: 'PTS', title: 'Points', numeric: true, highlight: true, render: (r) => r.pts },
  { key: 'gf', label: 'GF', title: 'Goals for', numeric: true, render: (r) => r.gf },
  { key: 'ga', label: 'GA', title: 'Goals against', numeric: true, render: (r) => r.ga },
  { key: 'diff', label: 'DIFF', title: 'Goal difference', numeric: true, render: (r) => signed(r.diff) },
]

/**
 * /scores/standings: the table by conference (when the season has them)
 * or for the whole league (?view=league).
 */
export function StandingsPage({ search = '' }: { search?: string }) {
  const standings = useLoad<StandingsBody>((signal) => fetchStandings(signal), 'standings')
  useEffect(() => {
    document.title = 'Standings · PWHL Fantasy'
  }, [])

  if (standings.kind !== 'ok') {
    return (
      <>
        <h1>Standings</h1>
        <ScoresNav current="/scores/standings" />
        <Status load={standings} what={standings.kind === 'not-found' ? 'standings for this season' : 'the standings'} />
      </>
    )
  }

  const { league, conferences } = standings.data
  const hasConferences = conferences.length > 0
  const showLeague = !hasConferences || new URLSearchParams(search).get('view') === 'league'
  const tables = showLeague ? [league] : conferences

  return (
    <>
      <h1>Standings</h1>
      <ScoresNav current="/scores/standings" />
      {hasConferences && (
        <PillNav
          label="Standings view"
          current={showLeague ? '/scores/standings?view=league' : '/scores/standings'}
          items={[
            { label: 'Conference', href: '/scores/standings' },
            { label: 'League', href: '/scores/standings?view=league' },
          ]}
        />
      )}
      {tables.map((t) => (
        <StandingsCard key={t.name} table={t} />
      ))}
      <p className="schedule-note">
        3 points for a regulation win, 2 for an overtime or shootout win, 1 for an overtime or shootout loss. Ties go
        to fewer games played, then regulation wins, regulation and overtime wins, total wins, head to head, goal
        difference and goals for.
      </p>
    </>
  )
}

function StandingsCard({ table }: { table: ApiTable }) {
  const rows = table.rows.map(tableRow)
  const title = table.name
  return (
    <Card title={title}>
      <StatTable
        caption={`${title} standings, in league order.`}
        columns={COLUMNS}
        rows={rows}
        rowKey={(r) => r.code}
        rowHeaderLabel="Team"
        rowHeader={(r) => (
          <span className="standings-team">
            <span className="standings-team__rank">{r.rank}</span>
            <span aria-hidden="true">
              <TeamChip team={chipTeam(r.code, r.name)} />
            </span>
            <span className="standings-team__name">{r.name}</span>
          </span>
        )}
        emptyMessage="No games have been played yet."
      />
    </Card>
  )
}
