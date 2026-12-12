import { HealthStatus } from './components/HealthStatus'
import { ThemeToggle } from './theme/ThemeToggle'

export function App() {
  return (
    <>
      <a className="skip-link" href="#main">
        Skip to content
      </a>
      <header className="site-header">
        <p className="site-title">PWHL Fantasy</p>
        <ThemeToggle />
      </header>
      <main id="main" tabIndex={-1}>
        <h1>Welcome</h1>
        <p>
          Fantasy hockey for the Professional Women&rsquo;s Hockey League. Rosters, stats and
          leagues are on the way.
        </p>
        <HealthStatus />
      </main>
      <footer className="site-footer">
        <p>Not affiliated with the PWHL.</p>
      </footer>
    </>
  )
}
