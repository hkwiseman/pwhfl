// Copyright 2026 Harrison Kyle Wiseman
// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0

type Pill = { label: string; href: string }

/**
 * Sub-navigation inside a section, such as Skaters / Goalies / Rookies.
 * These are links (each view has its own URL), so they use a labelled nav
 * and aria-current, not a tablist.
 */
export function PillNav({ label, items, current }: { label: string; items: Pill[]; current: string }) {
  return (
    <nav className="pill-nav" aria-label={label}>
      <ul>
        {items.map((item) => (
          <li key={item.href}>
            <a
              className="pill"
              href={item.href}
              aria-current={item.href === current ? 'page' : undefined}
            >
              {item.label}
            </a>
          </li>
        ))}
      </ul>
    </nav>
  )
}
