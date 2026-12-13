// Copyright 2026 Harrison Kyle Wiseman
// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0

import { fireEvent, render, screen } from '@testing-library/react'
import { describe, expect, it } from 'vitest'
import css from '../styles/layout.css?raw'
import { Wordmark } from './Wordmark'

describe('Wordmark', () => {
  it('is a home link named "PWHL Fantasy"', () => {
    render(<Wordmark />)
    const link = screen.getByRole('link', { name: 'PWHL Fantasy' })
    expect(link).toHaveAttribute('href', '/')
  })

  it('hides the crystal, drawn letters and flakes from screen readers', () => {
    const { container } = render(<Wordmark />)
    const svgs = container.querySelectorAll('svg')
    expect(svgs).toHaveLength(2)
    for (const svg of svgs) expect(svg).toHaveAttribute('aria-hidden', 'true')
    expect(container.querySelector('.wordmark__flakes')).toHaveAttribute('aria-hidden', 'true')
  })

  it('plays on load and replays on hover and keyboard focus', () => {
    render(<Wordmark />)
    const link = screen.getByRole('link')
    expect(link).toHaveClass('wordmark--play')
    for (const fire of [fireEvent.mouseEnter, fireEvent.focus]) {
      link.classList.remove('wordmark--play')
      fire(link)
      expect(link).toHaveClass('wordmark--play')
    }
  })

  it('gives each copy its own snow mask', () => {
    const { container } = render(
      <>
        <Wordmark />
        <Wordmark />
      </>,
    )
    const ids = [...container.querySelectorAll('mask')].map((m) => m.id)
    expect(new Set(ids).size).toBe(2)
    for (const rect of container.querySelectorAll('.wordmark__snow')) {
      const ref = rect.getAttribute('mask')!.slice('url(#'.length, -1)
      expect(ids).toContain(ref)
    }
  })
})

describe('layout.css wordmark motion', () => {
  // With Reduce Motion on, the logo must show its end state with no animation,
  // so every wordmark animation has to live inside the no-preference block.
  it('only animates inside prefers-reduced-motion: no-preference', () => {
    const start = css.indexOf('@media (prefers-reduced-motion: no-preference)')
    expect(start).toBeGreaterThan(-1)
    // The block ends at the first line that is just "}" after it starts.
    const end = css.indexOf('\n}\n', start)
    const outside = css.slice(0, start) + css.slice(end)
    const wordmarkRules = outside.match(/\.wordmark[^{]*\{[^}]*\}/g) ?? []
    expect(wordmarkRules.length).toBeGreaterThan(5)
    for (const rule of wordmarkRules) expect(rule).not.toMatch(/\banimation\b/)
    const inside = css.slice(start, end)
    expect(inside).toMatch(/\.wordmark--play[^{]*\{[^}]*animation/)
  })

  it('shows plain text with no art in forced-colors mode', () => {
    const start = css.indexOf('@media (forced-colors: active)')
    expect(start).toBeGreaterThan(-1)
    const block = css.slice(start, css.indexOf('\n}\n', start))
    for (const part of ['.wordmark__crystal', '.wordmark__art', '.wordmark__flakes']) {
      expect(block).toContain(part)
    }
    expect(block).toMatch(/display:\s*none/)
  })

  it('uses flat colors only (no gradients, glows or shadows)', () => {
    const rules = css.match(/\.wordmark[^{]*\{[^}]*\}/g) ?? []
    for (const rule of rules) expect(rule).not.toMatch(/gradient|shadow|blur|filter/)
  })
})
