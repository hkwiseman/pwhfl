// Copyright 2026 Harrison Kyle Wiseman
// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0

import './players.css'
import { useEffect, useState, type ReactNode } from 'react'
import { fetchPlayer, type ApiGoalieGame, type ApiSkaterGame, type PlayerBody } from '../api/players'
import { goalieCard, skaterCard } from '../leaders/leaderData'
import { Card } from '../ui/Card'
import { decimal, initials, minutes, savePct } from '../ui/format'
import { Status, useLoad } from '../ui/load'
import { PillNav } from '../ui/PillNav'
import type { PlayerCardData } from '../ui/PlayerCard'
import { StatTable, type Column } from '../ui/StatTable'
import { TeamChip } from '../ui/TeamChip'
import { chipTeam } from '../ui/teams'
import {
  bio,
  decisionText,
  fullName,
  gameDate,
  gameSavePct,
  opponentText,
  resultText,
  seasonLabel,
  subtitle,
} from './playerData'

type Game = ApiSkaterGame | ApiGoalieGame

const opponent = { key: 'opp', label: 'Opp', title: 'Opponent', render: (g: Game) => opponentText(g) }
const result = { key: 'res', label: 'Result', show: 'wide' as const, render: (g: Game) => resultText(g) }
const fp = {
  key: 'fp',
  label: 'FP',
  title: 'Fantasy points',
  numeric: true,
  highlight: true,
  sortValue: (g: Game) => g.fp,
  render: (g: Game) => decimal(g.fp, 1),
}
const count = <G,>(label: string, title: string, key: string, value: (g: G) => number, wide = true): Column<G> => ({
  key,
  label,
  title,
  numeric: true,
  show: wide ? 'wide' : 'always',
  sortValue: value,
  render: value,
})

// Phones keep the opponent, goals, assists and FP.
const skaterColumns: Column<ApiSkaterGame>[] = [
  opponent,
  result,
  count('G', 'Goals', 'g', (g) => g.g, false),
  count('A', 'Assists', 'a', (g) => g.a, false),
  count('PPP', 'Power-play points', 'ppp', (g) => g.ppp),
  count('SOG', 'Shots on goal', 'sog', (g) => g.sog),
  count('BLK', 'Blocked shots', 'blk', (g) => g.blk),
  count('HIT', 'Hits', 'hit', (g) => g.hit),
  count('FOW', 'Faceoffs won', 'fow', (g) => g.fow),
  count('PIM', 'Penalty minutes', 'pim', (g) => g.pim),
  fp,
]

// Phones keep the opponent, decision, goals against and FP.
const goalieColumns: Column<ApiGoalieGame>[] = [
  opponent,
  result,
  { key: 'dec', label: 'Dec', title: 'Decision', render: (g) => decisionText(g.decision) },
  count('SA', 'Shots against', 'sa', (g) => g.sa),
  count('SV', 'Saves', 'sv', (g) => g.sv),
  count('GA', 'Goals against', 'ga', (g) => g.ga, false),
  {
    key: 'svp',
    label: 'SV%',
    title: 'Save percentage',
    numeric: true,
    show: 'wide',
    sortValue: gameSavePct,
    render: (g) => {
      const pct = gameSavePct(g)
      return pct === null ? '—' : savePct(pct)
    },
  },
  { key: 'toi', label: 'TOI', title: 'Time on ice', numeric: true, show: 'wide', sortValue: (g) => g.seconds, render: (g) => minutes(g.seconds) },
  fp,
]

/** /players/{id}: who she is, her season fantasy totals and her game log. */
export function PlayerPage({ id, season = 0 }: { id: number; season?: number }) {
  const load = useLoad<PlayerBody>((signal) => fetchPlayer(id, season, signal), `${id}:${season}`)
  const name = load.kind === 'ok' ? fullName(load.data.player) : null

  useEffect(() => {
    document.title = `${name ?? 'Player'} · PWHL Fantasy`
  }, [name])

  if (load.kind !== 'ok') {
    return (
      <>
        <h1>{load.kind === 'not-found' ? 'Player not found' : 'Player'}</h1>
        <Status load={load} what="that player" />
      </>
    )
  }
  return <Profile body={load.data} />
}

function Profile({ body }: { body: PlayerBody }) {
  const { player, seasons, season, skater, goalie } = body
  const roster = player.roster
  const label = season === null ? null : seasonLabel(season)
  return (
    <>
      <header className="player-head">
        <span className="avatar avatar--large" aria-hidden="true">
          {initials(fullName(player))}
        </span>
        <div>
          <h1 className="player-head__name">{fullName(player)}</h1>
          <p className="player-head__sub">
            {roster && <TeamChip team={chipTeam(roster.teamCode, roster.teamName)} />}
            <span>{subtitle(player)}</span>
          </p>
        </div>
      </header>

      <dl className="player-bio">
        {bio(player, new Date(), !!goalie && !skater).map((item) => (
          <div key={item.label}>
            <dt>{item.label}</dt>
            <dd>{item.value}</dd>
          </div>
        ))}
      </dl>

      {seasons.length > 1 && season !== null && (
        <PillNav
          label="Season"
          current={`/players/${player.id}?season=${season}`}
          items={seasons.map((s) => ({ label: seasonLabel(s), href: `/players/${player.id}?season=${s}` }))}
        />
      )}

      {season === null ? (
        <Card title="Fantasy">
          <p className="player-empty">No PWHL games on record yet.</p>
        </Card>
      ) : !skater && !goalie ? (
        <Card title={`${label} fantasy`}>
          <p className="player-empty">No games in {label}.</p>
        </Card>
      ) : (
        <>
          {/* FP, FP/G and GP first, then the game log, then every season stat. */}
          {skater && <Highlights title={`${label} fantasy`} card={skaterCard(skater.totals)} />}
          {goalie && <Highlights title={`${label} goalie fantasy`} card={goalieCard(goalie.totals)} />}
          {skater && (
            <GameLog title="Game log">
              <StatTable
                caption={`${fullName(player)}'s ${label} games with fantasy points, oldest first. Column headers sort the table.`}
                columns={skaterColumns}
                rows={skater.games}
                rowKey={(g) => String(g.gameId)}
                rowHeaderLabel="Date"
                rowHeader={(g) => <GameDate startAt={g.startAt} />}
              />
            </GameLog>
          )}
          {goalie && (
            <GameLog title={skater ? 'Goalie game log' : 'Game log'}>
              <StatTable
                caption={`${fullName(player)}'s ${label} games in goal with fantasy points, oldest first. Column headers sort the table.`}
                columns={goalieColumns}
                rows={goalie.games}
                rowKey={(g) => String(g.gameId)}
                rowHeaderLabel="Date"
                rowHeader={(g) => <GameDate startAt={g.startAt} />}
              />
            </GameLog>
          )}
          {skater && <SeasonStats title={`${label} stats`} card={skaterCard(skater.totals)} />}
          {goalie && <SeasonStats title={`${label} goalie stats`} card={goalieCard(goalie.totals)} />}
        </>
      )}
    </>
  )
}

/**
 * A game log card. Phones show a few columns; game rows open no card, so a
 * toggle shows the rest (the table then scrolls sideways).
 */
function GameLog({ title, children }: { title: string; children: ReactNode }) {
  const [all, setAll] = useState(false)
  return (
    <Card title={title}>
      <button type="button" className="btn btn--secondary game-log__toggle" aria-pressed={all} onClick={() => setAll(!all)}>
        Show all columns
      </button>
      <div className={all ? 'game-log game-log--all' : 'game-log'}>{children}</div>
    </Card>
  )
}

/** FP, FP/G and GP: the same numbers as her row on the leaders page. */
function Highlights({ title, card }: { title: string; card: PlayerCardData }) {
  return (
    <Card title={title}>
      <dl className="player-card__highlights player-totals__highlights">
        {card.highlights.map((item) => (
          <div key={item.label}>
            <dt>{item.label}</dt>
            <dd>{item.value}</dd>
          </div>
        ))}
      </dl>
    </Card>
  )
}

/** Every counting stat for the season, below the game log. */
function SeasonStats({ title, card }: { title: string; card: PlayerCardData }) {
  return (
    <Card title={title}>
      <dl className="player-totals__stats">
        {card.stats.map((item) => (
          <div key={item.label}>
            <dt>{item.label}</dt>
            <dd>{item.value}</dd>
          </div>
        ))}
      </dl>
    </Card>
  )
}

function GameDate({ startAt }: { startAt: string }) {
  const d = gameDate(startAt)
  return (
    <time dateTime={d.iso} title={d.long}>
      {d.short}
    </time>
  )
}
