import { describe, it, expect } from 'vitest'
import type { GameStats, User, TextItem, Score, LeaderboardEntry } from '~/types'

describe('TypeScript Type Definitions', () => {
  it('should correctly type a User', () => {
    const user: User = {
      id: 1,
      username: 'testuser',
      email: 'test@example.com',
      role: 'user'
    }
    expect(user.id).toBe(1)
    expect(user.username).toBe('testuser')
    expect(user.role).toBe('user')
  })

  it('should correctly type an admin User', () => {
    const admin: User = {
      id: 2,
      username: 'admin',
      email: 'admin@typemaster.com',
      role: 'admin'
    }
    expect(admin.role).toBe('admin')
  })

  it('should correctly type a TextItem', () => {
    const text: TextItem = {
      id: 1,
      content: 'The quick brown fox',
      difficulty: 'easy',
      tags: ['basic'],
      status: 'active',
      created_at: '2024-01-01T00:00:00Z'
    }
    expect(text.difficulty).toBe('easy')
    expect(text.tags).toContain('basic')
  })

  it('should correctly type a Score', () => {
    const score: Score = {
      id: 1,
      user_id: 1,
      text_id: 1,
      wpm: 65,
      accuracy: 95.5,
      duration_ms: 30000,
      error_count: 3,
      char_count: 100,
      correct_count: 97,
      created_at: '2024-01-01T00:00:00Z'
    }
    expect(score.wpm).toBe(65)
    expect(score.accuracy).toBe(95.5)
  })

  it('should correctly type a LeaderboardEntry', () => {
    const entry: LeaderboardEntry = {
      score_id: 1,
      user_id: 1,
      username: 'champion',
      wpm: 100,
      accuracy: 99.0,
      duration_ms: 20000,
      error_count: 1,
      rank: 1,
      created_at: '2024-01-01T00:00:00Z'
    }
    expect(entry.rank).toBe(1)
  })

  it('should correctly type GameStats', () => {
    const stats: GameStats = {
      wpm: 55,
      accuracy: 92,
      durationMs: 45000,
      errorCount: 5,
      charCount: 200,
      correctCount: 195
    }
    expect(stats.wpm).toBe(55)
    expect(stats.errorCount).toBe(5)
  })
})

describe('WPM Calculation Logic', () => {
  // Simulate the WPM calculation from the game store
  function calculateWPM(charIndex: number, elapsedSeconds: number): number {
    if (elapsedSeconds === 0) return 0
    const wordsTyped = charIndex / 5
    return Math.round(wordsTyped / (elapsedSeconds / 60))
  }

  it('should calculate WPM correctly', () => {
    // 100 characters in 30 seconds = 40 WPM
    const wpm = calculateWPM(100, 30)
    expect(wpm).toBe(40)
  })

  it('should return 0 when no time elapsed', () => {
    const wpm = calculateWPM(0, 0)
    expect(wpm).toBe(0)
  })

  it('should calculate high WPM for fast typing', () => {
    // 200 characters in 20 seconds = 120 WPM
    const wpm = calculateWPM(200, 20)
    expect(wpm).toBe(120)
  })
})

describe('Accuracy Calculation Logic', () => {
  function calculateAccuracy(correctCount: number, totalKeystrokes: number): number {
    if (totalKeystrokes === 0) return 100
    return Math.round((correctCount / totalKeystrokes) * 100)
  }

  it('should return 100% when no keystrokes', () => {
    expect(calculateAccuracy(0, 0)).toBe(100)
  })

  it('should calculate perfect accuracy', () => {
    expect(calculateAccuracy(100, 100)).toBe(100)
  })

  it('should calculate 50% accuracy', () => {
    expect(calculateAccuracy(50, 100)).toBe(50)
  })

  it('should round to nearest integer', () => {
    expect(calculateAccuracy(95, 100)).toBe(95)
    expect(calculateAccuracy(97, 100)).toBe(97)
  })
})

describe('Result Message Logic', () => {
  type ResultConfig = {
    title: string
    subtitle: string
  }

  function getResultConfig(wpm: number): ResultConfig {
    if (wpm >= 80) return { title: 'Legendary!', subtitle: 'You type like a machine!' }
    if (wpm >= 60) return { title: 'Excellent!', subtitle: 'Impressive speed and precision!' }
    if (wpm >= 40) return { title: 'Great Job!', subtitle: 'Solid typing skills!' }
    if (wpm >= 20) return { title: 'Good Effort!', subtitle: 'Making good progress!' }
    return { title: 'Keep Practicing!', subtitle: 'Practice makes perfect!' }
  }

  it('should return Legendary for 80+ WPM', () => {
    expect(getResultConfig(80).title).toBe('Legendary!')
    expect(getResultConfig(100).title).toBe('Legendary!')
  })

  it('should return Excellent for 60-79 WPM', () => {
    expect(getResultConfig(60).title).toBe('Excellent!')
    expect(getResultConfig(79).title).toBe('Excellent!')
  })

  it('should return Great Job for 40-59 WPM', () => {
    expect(getResultConfig(40).title).toBe('Great Job!')
    expect(getResultConfig(59).title).toBe('Great Job!')
  })

  it('should return Good Effort for 20-39 WPM', () => {
    expect(getResultConfig(20).title).toBe('Good Effort!')
    expect(getResultConfig(39).title).toBe('Good Effort!')
  })

  it('should return Keep Practicing for <20 WPM', () => {
    expect(getResultConfig(0).title).toBe('Keep Practicing!')
    expect(getResultConfig(19).title).toBe('Keep Practicing!')
  })
})
