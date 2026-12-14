// Copyright 2026 Harrison Kyle Wiseman
// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0

import { describe, expect, it } from 'vitest'
import { bio, decisionText, gameDate, gameSavePct, opponentText, resultText, seasonLabel, subtitle } from './playerData'
import { foxProfile, kirkProfile } from './testProfiles'

describe('gameDate', () => {
  it('shows the day in Toronto time, not UTC', () => {
    // Game 210 started 7 PM Toronto time on Nov 21, which is Nov 22 in UTC.
    expect(gameDate('2025-11-22T00:00:00Z')).toEqual({
      short: 'Nov 21',
      long: 'Friday, November 21, 2025',
      iso: '2025-11-21',
    })
  })
  it('handles daylight saving time', () => {
    // 7 PM EDT on March 18, 2026 is 23:00 UTC the same day.
    expect(gameDate('2026-03-18T23:00:00Z').iso).toBe('2026-03-18')
  })
})

describe('game text', () => {
  const g = { home: true, opponent: 'TOR', result: 'W' as const, teamGoals: 5, opponentGoals: 1, overtime: false, shootout: false }
  it('names home and away games', () => {
    expect(opponentText(g)).toBe('vs TOR')
    expect(opponentText({ ...g, home: false })).toBe('@ TOR')
  })
  it('writes her team’s score first, with OT or SO', () => {
    expect(resultText(g)).toBe('W 5–1')
    expect(resultText({ ...g, result: 'L', teamGoals: 2, opponentGoals: 3, overtime: true })).toBe('L 2–3 OT')
    expect(resultText({ ...g, teamGoals: 2, opponentGoals: 1, overtime: true, shootout: true })).toBe('W 2–1 SO')
  })
  it('shows a dash for no decision', () => {
    expect(decisionText('')).toBe('—')
    expect(decisionText('SOL')).toBe('SOL')
  })
  it('works out a game save percentage', () => {
    expect(gameSavePct({ sa: 31, sv: 30 })).toBeCloseTo(0.9677, 4)
    expect(gameSavePct({ sa: 0, sv: 0 })).toBeNull()
  })
})

describe('seasonLabel', () => {
  it('names known seasons and falls back for others', () => {
    expect(seasonLabel(8)).toBe('2025–26')
    expect(seasonLabel(1)).toBe('2024')
    expect(seasonLabel(42)).toBe('Season 42')
  })
})

describe('player details', () => {
  const today = new Date(2026, 11, 13)
  it('builds the subtitle from her newest roster spot', () => {
    expect(subtitle(foxProfile.player)).toBe('#27 · Forward · Minnesota Frost')
    expect(subtitle({ ...foxProfile.player, roster: null })).toBe('Not on a current roster')
  })
  it('lists age, height, hand and birthdate', () => {
    expect(bio(foxProfile.player, today)).toEqual([
      { label: 'Age', value: '26' },
      { label: 'Height', value: '5′10″' },
      { label: 'Shoots', value: 'Right' },
      { label: 'Born', value: 'March 17, 2000' },
    ])
  })
  it('says catches for a goalie', () => {
    expect(bio(kirkProfile.player, today)[2]).toEqual({ label: 'Catches', value: 'Left' })
  })
  it('says catches for a goalie known only from her games', () => {
    const p = { ...kirkProfile.player, roster: null, catches: null, shoots: null }
    expect(bio(p, today)[2]).toEqual({ label: 'Shoots', value: 'Not listed' })
    expect(bio(p, today, true)[2]).toEqual({ label: 'Catches', value: 'Not listed' })
  })
  it('spells out missing details', () => {
    const p = { ...foxProfile.player, birthdate: null, heightIn: null, shoots: null }
    expect(bio(p, today).map((i) => i.value)).toEqual(['Not listed', 'Not listed', 'Not listed', 'Not listed'])
  })
})
