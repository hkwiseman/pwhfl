// Copyright 2026 Harrison Kyle Wiseman
// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0

import { render, screen, within } from '@testing-library/react'
import { describe, expect, it, vi } from 'vitest'
import { feetInches, RosterTable } from './RosterTable'
import { TeamChip } from './TeamChip'

describe('feetInches', () => {
  it('formats inches with prime marks', () => {
    expect(feetInches(68)).toBe('5′8″')
    expect(feetInches(72)).toBe('6′0″')
  })
})

describe('RosterTable', () => {
  it('groups players under row-group headers and labels tags', () => {
    render(
      <RosterTable
        caption="Roster"
        groups={[
          { label: 'Forwards', players: [{ id: 'a', number: 7, name: 'Ava L', position: 'C', shoots: 'L', age: 26, heightIn: 68, fpg: '2.20' }] },
          { label: 'Defense', players: [{ id: 'g', number: 4, name: 'Greta S', position: 'LD', shoots: 'L', age: 29, heightIn: 70, fpg: '1.62', tags: [{ code: 'C', meaning: 'Captain' }] }] },
        ]}
      />,
    )
    const table = screen.getByRole('table', { name: 'Roster' })
    const groups = within(table).getAllByRole('rowgroup').slice(1) // skip thead
    expect(groups).toHaveLength(2)
    expect(within(groups[1]!).getByRole('rowheader', { name: 'Defense' })).toHaveAttribute('scope', 'rowgroup')
    expect(within(groups[1]!).getByTitle('Captain')).toHaveTextContent('C')
    expect(within(groups[0]!).getByText('5′8″')).toBeInTheDocument()
    // Without onSelect, names are plain text, not dead links.
    expect(within(table).queryByRole('link')).toBeNull()
    expect(within(table).queryByRole('button')).toBeNull()
  })

  it('opens the player card from a name when onSelect is given', () => {
    const onSelect = vi.fn()
    const ava = { id: 'a', number: 7, name: 'Ava L', position: 'C', shoots: 'L' as const, age: 26, heightIn: 68, fpg: '2.20' }
    render(<RosterTable caption="Roster" groups={[{ label: 'Forwards', players: [ava] }]} onSelect={onSelect} />)
    const button = screen.getByRole('button', { name: 'Ava L' })
    expect(button).toHaveAttribute('aria-haspopup', 'dialog')
    button.click()
    expect(onSelect).toHaveBeenCalledWith(ava)
  })
})

describe('TeamChip', () => {
  it('is named by the full team name, not the code', () => {
    render(<TeamChip team={{ code: 'MIN', name: 'Minnesota Frost', color: '#4f2d8f', stripe: '#ffffff' }} />)
    expect(screen.getByRole('img', { name: 'Minnesota Frost' })).toHaveTextContent('MIN')
  })

  it('passes fill, stripe and a readable text color to the CSS', () => {
    render(<TeamChip team={{ code: 'TOR', name: 'Toronto Sceptres', color: '#fcd00b', stripe: '#1e6dd2' }} />)
    const chip = screen.getByRole('img', { name: 'Toronto Sceptres' })
    expect(chip.style.getPropertyValue('--chip-fill')).toBe('#fcd00b')
    expect(chip.style.getPropertyValue('--chip-stripe')).toBe('#1e6dd2')
    expect(chip.style.getPropertyValue('--chip-text')).toBe('#0e1130')
  })
})
