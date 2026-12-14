// Copyright 2026 Harrison Kyle Wiseman
// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0

import './scores.css'
import { useEffect, useState } from 'react'
import { fetchSchedule, type ApiGame, type ScheduleBody } from '../api/schedule'
import { Card } from '../ui/Card'
import { SelectField } from '../ui/forms'
import { Status, useLoad } from '../ui/load'
import { PillNav } from '../ui/PillNav'
import { TeamChip } from '../ui/TeamChip'
import { chipTeam } from '../ui/teams'
import {
  dateKey,
  dayLabel,
  defaultMonth,
  gameDay,
  gameSummary,
  groupByDay,
  monthLabel,
  seasonMonths,
  statusLabel,
  venueLabel,
  viewerTimeZone,
  winner,
} from './scoresData'
import { ScoresNav } from './ScoresNav'

/** Builds a /scores link that keeps the chosen month and team. */
export function scheduleHref(month: string | undefined, team: string): string {
  const q = new URLSearchParams()
  if (month) q.set('month', month)
  if (team) q.set('team', team)
  const s = q.toString()
  return s ? `/scores?${s}` : '/scores'
}

/**
 * /scores: the season schedule with results, one month at a time. ?month=
 * picks the month (YYYY-MM) and ?team= shows one team's games.
 */
export function SchedulePage({ search = '', timeZone = viewerTimeZone(), today = new Date() }: {
  search?: string
  timeZone?: string
  today?: Date
}) {
  const params = new URLSearchParams(search)
  const schedule = useLoad<ScheduleBody>((signal) => fetchSchedule(undefined, signal), 'schedule')
  const [team, setTeam] = useState(() => (params.get('team') ?? '').toUpperCase())

  useEffect(() => {
    document.title = 'Schedule · PWHL Fantasy'
  }, [])

  // Keep the address shareable when the team changes, without reloading.
  useEffect(() => {
    const url = new URL(window.location.href)
    if (team) url.searchParams.set('team', team)
    else url.searchParams.delete('team')
    window.history.replaceState(null, '', url)
  }, [team])

  if (schedule.kind !== 'ok') {
    return (
      <>
        <h1>Schedule</h1>
        <ScoresNav current="/scores" />
        <Status load={schedule} what={schedule.kind === 'not-found' ? 'a schedule for this season' : 'the schedule'} />
      </>
    )
  }

  const all = schedule.data.games
  const teams = new Map<string, string>()
  for (const g of all) {
    teams.set(g.home.code, g.home.name)
    teams.set(g.visitor.code, g.visitor.name)
  }
  const teamList = [...teams].sort(([, a], [, b]) => a.localeCompare(b))
  const chosenTeam = teams.has(team) ? team : ''
  const games = chosenTeam ? all.filter((g) => g.home.code === chosenTeam || g.visitor.code === chosenTeam) : all

  const months = seasonMonths(all, timeZone)
  const asked = params.get('month') ?? ''
  const month = months.includes(asked) ? asked : defaultMonth(months, dateKey(today, timeZone))
  const days = groupByDay(
    games.filter((g) => gameDay(g, timeZone).startsWith(`${month}-`)),
    timeZone,
  )
  const todayKey = dateKey(today, timeZone)

  return (
    <>
      <h1>Schedule</h1>
      <ScoresNav current="/scores" />

      <div className="schedule-filters">
        <SelectField label="Team" value={chosenTeam} onChange={(e) => setTeam(e.target.value)}>
          <option value="">All teams</option>
          {teamList.map(([code, name]) => (
            <option key={code} value={code}>
              {name}
            </option>
          ))}
        </SelectField>
      </div>

      <PillNav
        label="Months"
        current={scheduleHref(month, chosenTeam)}
        items={months.map((m) => ({ label: monthLabel(m), href: scheduleHref(m, chosenTeam) }))}
      />
      <h2 className="visually-hidden">{month ? monthLabel(month, true) : 'Games'}</h2>

      {days.length === 0 ? (
        <p>
          {chosenTeam ? `${teams.get(chosenTeam)} have no games this month.` : 'No games this month.'}
        </p>
      ) : (
        days.map(({ day, games: list }) => (
          <Card key={day} title={day === todayKey ? `Today · ${dayLabel(day)}` : dayLabel(day)}>
            <ul className="game-list">
              {list.map((g) => (
                <GameRow key={g.id} game={g} timeZone={timeZone} />
              ))}
            </ul>
          </Card>
        ))
      )}
      <p className="schedule-note">Times are shown in your time zone.</p>
    </>
  )
}

function GameRow({ game, timeZone }: { game: ApiGame; timeZone: string }) {
  const won = winner(game)
  const status = statusLabel(game, timeZone)
  return (
    <li className="game-row">
      <p className="visually-hidden">{gameSummary(game, timeZone)}</p>
      <div className="game-row__teams" aria-hidden="true">
        <TeamLine side={game.visitor} goals={game.visitorGoals} state={won === null ? 'none' : won === 'visitor' ? 'won' : 'lost'} />
        <TeamLine side={game.home} goals={game.homeGoals} state={won === null ? 'none' : won === 'home' ? 'won' : 'lost'} />
      </div>
      <div className="game-row__status" aria-hidden="true">
        <span className={game.state === 'live' ? 'game-row__live' : undefined}>{status}</span>
      </div>
      {game.takeover && (
        <p className="game-row__note">
          Takeover Tour{game.venue ? ` · ${venueLabel(game.venue)}` : ''}
        </p>
      )}
    </li>
  )
}

function TeamLine({ side, goals, state }: { side: { code: string; name: string }; goals: number | null; state: 'won' | 'lost' | 'none' }) {
  return (
    <div className={`game-team game-team--${state}`}>
      <TeamChip team={chipTeam(side.code, side.name)} />
      <span className="game-team__name">{side.name}</span>
      <span className="game-team__goals">{goals ?? ''}</span>
    </div>
  )
}
