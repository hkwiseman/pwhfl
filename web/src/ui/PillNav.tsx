// Copyright 2026 Harrison Kyle Wiseman
// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0

import type { MouseEvent } from 'react'

type Pill = { label: string; href: string }

/**
 * Sub-navigation inside a section, such as Skaters / Goalies / Rookies.
 * These are links (each view has its own URL), so they use a labelled nav
 * and aria-current, not a tablist.
 *
 * With onSelect, a plain click calls it instead of loading the page, so the
 * page can swap the view in place. Clicks with a modifier key or another
 * mouse button still follow the link (open in a new tab and so on).
 */
export function PillNav({
  label,
  items,
  current,
  onSelect,
}: {
  label: string
  items: Pill[]
  current: string
  onSelect?: (href: string) => void
}) {
  const click = (href: string) => (e: MouseEvent<HTMLAnchorElement>) => {
    if (!onSelect || e.defaultPrevented || e.button !== 0 || e.metaKey || e.ctrlKey || e.shiftKey || e.altKey) return
    e.preventDefault()
    onSelect(href)
  }
  return (
    <nav className="pill-nav" aria-label={label}>
      <ul>
        {items.map((item) => (
          <li key={item.href}>
            <a
              className="pill"
              href={item.href}
              aria-current={item.href === current ? 'page' : undefined}
              onClick={click(item.href)}
            >
              {item.label}
            </a>
          </li>
        ))}
      </ul>
    </nav>
  )
}
