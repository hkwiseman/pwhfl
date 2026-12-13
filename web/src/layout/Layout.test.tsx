// Copyright 2026 Harrison Kyle Wiseman
// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0

import { render, screen, within } from '@testing-library/react'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import { Layout } from './Layout'
import { isCurrent, SECTIONS } from './sections'

beforeEach(() => {
  // The theme toggle in the header asks about the device setting.
  vi.stubGlobal('matchMedia', () => ({
    matches: false,
    addEventListener: () => {},
    removeEventListener: () => {},
  }))
})

describe('isCurrent', () => {
  const leaders = SECTIONS.find((s) => s.label === 'Leaders')!

  it('matches the section page and pages inside it', () => {
    expect(isCurrent(leaders, '/leaders')).toBe(true)
    expect(isCurrent(leaders, '/leaders/goalies')).toBe(true)
  })

  it('does not match other pages or look-alike paths', () => {
    expect(isCurrent(leaders, '/')).toBe(false)
    expect(isCurrent(leaders, '/leaderboard')).toBe(false)
  })
})

describe('Layout', () => {
  it('puts the skip link first, pointing at main', () => {
    render(<Layout pathname="/">content</Layout>)
    const links = screen.getAllByRole('link')
    expect(links[0]).toHaveTextContent('Skip to content')
    expect(links[0]).toHaveAttribute('href', '#main')
    expect(screen.getByRole('main')).toHaveAttribute('id', 'main')
  })

  it('marks the current section in both the header nav and the tab bar', () => {
    render(<Layout pathname="/rosters/sea">content</Layout>)
    const navs = screen.getAllByRole('navigation', { name: 'Main' })
    expect(navs).toHaveLength(2)
    for (const nav of navs) {
      const current = within(nav).getByRole('link', { current: 'page' })
      expect(current).toHaveTextContent('Rosters')
      expect(within(nav).getAllByRole('link')).toHaveLength(SECTIONS.length)
    }
  })

  it('marks nothing current on a page outside the sections', () => {
    render(<Layout pathname="/">content</Layout>)
    for (const nav of screen.getAllByRole('navigation', { name: 'Main' })) {
      expect(within(nav).queryByRole('link', { current: 'page' })).toBeNull()
    }
  })

  it('has the theme toggle and sign-in in the header', () => {
    render(<Layout pathname="/">content</Layout>)
    const header = screen.getByRole('banner')
    expect(within(header).getByRole('button', { name: /switch to dark mode/i })).toBeInTheDocument()
    expect(within(header).getByRole('link', { name: 'Sign in' })).toBeInTheDocument()
  })

  it('renders the page content inside main', () => {
    render(<Layout pathname="/">Hello rink</Layout>)
    expect(screen.getByRole('main')).toHaveTextContent('Hello rink')
  })
})
