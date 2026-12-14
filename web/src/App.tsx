// Copyright 2026 Harrison Kyle Wiseman
// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0

import { HealthStatus } from './components/HealthStatus'
import { Layout } from './layout/Layout'
import { LeadersPage, leadersView } from './leaders/LeadersPage'
import { RostersPage } from './rosters/RostersPage'
import { StyleGuide } from './styleguide/StyleGuide'

export function App() {
  const pathname = window.location.pathname
  return <Layout pathname={pathname}>{route(pathname)}</Layout>
}

/**
 * Picks the page for a URL path. Each page is a full page load for now;
 * the leaders page switches between its own views in place.
 */
export function route(pathname: string) {
  if (pathname === '/style-guide') return <StyleGuide />
  const leaders = leadersView(pathname)
  if (leaders) return <LeadersPage view={leaders} />
  if (pathname === '/rosters' || pathname === '/rosters/') return <RostersPage />
  const team = /^\/rosters\/([A-Za-z]{2,4})\/?$/.exec(pathname)
  if (team) return <RostersPage code={team[1]} />
  return <Home />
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
