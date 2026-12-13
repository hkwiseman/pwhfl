// Copyright 2026 Harrison Kyle Wiseman
// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0

import type { ReactNode } from 'react'
import { SiteHeader } from './SiteHeader'
import { TabBar } from './TabBar'

/**
 * The page shell every page sits in: skip link, header, main content,
 * footer, and the phone tab bar.
 */
export function Layout({ pathname, children }: { pathname: string; children: ReactNode }) {
  return (
    <>
      <a className="skip-link" href="#main">
        Skip to content
      </a>
      <SiteHeader pathname={pathname} />
      <main id="main" className="page" tabIndex={-1}>
        {children}
      </main>
      <footer className="site-footer">
        <p>Not affiliated with the PWHL.</p>
      </footer>
      <TabBar pathname={pathname} />
    </>
  )
}
