// Copyright 2026 Harrison Kyle Wiseman
// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0

import './rosters.css'
import { useEffect, useState } from 'react'
import { fetchRoster, fetchTeams, type ApiPlayer, type ApiTeam, type Result, type RosterBody, type TeamsBody } from '../api/rosters'
import { Card } from '../ui/Card'
import { PillNav } from '../ui/PillNav'
import { PlayerCard, type PlayerCardData } from '../ui/PlayerCard'
import { RosterTable } from '../ui/RosterTable'
import { TeamChip } from '../ui/TeamChip'
import { chipTeam } from '../ui/teams'
import { fullName, groupRoster, playerCard } from './rosterData'

type Load<T> = Result<T> | { kind: 'loading' }

/** Loads with `fetcher` and cancels the request if the page changes first. */
function useLoad<T>(fetcher: (signal: AbortSignal) => Promise<Result<T>>, key: string): Load<T> {
  const [state, setState] = useState<{ key: string; result: Load<T> }>({ key, result: { kind: 'loading' } })
  useEffect(() => {
    const controller = new AbortController()
    fetcher(controller.signal).then(
      (result) => setState({ key, result }),
      () => {}, // aborted because the page changed; nothing to show
    )
    return () => controller.abort()
    // `fetcher` is rebuilt each render; `key` says when it really changed.
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [key])
  return state.key === key ? state.result : { kind: 'loading' }
}

/** A polite status line for loading and error states. */
function Status({ load, what }: { load: Load<unknown>; what: string }) {
  if (load.kind === 'loading') return <p role="status">Loading {what}…</p>
  if (load.kind === 'not-found') return <p role="alert">We couldn&rsquo;t find {what}.</p>
  return (
    <p role="alert">
      {what[0]!.toUpperCase() + what.slice(1)} couldn&rsquo;t be loaded right now. Please try again in a minute.
    </p>
  )
}

/**
 * /rosters lists the teams, and /rosters/MTL shows one team's players and
 * staff. `code` is the part after /rosters/, if any.
 */
export function RostersPage({ code }: { code?: string }) {
  const teams = useLoad<TeamsBody>((signal) => fetchTeams(signal), 'teams')
  return code ? <TeamRoster code={code.toUpperCase()} teams={teams} /> : <TeamIndex teams={teams} />
}

function TeamIndex({ teams }: { teams: Load<TeamsBody> }) {
  const conferences = new Map<string, ApiTeam[]>()
  if (teams.kind === 'ok') {
    for (const t of teams.data.teams) {
      const name = t.conference || 'Teams'
      conferences.set(name, [...(conferences.get(name) ?? []), t])
    }
  }
  return (
    <>
      <h1>Rosters</h1>
      {teams.kind !== 'ok' ? (
        <Status load={teams} what="the teams" />
      ) : teams.data.teams.length === 0 ? (
        <p>No teams have been loaded yet.</p>
      ) : (
        <div className="team-index">
          {[...conferences].map(([conference, list]) => (
            <Card key={conference} title={conference}>
              <ul className="team-list">
                {list.map((t) => (
                  <li key={t.code}>
                    <a href={`/rosters/${t.code}`}>
                      <TeamChip team={chipTeam(t.code, t.name)} />
                      <span>{t.name}</span>
                    </a>
                  </li>
                ))}
              </ul>
            </Card>
          ))}
        </div>
      )}
    </>
  )
}

function TeamRoster({ code, teams }: { code: string; teams: Load<TeamsBody> }) {
  const roster = useLoad<RosterBody>((signal) => fetchRoster(code, signal), code)
  const [selected, setSelected] = useState<PlayerCardData | null>(null)
  const today = new Date()

  const team = roster.kind === 'ok' ? roster.data.team : null
  useEffect(() => {
    document.title = team ? `${team.name} roster · PWHL Fantasy` : 'Rosters · PWHL Fantasy'
  }, [team])

  // On phones the team pills scroll sideways; bring this team's pill into view.
  const loaded = teams.kind === 'ok'
  useEffect(() => {
    if (!loaded) return
    document.querySelector('.pill-nav .pill[aria-current="page"]')?.scrollIntoView?.({ block: 'nearest', inline: 'center' })
  }, [loaded, code])

  const byId = new Map<string, ApiPlayer>()
  if (roster.kind === 'ok') for (const p of roster.data.players) byId.set(String(p.id), p)

  return (
    <>
      {/* Both requests ask for the newest season; if an import of a new
          season landed between them, the team links would be for the
          wrong season, so leave them out. */}
      {teams.kind === 'ok' && (roster.kind !== 'ok' || roster.data.season === teams.data.season) && (
        <PillNav
          label="Teams"
          current={`/rosters/${code}`}
          items={teams.data.teams.map((t) => ({ label: t.nickname || t.code, href: `/rosters/${t.code}` }))}
        />
      )}
      {roster.kind !== 'ok' ? (
        <>
          <h1>Roster</h1>
          <Status load={roster} what={roster.kind === 'not-found' ? `a team with the code ${code}` : 'this roster'} />
          <p>
            <a href="/rosters">All teams</a>
          </p>
        </>
      ) : (
        <>
          <h1 className="team-heading">
            <TeamChip team={chipTeam(roster.data.team.code, roster.data.team.name)} />
            <span>{roster.data.team.name}</span>
          </h1>
          <p className="team-heading__sub">{roster.data.team.conference}</p>

          <Card title="Players">
            <RosterTable
              caption={`${roster.data.team.name} players, grouped by position. Select a name for details.`}
              groups={groupRoster(roster.data.players, today)}
              fantasy={false}
              onSelect={(p) => {
                const player = byId.get(p.id)
                if (player) setSelected(playerCard(player, roster.data.team, today))
              }}
            />
          </Card>

          <Card title="Coaches and staff">
            {roster.data.staff.length === 0 ? (
              <p>No staff listed.</p>
            ) : (
              <dl className="staff-list">
                {roster.data.staff.map((s) => (
                  <div key={`${s.id}-${s.role}`}>
                    <dt>{s.role}</dt>
                    <dd>{fullName(s)}</dd>
                  </div>
                ))}
              </dl>
            )}
          </Card>
          <PlayerCard player={selected} onClose={() => setSelected(null)} />
        </>
      )}
    </>
  )
}
