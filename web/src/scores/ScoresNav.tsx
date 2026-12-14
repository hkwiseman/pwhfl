// Copyright 2026 Harrison Kyle Wiseman
// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0

import { PillNav } from '../ui/PillNav'

/** The Scores section's sub-pages. */
export function ScoresNav({ current }: { current: '/scores' | '/scores/standings' }) {
  return (
    <PillNav
      label="Scores"
      current={current}
      items={[
        { label: 'Schedule', href: '/scores' },
        { label: 'Standings', href: '/scores/standings' },
      ]}
    />
  )
}
