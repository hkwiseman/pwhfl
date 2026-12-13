// Copyright 2026 Harrison Kyle Wiseman
// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0

import { act, fireEvent, render, screen } from '@testing-library/react'
import { describe, expect, it } from 'vitest'
import { FormsSection } from './FormsSection'

describe('Create league example', () => {
  it('marks the league name as required', () => {
    render(<FormsSection />)
    expect(screen.getByRole('textbox', { name: 'League name' })).toBeRequired()
  })

  it('hides the success message once the name changes', () => {
    render(<FormsSection />)
    const name = screen.getByRole('textbox', { name: 'League name' })
    fireEvent.change(name, { target: { value: 'Frost Fans' } })
    act(() => screen.getByRole('button', { name: 'Create league' }).click())
    expect(screen.getByRole('status')).toHaveTextContent('Frost Fans')

    fireEvent.change(name, { target: { value: '' } })
    expect(screen.queryByRole('status')).toBeNull()
  })

  it('Cancel puts scoring back to average', () => {
    render(<FormsSection />)
    act(() => screen.getByRole('radio', { name: 'Total points' }).click())
    expect(screen.getByRole('radio', { name: 'Total points' })).toBeChecked()

    act(() => screen.getByRole('button', { name: 'Cancel' }).click())
    expect(screen.getByRole('radio', { name: 'Avg points per game' })).toBeChecked()
  })
})
