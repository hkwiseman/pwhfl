// Copyright 2026 Harrison Kyle Wiseman
// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0

import { fireEvent, render, screen } from '@testing-library/react'
import { describe, expect, it } from 'vitest'
import { embedUrl, thumbnailUrl, VideoPlayer } from './VideoPlayer'

describe('VideoPlayer', () => {
  it('shows only a thumbnail button until the reader asks to play', () => {
    const { container } = render(<VideoPlayer videoId="abcdefghijk" title="Frost highlights" />)
    expect(container.querySelector('iframe')).toBeNull()
    const button = screen.getByRole('button', { name: 'Play video: Frost highlights' })
    const img = button.querySelector('img')
    expect(img).toHaveAttribute('src', 'https://i.ytimg.com/vi/abcdefghijk/mqdefault.jpg')
    expect(img).toHaveAttribute('alt', '')
    expect(screen.getByText('Plays from YouTube')).toBeInTheDocument()

    fireEvent.click(button)
    const frame = screen.getByTitle('YouTube video player: Frost highlights')
    expect(frame).toHaveAttribute('src', 'https://www.youtube-nocookie.com/embed/abcdefghijk?autoplay=1&rel=0')
    expect(screen.queryByRole('button')).toBeNull()
  })

  it('renders nothing for a malformed video ID', () => {
    const { container } = render(<VideoPlayer videoId={'x"><script>'} title="Bad" />)
    expect(container).toBeEmptyDOMElement()
  })

  it('builds YouTube URLs from the ID only', () => {
    expect(thumbnailUrl('A_b-1234567')).toBe('https://i.ytimg.com/vi/A_b-1234567/mqdefault.jpg')
    expect(embedUrl('A_b-1234567')).toBe('https://www.youtube-nocookie.com/embed/A_b-1234567?autoplay=1&rel=0')
  })
})
