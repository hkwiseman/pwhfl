// Copyright 2026 Harrison Kyle Wiseman
// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0

import { HealthStatus } from './components/HealthStatus'
import { Layout } from './layout/Layout'
import { StyleGuide } from './styleguide/StyleGuide'

export function App() {
  const pathname = window.location.pathname
  return (
    <Layout pathname={pathname}>
      {pathname === '/style-guide' ? <StyleGuide /> : <Home />}
    </Layout>
  )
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
