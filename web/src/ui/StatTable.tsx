// Copyright 2026 Harrison Kyle Wiseman
// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0

import { useMemo, useState, type ReactNode } from 'react'

export type Column<Row> = {
  key: string
  label: string
  /** Spoken and shown as a tooltip when the label is an abbreviation. */
  title?: string
  /** Right-aligned, sorted as numbers. */
  numeric?: boolean
  /** The value used for sorting. Omit to make the column not sortable. */
  sortValue?: (row: Row) => number | string | null
  /** What the cell shows. */
  render: (row: Row) => ReactNode
  /** "wide": hidden on phones (under 768px), shown in the player card instead. */
  show?: 'always' | 'wide'
  /** Emphasized in the accent color, like fantasy points. */
  highlight?: boolean
}

type Sort = { key: string; direction: 'ascending' | 'descending' }

type StatTableProps<Row> = {
  /** Read by screen readers; describes the table. */
  caption: string
  columns: Column<Row>[]
  rows: Row[]
  rowKey: (row: Row) => string
  /** Renders the first cell of each row as its row header, usually the player. */
  rowHeader: (row: Row) => ReactNode
  rowHeaderLabel: string
  /** Starting sort. Numbers sort high to low first. */
  initialSort?: Sort
  /** Shows a row number column ("#") that follows the current sort. */
  numbered?: boolean
  loading?: boolean
  emptyMessage?: string
}

/**
 * A sortable stat table. Each sortable header is a button; the header cell
 * carries aria-sort so screen readers announce the current order, and a
 * polite live region says what changed after each sort.
 */
export function StatTable<Row>({
  caption,
  columns,
  rows,
  rowKey,
  rowHeader,
  rowHeaderLabel,
  initialSort,
  numbered = false,
  loading = false,
  emptyMessage = 'Nothing to show yet.',
}: StatTableProps<Row>) {
  const [sort, setSort] = useState<Sort | undefined>(initialSort)
  const [announcement, setAnnouncement] = useState('')

  const sorted = useMemo(() => sortRows(rows, columns, sort), [rows, columns, sort])

  function sortBy(column: Column<Row>) {
    // First press sorts numbers high to low (most useful for stats) and text A to Z.
    const first = column.numeric ? 'descending' : 'ascending'
    const direction =
      sort?.key === column.key ? (sort.direction === 'ascending' ? 'descending' : 'ascending') : first
    setSort({ key: column.key, direction })
    setAnnouncement(`Sorted by ${column.title ?? column.label}, ${direction}`)
  }

  const colCount = columns.length + 1 + (numbered ? 1 : 0)

  return (
    <div className="stat-table">
      <table aria-busy={loading || undefined}>
        <caption className="visually-hidden">
          {caption}
        </caption>
        <thead>
          <tr>
            {numbered && (
              <th scope="col" className="num">
                <abbr title="Row number">#</abbr>
              </th>
            )}
            <th scope="col">{rowHeaderLabel}</th>
            {columns.map((column) => (
              <th
                key={column.key}
                scope="col"
                className={cellClass(column)}
                aria-sort={sort?.key === column.key ? sort.direction : undefined}
              >
                {column.sortValue ? (
                  <button type="button" onClick={() => sortBy(column)}>
                    <Label column={column} />
                    <span className="sort-arrow" aria-hidden="true">
                      {sort?.key === column.key ? (sort.direction === 'descending' ? '▾' : '▴') : ''}
                    </span>
                  </button>
                ) : (
                  <Label column={column} />
                )}
              </th>
            ))}
          </tr>
        </thead>
        <tbody>
          {loading ? (
            <SkeletonRows colCount={colCount} />
          ) : sorted.length === 0 ? (
            <tr>
              <td colSpan={colCount} className="stat-table__empty">
                {emptyMessage}
              </td>
            </tr>
          ) : (
            sorted.map((row, index) => (
              <tr key={rowKey(row)}>
                {numbered && <td className="num stat-table__rank">{index + 1}</td>}
                <th scope="row">{rowHeader(row)}</th>
                {columns.map((column) => (
                  <td key={column.key} className={cellClass(column)}>
                    {column.render(row)}
                  </td>
                ))}
              </tr>
            ))
          )}
        </tbody>
      </table>
      <p className="visually-hidden" aria-live="polite">
        {announcement}
      </p>
    </div>
  )
}

function Label<Row>({ column }: { column: Column<Row> }) {
  return column.title ? <abbr title={column.title}>{column.label}</abbr> : <>{column.label}</>
}

function cellClass<Row>(column: Column<Row>): string | undefined {
  const classes = [
    column.numeric && 'num',
    column.show === 'wide' && 'wide-only',
    column.highlight && 'highlight',
  ].filter(Boolean)
  return classes.length ? classes.join(' ') : undefined
}

function SkeletonRows({ colCount }: { colCount: number }) {
  return (
    <>
      {[0, 1, 2].map((i) => (
        <tr key={i} className="stat-table__skeleton" aria-hidden="true">
          <td colSpan={colCount}>
            <span />
          </td>
        </tr>
      ))}
    </>
  )
}

/**
 * Sorts a copy of the rows. Ties keep their original order (stable), and
 * missing values (null) always go last, whichever direction.
 */
export function sortRows<Row>(rows: Row[], columns: Column<Row>[], sort?: Sort): Row[] {
  const column = sort && columns.find((c) => c.key === sort.key)
  if (!sort || !column?.sortValue) return rows
  const value = column.sortValue
  const factor = sort.direction === 'ascending' ? 1 : -1
  return rows
    .map((row, index) => ({ row, index, v: value(row) }))
    .sort((a, b) => {
      if (a.v === null && b.v === null) return a.index - b.index
      if (a.v === null) return 1
      if (b.v === null) return -1
      const cmp =
        typeof a.v === 'number' && typeof b.v === 'number'
          ? a.v - b.v
          : String(a.v).localeCompare(String(b.v))
      return cmp === 0 ? a.index - b.index : cmp * factor
    })
    .map(({ row }) => row)
}
