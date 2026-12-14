// Copyright 2026 Harrison Kyle Wiseman
// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0

import { describe, expect, it } from 'vitest'
import { contrastRatio } from './contrast'
import css from './tokens.css?raw'

// The import above reads the real stylesheet as text, so this test fails if
// someone edits a color in tokens.css that breaks contrast.

type Mode = 'light' | 'dark'

/** Pulls every --color-* token out of tokens.css as { light, dark }. */
function parseColorTokens(source: string): Map<string, Record<Mode, string>> {
  const tokens = new Map<string, Record<Mode, string>>()
  const hex = '#[0-9a-fA-F]{6}'
  const pattern = new RegExp(
    `(--color-[a-z-]+):\\s*(?:light-dark\\((${hex}),\\s*(${hex})\\)|(${hex}))\\s*;`,
    'g',
  )
  for (const m of source.matchAll(pattern)) {
    const [, name, light, dark, both] = m
    if (!name) continue
    tokens.set(name, both ? { light: both, dark: both } : { light: light!, dark: dark! })
  }
  return tokens
}

const tokens = parseColorTokens(css)

function color(name: string, mode: Mode): string {
  const token = tokens.get(name)
  if (!token) throw new Error(`${name} is not defined in tokens.css`)
  return token[mode]
}

describe('contrastRatio', () => {
  // Reference values from the WCAG definition and WebAIM's checker.
  it('matches known ratios', () => {
    expect(contrastRatio('#000000', '#ffffff')).toBeCloseTo(21, 5)
    expect(contrastRatio('#ffffff', '#ffffff')).toBeCloseTo(1, 5)
    expect(contrastRatio('#777777', '#ffffff')).toBeCloseTo(4.48, 2)
    expect(contrastRatio('#767676', '#ffffff')).toBeCloseTo(4.54, 2)
  })

  it('is the same in either order', () => {
    expect(contrastRatio('#2a2f6b', '#f4f5fa')).toBe(contrastRatio('#f4f5fa', '#2a2f6b'))
  })

  it('rejects colors it cannot read', () => {
    expect(() => contrastRatio('red', '#ffffff')).toThrow()
  })
})

describe('tokens.css', () => {
  it('parses every color token (guards against the parser missing some)', () => {
    const declared = css.match(/--color-[a-z-]+:/g) ?? []
    expect(tokens.size).toBe(declared.length)
    expect(tokens.size).toBeGreaterThan(10)
  })

  const surfaces = ['--color-page', '--color-card', '--color-card-raised']
  // [foreground, background, minimum ratio, why]
  const pairs: [string, string, number, string][] = [
    ...surfaces.flatMap((bg): [string, string, number, string][] => [
      ['--color-text', bg, 4.5, 'body text'],
      ['--color-text-muted', bg, 4.5, 'secondary text'],
      ['--color-accent', bg, 4.5, 'links and active labels'],
      ['--color-gain', bg, 4.5, 'positive numbers'],
      ['--color-loss', bg, 4.5, 'negative numbers, LIVE, errors'],
      ['--color-control-border', bg, 3, 'input borders (non-text 3:1)'],
    ]),
    ['--color-on-accent', '--color-accent', 4.5, 'text on primary buttons and active pills'],
    ['--color-text-on-bar', '--color-bar', 4.5, 'header and tab bar text'],
    ['--color-text-on-bar-muted', '--color-bar', 4.5, 'inactive header and tab bar links'],
    ['--color-brand-highlight', '--color-bar', 4.5, 'active tab label on the bar'],
    ['--color-on-brand-highlight', '--color-brand-highlight', 4.5, 'sign-in button text'],
    ['--color-brand-frost', '--color-bar', 3, 'ice crystal in the logo (non-text 3:1)'],
    ['--color-brand-snow', '--color-bar', 3, 'snow on the logo (non-text 3:1)'],
  ]

  for (const mode of ['light', 'dark'] as const) {
    describe(`${mode} mode`, () => {
      it.each(pairs)('%s on %s is at least %d:1 (%s)', (fg, bg, min) => {
        expect(contrastRatio(color(fg, mode), color(bg, mode))).toBeGreaterThanOrEqual(min)
      })
    })
  }
})
