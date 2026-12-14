// Copyright 2026 Harrison Kyle Wiseman
// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0

import './leaders.css'
import { useEffect, useState } from 'react'
import { fetchLeaders, type ApiGoalieLeader, type ApiSkaterLeader, type LeadersBody } from '../api/leaders'
import { Card } from '../ui/Card'
import { decimal, savePct } from '../ui/format'
import { Status, useLoad } from '../ui/load'
import { PillNav } from '../ui/PillNav'
import { PlayerCard, type PlayerCardData } from '../ui/PlayerCard'
import { PlayerCell } from '../ui/PlayerCell'
import { StatTable, type Column } from '../ui/StatTable'
import { fullName } from '../rosters/rosterData'
import { detailLine, goalieCard, LAST_SEASON, savePercentage, skaterCard } from './leaderData'

export type LeadersView = 'skaters' | 'goalies'

const paths: Record<LeadersView, string> = { skaters: '/leaders', goalies: '/leaders/goalies' }

/** The leaders view a URL path shows, or null if it isn't a leaders page. */
export function leadersView(pathname: string): LeadersView | null {
  const path = pathname.length > 1 ? pathname.replace(/\/$/, '') : pathname
  if (path === paths.skaters) return 'skaters'
  if (path === paths.goalies) return 'goalies'
  return null
}

const count = (label: string, title: string, key: string, value: (p: ApiSkaterLeader) => number, wide = true): Column<ApiSkaterLeader> => ({
  key,
  label,
  title,
  numeric: true,
  show: wide ? 'wide' : 'always',
  sortValue: value,
  render: value,
})

// Phones keep FP and FP/G (more columns don't fit next to the
// names); the player card has the rest.
const skaterColumns: Column<ApiSkaterLeader>[] = [
  count('GP', 'Games played', 'gp', (p) => p.gp),
  count('G', 'Goals', 'g', (p) => p.g),
  count('A', 'Assists', 'a', (p) => p.a),
  count('PTS', 'Points', 'pts', (p) => p.g + p.a),
  count('PPP', 'Power-play points', 'ppp', (p) => p.ppp),
  count('SOG', 'Shots on goal', 'sog', (p) => p.sog),
  count('BLK', 'Blocked shots', 'blk', (p) => p.blk),
  count('HIT', 'Hits', 'hit', (p) => p.hit),
  count('FOW', 'Faceoffs won', 'fow', (p) => p.fow),
  count('PIM', 'Penalty minutes', 'pim', (p) => p.pim),
  { key: 'fp', label: 'FP', title: 'Fantasy points', numeric: true, highlight: true, sortValue: (p) => p.fp, render: (p) => decimal(p.fp, 1) },
  { key: 'fpg', label: 'FP/G', title: 'Fantasy points per game', numeric: true, sortValue: (p) => p.fpPerGame, render: (p) => decimal(p.fpPerGame) },
]

// Phones keep FP and FP/G, like skaters.
const goalieColumns: Column<ApiGoalieLeader>[] = [
  { key: 'gp', label: 'GP', title: 'Games played', numeric: true, show: 'wide', sortValue: (g) => g.gp, render: (g) => g.gp },
  { key: 'rec', label: 'W–L–OTL', title: 'Wins, losses, overtime and shootout losses', numeric: true, show: 'wide', render: (g) => `${g.w}–${g.l}–${g.otl}` },
  { key: 'sv', label: 'SV', title: 'Saves', numeric: true, show: 'wide', sortValue: (g) => g.sv, render: (g) => g.sv },
  { key: 'ga', label: 'GA', title: 'Goals against', numeric: true, show: 'wide', sortValue: (g) => g.ga, render: (g) => g.ga },
  {
    key: 'svp',
    label: 'SV%',
    title: 'Save percentage',
    numeric: true,
    show: 'wide',
    sortValue: savePercentage,
    render: (g) => {
      const pct = savePercentage(g)
      return pct === null ? '—' : savePct(pct)
    },
  },
  { key: 'so', label: 'SO', title: 'Shutouts', numeric: true, show: 'wide', sortValue: (g) => g.so, render: (g) => g.so },
  { key: 'fp', label: 'FP', title: 'Fantasy points', numeric: true, highlight: true, sortValue: (g) => g.fp, render: (g) => decimal(g.fp, 1) },
  { key: 'fpg', label: 'FP/G', title: 'Fantasy points per game', numeric: true, sortValue: (g) => g.fpPerGame, render: (g) => decimal(g.fpPerGame) },
]

/**
 * /leaders and /leaders/goalies: last season's fantasy points leaders
 * under the standard scoring, most points first. One response holds both
 * lists, so the Skaters and Goalies pills swap the table in place and
 * update the URL; Back and Forward switch views the same way.
 */
export function LeadersPage({ view: initialView }: { view: LeadersView }) {
  const leaders = useLoad<LeadersBody>((signal) => fetchLeaders(LAST_SEASON.id, signal), String(LAST_SEASON.id))
  const [selected, setSelected] = useState<PlayerCardData | null>(null)
  const [view, setView] = useState(initialView)
  const skaters = view === 'skaters'

  useEffect(() => {
    const onPop = () => {
      const next = leadersView(window.location.pathname)
      if (next) {
        setSelected(null)
        setView(next)
      }
    }
    window.addEventListener('popstate', onPop)
    return () => window.removeEventListener('popstate', onPop)
  }, [])

  const select = (href: string) => {
    const next = leadersView(href)
    if (!next || next === view) return
    window.history.pushState(null, '', href)
    setSelected(null)
    setView(next)
  }

  useEffect(() => {
    document.title = `${skaters ? 'Skater' : 'Goalie'} leaders · PWHL Fantasy`
  }, [skaters])

  const rows = leaders.kind === 'ok' ? leaders.data : null
  return (
    <>
      <h1>Fantasy leaders</h1>
      <p className="page-intro">{LAST_SEASON.label} regular season, standard scoring.</p>
      <PillNav
        label="Leaders"
        current={paths[view]}
        items={[
          { label: 'Skaters', href: paths.skaters },
          { label: 'Goalies', href: paths.goalies },
        ]}
        onSelect={select}
      />
      {leaders.kind !== 'ok' && leaders.kind !== 'loading' && <Status load={leaders} what={`the ${LAST_SEASON.label} leaders`} />}
      {leaders.kind === 'loading' && <p role="status" className="visually-hidden">Loading the leaders…</p>}
      {/* Keyed by view, so switching starts a fresh table (default sort,
          no stale sort announcement) as a page load did. */}
      {(leaders.kind === 'ok' || leaders.kind === 'loading') &&
        (skaters ? (
          <Card key="skaters" title="Skaters">
            <StatTable
              caption={`${LAST_SEASON.label} skaters by fantasy points. Column headers sort the table; select a player for full stats.`}
              columns={skaterColumns}
              rows={rows?.skaters ?? []}
              rowKey={(p) => String(p.id)}
              rowHeaderLabel="Player"
              rowHeader={(p) => (
                <PlayerCell name={fullName(p)} detail={detailLine(p.position, p.teams)} onSelect={() => setSelected(skaterCard(p))} />
              )}
              initialSort={{ key: 'fp', direction: 'descending' }}
              numbered
              loading={leaders.kind === 'loading'}
            />
          </Card>
        ) : (
          <Card key="goalies" title="Goalies">
            <StatTable
              caption={`${LAST_SEASON.label} goalies by fantasy points. Column headers sort the table; select a player for full stats.`}
              columns={goalieColumns}
              rows={rows?.goalies ?? []}
              rowKey={(g) => String(g.id)}
              rowHeaderLabel="Player"
              rowHeader={(g) => (
                <PlayerCell name={fullName(g)} detail={detailLine('G', g.teams)} onSelect={() => setSelected(goalieCard(g))} />
              )}
              initialSort={{ key: 'fp', direction: 'descending' }}
              numbered
              loading={leaders.kind === 'loading'}
            />
          </Card>
        ))}
      <PlayerCard player={selected} onClose={() => setSelected(null)} />
    </>
  )
}
