// Copyright 2026 Harrison Kyle Wiseman
// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0

import { HealthStatus } from './components/HealthStatus'
import { Layout } from './layout/Layout'
import { LeadersPage } from './leaders/LeadersPage'
import { NewsPage } from './news/NewsPage'
import { RostersPage } from './rosters/RostersPage'
import { StyleGuide } from './styleguide/StyleGuide'

export function App() {
  const pathname = window.location.pathname
  return <Layout pathname={pathname}>{route(pathname)}</Layout>
}

/** Picks the page for a URL path. Each page is a full page load for now. */
export function route(pathname: string) {
  if (pathname === '/style-guide') return <StyleGuide />
  if (pathname === '/news' || pathname === '/news/') return <NewsPage />
  const news = /^\/news\/(articles|videos)\/?$/.exec(pathname)
  if (news) return <NewsPage key={news[1]} view={news[1] as 'articles' | 'videos'} />
  if (pathname === '/leaders' || pathname === '/leaders/') return <LeadersPage view="skaters" />
  if (pathname === '/leaders/goalies' || pathname === '/leaders/goalies/') return <LeadersPage view="goalies" />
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
