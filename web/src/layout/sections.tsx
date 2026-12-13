// Copyright 2026 Harrison Kyle Wiseman
// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0

import type { ReactNode } from 'react'

/** The site's main sections, shared by the header nav and the phone tab bar. */
export type Section = { label: string; href: string; icon: ReactNode }

export const SECTIONS: Section[] = [
  { label: 'Scores', href: '/scores', icon: <ScoresIcon /> },
  { label: 'Leaders', href: '/leaders', icon: <LeadersIcon /> },
  { label: 'Rosters', href: '/rosters', icon: <RostersIcon /> },
  { label: 'My league', href: '/league', icon: <LeagueIcon /> },
]

/** True when `pathname` is the section's page or a page inside it. */
export function isCurrent(section: Section, pathname: string): boolean {
  return pathname === section.href || pathname.startsWith(`${section.href}/`)
}

// Icons are decorative: the visible label always names the link.
const iconProps = {
  width: 22,
  height: 22,
  viewBox: '0 0 24 24',
  fill: 'none',
  stroke: 'currentColor',
  strokeWidth: 2,
  'aria-hidden': true,
  focusable: false,
} as const

function ScoresIcon() {
  return (
    <svg {...iconProps}>
      <rect x="3" y="5" width="18" height="14" rx="2" />
      <path d="M3 10h18" />
    </svg>
  )
}

function LeadersIcon() {
  return (
    <svg {...iconProps} strokeWidth={3}>
      <path d="M5 20V11M12 20V4M19 20v-7" />
    </svg>
  )
}

function RostersIcon() {
  return (
    <svg {...iconProps}>
      <circle cx="12" cy="8" r="4" />
      <path d="M4 21c1-5 15-5 16 0" />
    </svg>
  )
}

function LeagueIcon() {
  return (
    <svg {...iconProps}>
      <path d="M7 4h10v5a5 5 0 0 1-10 0zM12 14v4M8 21h8" />
    </svg>
  )
}
