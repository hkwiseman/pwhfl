// Copyright 2026 Harrison Kyle Wiseman
// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0

import { ThemeToggle } from '../theme/ThemeToggle'
import { isCurrent, SECTIONS } from './sections'
import { Wordmark } from './Wordmark'

/**
 * Top bar: brand, main sections (wide screens only; phones use the tab bar
 * at the bottom), theme toggle and sign-in.
 */
export function SiteHeader({ pathname }: { pathname: string }) {
  return (
    <header className="site-header">
      <Wordmark />
      <nav className="site-header__nav" aria-label="Main">
        <ul>
          {SECTIONS.map((section) => (
            <li key={section.href}>
              <a
                href={section.href}
                aria-current={isCurrent(section, pathname) ? 'page' : undefined}
              >
                {section.label}
              </a>
            </li>
          ))}
        </ul>
      </nav>
      <div className="site-header__end">
        <ThemeToggle />
        <a className="site-header__signin" href="/sign-in">
          Sign in
        </a>
      </div>
    </header>
  )
}
