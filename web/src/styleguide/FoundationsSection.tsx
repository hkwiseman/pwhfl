// Copyright 2026 Harrison Kyle Wiseman
// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0

import { Card } from '../ui/Card'

const COLORS: { token: string; use: string }[] = [
  { token: '--color-page', use: 'Page background' },
  { token: '--color-card', use: 'Cards' },
  { token: '--color-card-raised', use: 'Stripes, hover, stat tiles' },
  { token: '--color-bar', use: 'Header and tab bar' },
  { token: '--color-text', use: 'Body text' },
  { token: '--color-text-muted', use: 'Secondary text' },
  { token: '--color-accent', use: 'Links, active, fantasy points' },
  { token: '--color-brand-highlight', use: 'Active tab and sign-in on the bar' },
  { token: '--color-gain', use: 'Positive numbers' },
  { token: '--color-loss', use: 'Negative numbers, LIVE, errors' },
  { token: '--color-control-border', use: 'Input borders' },
  { token: '--color-line', use: 'Dividers' },
]

const TYPE: { name: string; token: string }[] = [
  { name: 'Heading 1', token: '--text-h1' },
  { name: 'Heading 2', token: '--text-h2' },
  { name: 'Heading 3', token: '--text-h3' },
  { name: 'Body', token: '--text-body' },
  { name: 'Small and table', token: '--text-small' },
  { name: 'LABEL', token: '--text-label' },
]

const SPACES = [1, 2, 3, 4, 5, 6, 7, 8]

/** Colors, type and spacing, read live from tokens.css. */
export function FoundationsSection() {
  return (
    <>
      <h2 id="foundations">Colors, type and spacing</h2>
      <p>
        These swatches use the live tokens, so they switch with light and dark mode. Contrast for
        every text pair is checked by <code>tokens.test.ts</code>.
      </p>
      <Card title="Colors">
        <ul className="swatches">
          {COLORS.map((c) => (
            <li key={c.token}>
              <span className="swatch" style={{ background: `var(${c.token})` }} aria-hidden="true" />
              <code>{c.token}</code>
              <span className="swatches__use">{c.use}</span>
            </li>
          ))}
        </ul>
      </Card>
      <Card title="Type (Rink Sans, our copy of Lato)">
        <ul className="type-scale">
          {TYPE.map((t) => (
            <li key={t.token} style={{ fontSize: `var(${t.token})` }}>
              {t.name} <code>{t.token}</code>
            </li>
          ))}
        </ul>
        <p className="tabular-demo">
          Tabular figures line up: <span>1111.11</span> <span>8080.08</span>
        </p>
      </Card>
      <Card title="Spacing">
        <ul className="space-scale">
          {SPACES.map((n) => (
            <li key={n}>
              <span style={{ width: `var(--space-${n})` }} aria-hidden="true" />
              <code>--space-{n}</code>
            </li>
          ))}
        </ul>
      </Card>
    </>
  )
}
