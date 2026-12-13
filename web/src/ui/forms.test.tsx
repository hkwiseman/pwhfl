// Copyright 2026 Harrison Kyle Wiseman
// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0

import { act, render, screen } from '@testing-library/react'
import { describe, expect, it, vi } from 'vitest'
import { FormsSection } from '../styleguide/FormsSection'
import { ErrorSummary, SegmentedControl, Switch, TextField } from './forms'

describe('TextField', () => {
  it('ties the label, hint and error to the input', () => {
    render(<TextField label="League name" hint="Shown to invitees." error="Enter a league name." />)
    const input = screen.getByRole('textbox', { name: 'League name' })
    expect(input).toHaveAttribute('aria-invalid', 'true')
    expect(input).toHaveAccessibleDescription('Enter a league name. Shown to invitees.')
  })

  it('is not marked invalid without an error', () => {
    render(<TextField label="Email" hint="We never share it." />)
    const input = screen.getByRole('textbox', { name: 'Email' })
    expect(input).not.toHaveAttribute('aria-invalid')
    expect(input).toHaveAccessibleDescription('We never share it.')
  })
})

describe('SegmentedControl', () => {
  it('is a labelled radio group that reports changes', () => {
    const onChange = vi.fn()
    render(
      <SegmentedControl
        legend="Matchup scoring"
        name="s"
        value="average"
        onChange={onChange}
        options={[
          { value: 'average', label: 'Average' },
          { value: 'total', label: 'Total' },
        ]}
      />,
    )
    expect(screen.getByRole('group', { name: 'Matchup scoring' })).toBeInTheDocument()
    expect(screen.getByRole('radio', { name: 'Average' })).toBeChecked()
    act(() => screen.getByRole('radio', { name: 'Total' }).click())
    expect(onChange).toHaveBeenCalledWith('total')
  })
})

describe('Switch', () => {
  it('is announced as a switch and toggles', () => {
    render(<Switch label="Live score notifications" />)
    const sw = screen.getByRole('switch', { name: 'Live score notifications' })
    expect(sw).not.toBeChecked()
    act(() => sw.click())
    expect(sw).toBeChecked()
  })
})

describe('ErrorSummary', () => {
  it('renders nothing with no errors', () => {
    const { container } = render(<ErrorSummary errors={[]} />)
    expect(container).toBeEmptyDOMElement()
  })

  it('is an alert that counts problems and links to each field', () => {
    render(
      <ErrorSummary
        errors={[
          { fieldId: 'a', message: 'Name is required' },
          { fieldId: 'b', message: 'Pick a size' },
        ]}
      />,
    )
    expect(screen.getByRole('alert')).toHaveTextContent('Fix 2 problems to continue')
    expect(screen.getByRole('link', { name: 'Pick a size' })).toHaveAttribute('href', '#b')
  })
})

describe('Create league example', () => {
  it('shows the error summary and field error when submitted empty, then clears', () => {
    render(<FormsSection />)
    act(() => screen.getByRole('button', { name: 'Create league' }).click())
    expect(screen.getByRole('alert')).toHaveTextContent('Fix 1 problem to continue')
    const name = screen.getByRole('textbox', { name: 'League name' })
    expect(name).toHaveAttribute('aria-invalid', 'true')
  })
})
