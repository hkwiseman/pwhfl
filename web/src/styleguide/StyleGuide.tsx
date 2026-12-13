// Copyright 2026 Harrison Kyle Wiseman
// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0

import './styleguide.css'
import { FormsSection } from './FormsSection'
import { FoundationsSection } from './FoundationsSection'
import { TablesSection } from './TablesSection'

/**
 * /style-guide: every design piece on one page, with sample data, so the
 * look can be reviewed without real data.
 */
export function StyleGuide() {
  return (
    <>
      <h1>Style guide</h1>
      <p>The building blocks of PWHL Fantasy. All players and numbers here are made up.</p>
      <nav aria-label="On this page" className="toc">
        <a href="#foundations">Colors, type and spacing</a>
        <a href="#tables">Tables</a>
        <a href="#forms">Forms</a>
      </nav>
      <FoundationsSection />
      <TablesSection />
      <FormsSection />
    </>
  )
}
