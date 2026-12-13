// Copyright 2026 Harrison Kyle Wiseman
// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0

import { act, render, screen, within } from '@testing-library/react'
import { useState } from 'react'
import { beforeAll, describe, expect, it } from 'vitest'
import { PlayerCard, type PlayerCardData } from './PlayerCard'
import { PlayerCell } from './PlayerCell'

// jsdom doesn't implement <dialog> methods; a minimal stand-in that opens,
// closes and fires the close event like a browser does.
beforeAll(() => {
  const proto = HTMLDialogElement.prototype
  proto.showModal ??= function (this: HTMLDialogElement) {
    this.setAttribute('open', '')
  }
  proto.close ??= function (this: HTMLDialogElement) {
    if (!this.hasAttribute('open')) return
    this.removeAttribute('open')
    this.dispatchEvent(new Event('close'))
  }
})

const holt: PlayerCardData = {
  name: 'Maren Holt',
  subtitle: 'Forward · Minnesota Frost',
  highlights: [
    { label: 'FP/G', value: '2.86' },
    { label: 'Points', value: '39' },
  ],
  stats: [
    { label: 'Goals', value: '18' },
    { label: 'Plus/minus', value: '+14' },
  ],
  href: '/players/maren-holt',
}

function Harness() {
  const [player, setPlayer] = useState<PlayerCardData | null>(null)
  return (
    <>
      <PlayerCell name="Maren Holt" detail="F · MIN" onSelect={() => setPlayer(holt)} />
      <PlayerCard player={player} onClose={() => setPlayer(null)} />
    </>
  )
}

describe('PlayerCard', () => {
  it('opens from the player cell as a dialog named for the player, with their stats', () => {
    render(<Harness />)
    const cell = screen.getByRole('button', { name: /Maren Holt/ })
    expect(cell).toHaveAttribute('aria-haspopup', 'dialog')

    act(() => cell.click())

    const dialog = screen.getByRole('dialog', { name: 'Maren Holt' })
    expect(dialog).toHaveAttribute('open')
    expect(within(dialog).getByText('Forward · Minnesota Frost')).toBeInTheDocument()
    expect(within(dialog).getByText('Plus/minus').nextElementSibling).toHaveTextContent('+14')
    expect(within(dialog).getByRole('link', { name: 'Full player page' })).toHaveAttribute(
      'href',
      '/players/maren-holt',
    )
  })

  it('leaves out the player-page link when there is no page yet', () => {
    const noPage: PlayerCardData = { ...holt, href: undefined }
    render(<PlayerCard player={noPage} onClose={() => {}} />)
    const dialog = screen.getByRole('dialog', { name: 'Maren Holt' })
    expect(within(dialog).queryByRole('link')).toBeNull()
  })

  it('closes from the close button and returns focus to the player cell', () => {
    render(<Harness />)
    const cell = screen.getByRole('button', { name: /Maren Holt/ })
    cell.focus()
    act(() => cell.click())

    act(() => screen.getByRole('button', { name: 'Close player card' }).click())

    expect(screen.queryByRole('dialog')).toBeNull()
    expect(cell).toHaveFocus()
  })
})
