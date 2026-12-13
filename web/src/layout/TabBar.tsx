// Copyright 2026 Harrison Kyle Wiseman
// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0

import { isCurrent, SECTIONS } from './sections'

/**
 * Bottom tab bar on phones, like a native fantasy app. Hidden on wider
 * screens, where the same links sit in the header. Only one of the two is
 * ever visible, so both can be labelled "Main".
 */
export function TabBar({ pathname }: { pathname: string }) {
  return (
    <nav className="tab-bar" aria-label="Main">
      <ul>
        {SECTIONS.map((section) => (
          <li key={section.href}>
            <a href={section.href} aria-current={isCurrent(section, pathname) ? 'page' : undefined}>
              {section.icon}
              <span>{section.label}</span>
            </a>
          </li>
        ))}
      </ul>
    </nav>
  )
}
