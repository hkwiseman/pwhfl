import { HealthStatus } from './components/HealthStatus'
import { Layout } from './layout/Layout'

export function App() {
  return (
    <Layout pathname={window.location.pathname}>
      <h1>Welcome</h1>
      <p>
        Fantasy hockey for the Professional Women&rsquo;s Hockey League. Rosters, stats and leagues
        are on the way.
      </p>
      <HealthStatus />
    </Layout>
  )
}
