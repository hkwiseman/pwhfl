import { render, screen, within } from '@testing-library/react'
import { describe, expect, it } from 'vitest'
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
  })
})

describe('TeamChip', () => {
  it('is named by the full team name, not the code', () => {
    render(<TeamChip team={{ code: 'MIN', name: 'Minnesota Frost', color: '#250e62' }} />)
    expect(screen.getByRole('img', { name: 'Minnesota Frost' })).toHaveTextContent('MIN')
  })
})
