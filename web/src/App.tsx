// Copyright 2026 Harrison Kyle Wiseman
// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0

import { HealthStatus } from './components/HealthStatus'
import { Layout } from './layout/Layout'
import { LeadersPage } from './leaders/LeadersPage'
import { PlayerPage } from './players/PlayerPage'
import { RostersPage } from './rosters/RostersPage'
import { StyleGuide } from './styleguide/StyleGuide'

export function App() {
  const pathname = window.location.pathname
  return <Layout pathname={pathname}>{route(pathname, window.location.search)}</Layout>
}

/** Picks the page for a URL path and query. Each page is a full page load for now. */
export function route(pathname: string, search = '') {
  if (pathname === '/style-guide') return <StyleGuide />
  if (pathname === '/leaders' || pathname === '/leaders/') return <LeadersPage view="skaters" />
  if (pathname === '/leaders/goalies' || pathname === '/leaders/goalies/') return <LeadersPage view="goalies" />
  if (pathname === '/rosters' || pathname === '/rosters/') return <RostersPage />
  const team = /^\/rosters\/([A-Za-z]{2,4})\/?$/.exec(pathname)
  if (team) return <RostersPage code={team[1]} />
  const player = /^\/players\/([1-9][0-9]{0,8})\/?$/.exec(pathname)
  if (player) return <PlayerPage key={`${player[1]}${search}`} id={Number(player[1])} season={seasonParam(search)} />
  return <Home />
}

/** ?season=8 as a number, or 0 (her newest season) when missing or odd. */
export function seasonParam(search: string): number {
  const v = new URLSearchParams(search).get('season')
  return v && /^[1-9][0-9]{0,4}$/.test(v) ? Number(v) : 0
}

function Home() {
  return (
    <>
      <h1>Welcome</h1>
      <p>
        Fantasy hockey for the Professional Women&rsquo;s Hockey League. Rosters, stats and leagues
        are on the way.
      </p>
      <HealthStatus />
    </>
  )
}
