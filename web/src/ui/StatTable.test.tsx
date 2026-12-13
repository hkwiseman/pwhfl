// Copyright 2026 Harrison Kyle Wiseman
// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0

import { act, render, screen, within } from '@testing-library/react'
import { describe, expect, it } from 'vitest'
import { sortRows, StatTable, type Column } from './StatTable'

type Row = { id: string; name: string; g: number; fp: number | null }

const rows: Row[] = [
  { id: 'a', name: 'Cora', g: 5, fp: 1.5 },
  { id: 'b', name: 'Abby', g: 9, fp: null },
  { id: 'c', name: 'Bea', g: 5, fp: 2.25 },
]

const columns: Column<Row>[] = [
  { key: 'g', label: 'G', title: 'Goals', numeric: true, sortValue: (r) => r.g, render: (r) => r.g },
  { key: 'fp', label: 'FP/G', numeric: true, sortValue: (r) => r.fp, render: (r) => r.fp ?? '–' },
  { key: 'note', label: 'Note', render: () => 'x' },
]

function names() {
  return screen.getAllByRole('rowheader').map((cell) => cell.textContent)
}

function renderTable(extra: Partial<Parameters<typeof StatTable<Row>>[0]> = {}) {
  return render(
    <StatTable
      caption="Test table"
      columns={columns}
      rows={rows}
      rowKey={(r) => r.id}
      rowHeaderLabel="Player"
      rowHeader={(r) => r.name}
      {...extra}
    />,
  )
}

describe('sortRows', () => {
  it('keeps ties in their original order (stable), both directions', () => {
    const desc = sortRows(rows, columns, { key: 'g', direction: 'descending' })
    expect(desc.map((r) => r.id)).toEqual(['b', 'a', 'c'])
    const asc = sortRows(rows, columns, { key: 'g', direction: 'ascending' })
    expect(asc.map((r) => r.id)).toEqual(['a', 'c', 'b'])
  })

  it('puts missing values last in either direction', () => {
    expect(sortRows(rows, columns, { key: 'fp', direction: 'descending' }).map((r) => r.id)).toEqual(['c', 'a', 'b'])
    expect(sortRows(rows, columns, { key: 'fp', direction: 'ascending' }).map((r) => r.id)).toEqual(['a', 'c', 'b'])
  })

  it('leaves rows alone for an unknown or unsortable column, and never mutates input', () => {
    const copy = [...rows]
    expect(sortRows(rows, columns, { key: 'note', direction: 'ascending' })).toEqual(rows)
    expect(sortRows(rows, columns, { key: 'nope', direction: 'ascending' })).toEqual(rows)
    sortRows(rows, columns, { key: 'g', direction: 'ascending' })
    expect(rows).toEqual(copy)
  })
})

describe('StatTable', () => {
  it('is a captioned table with column and row headers', () => {
    renderTable()
    const table = screen.getByRole('table', { name: 'Test table' })
    expect(within(table).getAllByRole('columnheader').map((h) => h.textContent)).toEqual([
      'Player',
      'G',
      'FP/G',
      'Note',
    ])
    expect(names()).toEqual(['Cora', 'Abby', 'Bea'])
  })

  it('sorts numbers high to low on first press, then flips, and announces it', () => {
    renderTable()
    const header = screen.getByRole('columnheader', { name: /^G/ })
    const button = within(header).getByRole('button')

    act(() => button.click())
    expect(header).toHaveAttribute('aria-sort', 'descending')
    expect(names()).toEqual(['Abby', 'Cora', 'Bea'])
    expect(screen.getByText('Sorted by Goals, descending')).toBeInTheDocument()

    act(() => button.click())
    expect(header).toHaveAttribute('aria-sort', 'ascending')
    expect(names()).toEqual(['Cora', 'Bea', 'Abby'])
  })

  it('marks only the sorted column with aria-sort', () => {
    renderTable({ initialSort: { key: 'fp', direction: 'descending' } })
    const sorted = screen.getAllByRole('columnheader').filter((h) => h.hasAttribute('aria-sort'))
    expect(sorted).toHaveLength(1)
    expect(sorted[0]).toHaveTextContent('FP/G')
  })

  it('has no sort button on columns without a sort value', () => {
    renderTable()
    expect(within(screen.getByRole('columnheader', { name: 'Note' })).queryByRole('button')).toBeNull()
  })

  it('numbers rows in the current order', () => {
    renderTable({ numbered: true, initialSort: { key: 'fp', direction: 'descending' } })
    const firstCells = screen.getAllByRole('row').slice(1).map((r) => r.querySelector('td')?.textContent)
    expect(firstCells).toEqual(['1', '2', '3'])
    expect(names()).toEqual(['Bea', 'Cora', 'Abby'])
  })

  it('shows a busy table while loading and a message when empty', () => {
    const { unmount } = renderTable({ loading: true })
    expect(screen.getByRole('table')).toHaveAttribute('aria-busy', 'true')
    unmount()
    renderTable({ rows: [], emptyMessage: 'No games yet.' })
    expect(screen.getByText('No games yet.')).toBeInTheDocument()
  })
})
