// Copyright 2026 Harrison Kyle Wiseman
// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0

import { useState } from 'react'
import { Card } from '../ui/Card'
import { decimal, minutes, savePct, signed } from '../ui/format'
import { PillNav } from '../ui/PillNav'
import { PlayerCard, type PlayerCardData } from '../ui/PlayerCard'
import { PlayerCell } from '../ui/PlayerCell'
import { feetInches, RosterTable, type RosterPlayer } from '../ui/RosterTable'
import { StatTable, type Column } from '../ui/StatTable'
import { TeamChip, type Team } from '../ui/TeamChip'
import {
  gaa,
  GOALIES,
  sampleFantasyPointsPerGame,
  SKATERS,
  svPct,
  TEAMS,
  type Goalie,
  type Skater,
} from './sample'

const fpg = (p: Skater) => sampleFantasyPointsPerGame(p)

const skaterColumns: Column<Skater>[] = [
  { key: 'gp', label: 'GP', title: 'Games played', numeric: true, show: 'wide', sortValue: (p) => p.gp, render: (p) => p.gp },
  { key: 'g', label: 'G', title: 'Goals', numeric: true, sortValue: (p) => p.g, render: (p) => p.g },
  { key: 'a', label: 'A', title: 'Assists', numeric: true, sortValue: (p) => p.a, render: (p) => p.a },
  { key: 'pts', label: 'PTS', title: 'Points', numeric: true, sortValue: (p) => p.g + p.a, render: (p) => p.g + p.a },
  {
    key: 'pm',
    label: '+/−',
    title: 'Plus/minus',
    numeric: true,
    show: 'wide',
    sortValue: (p) => p.plusMinus,
    render: (p) => <span className={p.plusMinus > 0 ? 'gain' : p.plusMinus < 0 ? 'loss' : undefined}>{signed(p.plusMinus)}</span>,
  },
  { key: 'sog', label: 'SOG', title: 'Shots on goal', numeric: true, show: 'wide', sortValue: (p) => p.sog, render: (p) => p.sog },
  { key: 'pim', label: 'PIM', title: 'Penalty minutes', numeric: true, show: 'wide', sortValue: (p) => p.pim, render: (p) => p.pim },
  { key: 'toi', label: 'TOI/GP', title: 'Time on ice per game', numeric: true, show: 'wide', sortValue: (p) => p.toiSeconds, render: (p) => minutes(p.toiSeconds) },
  { key: 'fpg', label: 'FP/G', title: 'Fantasy points per game', numeric: true, highlight: true, sortValue: fpg, render: (p) => decimal(fpg(p)) },
]

const goalieColumns: Column<Goalie>[] = [
  { key: 'gp', label: 'GP', title: 'Games played', numeric: true, sortValue: (g) => g.gp, render: (g) => g.gp },
  { key: 'rec', label: 'W–L–OTL', title: 'Wins, losses, overtime losses', numeric: true, show: 'wide', render: (g) => `${g.w}–${g.l}–${g.otl}` },
  { key: 'gaa', label: 'GAA', title: 'Goals against average', numeric: true, sortValue: gaa, render: (g) => decimal(gaa(g)) },
  { key: 'svp', label: 'SV%', title: 'Save percentage', numeric: true, sortValue: svPct, render: (g) => savePct(svPct(g)) },
  { key: 'so', label: 'SO', title: 'Shutouts', numeric: true, show: 'wide', sortValue: (g) => g.shutouts, render: (g) => g.shutouts },
]

function skaterCard(p: Skater): PlayerCardData {
  return {
    name: p.name,
    subtitle: `${p.position === 'D' ? 'Defense' : 'Forward'} · ${p.team.name}`,
    highlights: [
      { label: 'FP/G', value: decimal(fpg(p)) },
      { label: 'Points', value: String(p.g + p.a) },
      { label: 'GP', value: String(p.gp) },
    ],
    stats: [
      { label: 'Goals', value: String(p.g) },
      { label: 'Assists', value: String(p.a) },
      { label: 'Plus/minus', value: signed(p.plusMinus) },
      { label: 'Shots on goal', value: String(p.sog) },
      { label: 'Penalty minutes', value: String(p.pim) },
      { label: 'Time on ice per game', value: minutes(p.toiSeconds) },
    ],
  }
}

function goalieCard(g: Goalie): PlayerCardData {
  return {
    name: g.name,
    subtitle: `Goalie · ${g.team.name}`,
    highlights: [
      { label: 'SV%', value: savePct(svPct(g)) },
      { label: 'GAA', value: decimal(gaa(g)) },
      { label: 'GP', value: String(g.gp) },
    ],
    stats: [
      { label: 'Wins', value: String(g.w) },
      { label: 'Losses', value: String(g.l) },
      { label: 'Overtime losses', value: String(g.otl) },
      { label: 'Shutouts', value: String(g.shutouts) },
      { label: 'Saves', value: String(g.shotsAgainst - g.goalsAgainst) },
      { label: 'Goals against', value: String(g.goalsAgainst) },
    ],
  }
}

function rosterCard(p: RosterPlayer, team: Team): PlayerCardData {
  return {
    name: p.name,
    subtitle: `#${p.number} · ${p.position} · ${team.name}`,
    highlights: [
      { label: 'FP/G', value: p.fpg ?? '—' },
      { label: 'Age', value: String(p.age ?? '—') },
    ],
    stats: [
      { label: 'Position', value: p.position },
      { label: 'Shoots', value: p.shoots === 'L' ? 'Left' : p.shoots === 'R' ? 'Right' : '—' },
      { label: 'Height', value: p.heightIn === null ? '—' : feetInches(p.heightIn) },
    ],
  }
}

/** Every table pattern, with made-up players. */
export function TablesSection() {
  const [selected, setSelected] = useState<PlayerCardData | null>(null)

  return (
    <>
      <h2 id="tables">Tables</h2>
      <p>
        Column headers sort. On phones, the columns marked &ldquo;wide&rdquo; hide and the player
        card shows them. Select a player to open it.
      </p>
      <PillNav
        label="Leaders"
        current="/style-guide"
        items={[
          { label: 'Skaters', href: '/style-guide' },
          { label: 'Goalies', href: '#goalies' },
          { label: 'Rookies', href: '#tables' },
        ]}
      />
      <Card title="Skater leaders" action={{ label: 'All skaters', href: '#tables' }}>
        <StatTable
          caption="Skater leaders, sample data. Column headers sort the table; select a player for full stats."
          columns={skaterColumns}
          rows={SKATERS}
          rowKey={(p) => p.id}
          rowHeaderLabel="Player"
          rowHeader={(p) => (
            <PlayerCell name={p.name} detail={`${p.position} · ${p.team.code}`} onSelect={() => setSelected(skaterCard(p))} />
          )}
          initialSort={{ key: 'pts', direction: 'descending' }}
          numbered
        />
      </Card>

      <div id="goalies">
        <Card title="Goalie leaders">
          <StatTable
            caption="Goalie leaders, sample data"
            columns={goalieColumns}
            rows={GOALIES}
            rowKey={(g) => g.id}
            rowHeaderLabel="Player"
            rowHeader={(g) => (
              <PlayerCell name={g.name} detail={`G · ${g.team.code}`} onSelect={() => setSelected(goalieCard(g))} />
            )}
            initialSort={{ key: 'svp', direction: 'descending' }}
          />
        </Card>
      </div>

      <Card title="Seattle Torrent roster">
        <RosterTable
          caption="Seattle Torrent roster, sample data, grouped by position"
          onSelect={(p) => setSelected(rosterCard(p, TEAMS.SEA))}
          groups={[
            {
              label: 'Forwards',
              players: [
                { id: 'ava-lindqvist', number: '7', name: 'Ava Lindqvist', position: 'C', shoots: 'L', age: 26, heightIn: 68, fpg: '2.20', tags: [{ code: 'A', meaning: 'Alternate captain' }] },
                { id: 'noor-haddad', number: '19', name: 'Noor Haddad', position: 'RW', shoots: 'R', age: 24, heightIn: 66, fpg: '1.41', tags: [{ code: 'IR', meaning: 'Injured reserve', tone: 'alert' }] },
              ],
            },
            {
              label: 'Defense',
              players: [
                { id: 'greta-solberg', number: '4', name: 'Greta Solberg', position: 'LD', shoots: 'L', age: 29, heightIn: 70, fpg: '1.62', tags: [{ code: 'C', meaning: 'Captain' }] },
              ],
            },
            {
              label: 'Goalies',
              players: [{ id: 'kira-matsuda', number: '31', name: 'Kira Matsuda', position: 'G', shoots: 'L', age: 27, heightIn: 69, fpg: '3.05' }],
            },
          ]}
        />
      </Card>

      <Card title="Loading">
        <StatTable caption="Loading example" columns={skaterColumns.slice(0, 3)} rows={[]} rowKey={(p) => p.id} rowHeaderLabel="Player" rowHeader={(p) => p.name} loading />
      </Card>
      <Card title="Empty">
        <StatTable
          caption="Empty example"
          columns={skaterColumns.slice(0, 3)}
          rows={[]}
          rowKey={(p) => p.id}
          rowHeaderLabel="Player"
          rowHeader={(p) => p.name}
          emptyMessage="No games played yet this week. Stats appear after the first puck drop."
        />
      </Card>

      <p className="team-chips">
        {Object.values(TEAMS).map((team) => (
          <TeamChip key={team.code} team={team} />
        ))}
      </p>

      <PlayerCard player={selected} onClose={() => setSelected(null)} />
    </>
  )
}
