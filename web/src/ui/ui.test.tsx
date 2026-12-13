// Copyright 2026 Harrison Kyle Wiseman
// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0

import { render, screen, within } from '@testing-library/react'
import { describe, expect, it } from 'vitest'
import { Card } from './Card'
import { PillNav } from './PillNav'

describe('Card', () => {
  it('is a region named by its title, with an optional action link', () => {
    render(
      <Card title="Skater leaders" action={{ label: 'All skaters', href: '/leaders' }}>
        body
      </Card>,
    )
    const region = screen.getByRole('region', { name: 'Skater leaders' })
    expect(within(region).getByRole('heading', { level: 2 })).toHaveTextContent('Skater leaders')
    expect(within(region).getByRole('link', { name: 'All skaters' })).toHaveAttribute(
      'href',
      '/leaders',
    )
  })

  it('gives each card its own heading id', () => {
    render(
      <>
        <Card title="One">a</Card>
        <Card title="Two">b</Card>
      </>,
    )
    expect(screen.getByRole('region', { name: 'One' })).toBeInTheDocument()
    expect(screen.getByRole('region', { name: 'Two' })).toBeInTheDocument()
  })
})

describe('PillNav', () => {
  it('is a labelled nav that marks only the current pill', () => {
    render(
      <PillNav
        label="Leaders"
        current="/leaders/goalies"
        items={[
          { label: 'Skaters', href: '/leaders' },
          { label: 'Goalies', href: '/leaders/goalies' },
        ]}
      />,
    )
    const nav = screen.getByRole('navigation', { name: 'Leaders' })
    expect(within(nav).getByRole('link', { current: 'page' })).toHaveTextContent('Goalies')
    expect(within(nav).getByRole('link', { name: 'Skaters' })).not.toHaveAttribute('aria-current')
  })
})
