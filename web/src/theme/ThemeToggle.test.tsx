import { act, render, screen } from '@testing-library/react'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { ThemeToggle } from './ThemeToggle'


let deviceDark = false
const mediaListeners = new Set<() => void>()

beforeEach(() => {
  localStorage.clear()
  delete document.documentElement.dataset.theme
  deviceDark = false
  vi.stubGlobal('matchMedia', () => ({
    get matches() {
      return deviceDark
    },
    addEventListener: (_: string, fn: () => void) => mediaListeners.add(fn),
    removeEventListener: (_: string, fn: () => void) => mediaListeners.delete(fn),
  }))
})

afterEach(() => {
  vi.unstubAllGlobals()
  mediaListeners.clear()
})

describe('ThemeToggle', () => {
  it('offers dark mode on a light device, and switches when pressed', () => {
    render(<ThemeToggle />)
    const button = screen.getByRole('button', { name: 'Switch to dark mode' })

    act(() => button.click())

    expect(document.documentElement.dataset.theme).toBe('dark')
    expect(screen.getByRole('button', { name: 'Switch to light mode' })).toBeInTheDocument()
  })

  it('offers light mode on a dark device', () => {
    deviceDark = true
    render(<ThemeToggle />)
    expect(screen.getByRole('button', { name: 'Switch to light mode' })).toBeInTheDocument()
  })

  it('updates when the device setting changes', () => {
    render(<ThemeToggle />)
    act(() => {
      deviceDark = true
      mediaListeners.forEach((fn) => fn())
    })
    expect(screen.getByRole('button', { name: 'Switch to light mode' })).toBeInTheDocument()
  })
})
