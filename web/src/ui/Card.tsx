// Copyright 2026 Harrison Kyle Wiseman
// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0

import { useId, type ReactNode } from 'react'

type CardProps = {
  /** Short section label, shown in small caps at the top of the card. */
  title: string
  /** Optional link at the top right, such as "All skaters". */
  action?: { label: string; href: string }
  children: ReactNode
}

/**
 * A bordered panel that groups related content. It's a labelled section,
 * so screen reader users can jump between cards by landmark.
 */
export function Card({ title, action, children }: CardProps) {
  const headingId = useId()
  return (
    <section className="card" aria-labelledby={headingId}>
      <div className="card__head">
        <h2 id={headingId} className="card__title">
          {title}
        </h2>
        {action && <a href={action.href}>{action.label}</a>}
      </div>
      <div className="card__body">{children}</div>
    </section>
  )
}
