import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest'
import { setActivePinia, createPinia } from 'pinia'
import { ref } from 'vue'

// The store relies on Nuxt auto-imports; provide them before instantiation.
;(globalThis as Record<string, unknown>).ref = ref
vi.stubGlobal('useRuntimeConfig', () => ({ public: { apiBase: 'http://test.local' } }))
vi.stubGlobal('useAuthStore', () => ({
  isLoggedIn: false,
  getAuthHeaders: () => ({}),
}))

import { useGameStore } from '../stores/game'
import type { TextItem } from '../types'

const sampleText: TextItem = {
  id: 1,
  content: 'hello world', // 11 chars
  difficulty: 'easy',
  tags: [],
  is_active: true,
  created_at: '',
  updated_at: '',
}

function freshStore() {
  setActivePinia(createPinia())
  const store = useGameStore()
  store.currentText = { ...sampleText }
  return store
}

function typeString(store: ReturnType<typeof freshStore>, s: string) {
  for (const ch of s) store.typeChar(ch)
}

describe('keystroke counting', () => {
  it('counts a correct keypress', () => {
    const store = freshStore()
    store.typeChar('h')
    expect(store.totalKeystrokes).toBe(1)
    expect(store.correctCount).toBe(1)
    expect(store.errorCount).toBe(0)
    expect(store.calculateAccuracy()).toBe(100)
  })

  it('counts a wrong keypress', () => {
    const store = freshStore()
    store.typeChar('x')
    expect(store.totalKeystrokes).toBe(1)
    expect(store.correctCount).toBe(0)
    expect(store.errorCount).toBe(1)
    expect(store.calculateAccuracy()).toBe(0)
  })

  it('does not restore accuracy when a mistake is backspaced and fixed', () => {
    const store = freshStore()
    store.typeChar('x')   // wrong
    store.backspace()
    store.typeChar('h')   // corrected
    expect(store.totalKeystrokes).toBe(2)
    expect(store.errorCount).toBe(1)
    expect(store.correctCount).toBe(1) // net correct, feeds WPM
    expect(store.calculateAccuracy()).toBe(50)
  })

  it('does not restore accuracy when a correct char is backspaced and retyped wrong', () => {
    const store = freshStore()
    store.typeChar('h')   // correct
    store.backspace()
    store.typeChar('x')   // wrong
    expect(store.totalKeystrokes).toBe(2)
    expect(store.errorCount).toBe(1)
    expect(store.correctCount).toBe(0)
    expect(store.calculateAccuracy()).toBe(50)
  })

  it('backspace at position 0 is a no-op', () => {
    const store = freshStore()
    store.backspace()
    expect(store.currentIndex).toBe(0)
    expect(store.totalKeystrokes).toBe(0)
  })

  it('a flawless run scores 100% accuracy', () => {
    const store = freshStore()
    typeString(store, 'hello world')
    expect(store.isComplete).toBe(true)
    expect(store.calculateAccuracy()).toBe(100)
  })
})

describe('WPM', () => {
  beforeEach(() => vi.useFakeTimers())
  afterEach(() => vi.useRealTimers())

  it('counts only correct characters', () => {
    const store = freshStore()
    store.startGame()
    typeString(store, 'hello')   // 5 correct = 1 word
    vi.advanceTimersByTime(30_000) // 0.5 min
    expect(store.calculateWPM()).toBe(2)
  })

  it('is zero when only mistakes were typed', () => {
    const store = freshStore()
    store.startGame()
    typeString(store, 'xxxxx')
    vi.advanceTimersByTime(30_000)
    expect(store.calculateWPM()).toBe(0)
  })
})

describe('timer', () => {
  beforeEach(() => vi.useFakeTimers())
  afterEach(() => vi.useRealTimers())

  it('advances while playing even without keystrokes', () => {
    const store = freshStore()
    store.startGame()
    vi.advanceTimersByTime(1_000)
    expect(store.getElapsedTime()).toBeCloseTo(1, 1)
  })

  it('freezes while paused', () => {
    const store = freshStore()
    store.startGame()
    vi.advanceTimersByTime(1_000)
    store.pauseGame()
    vi.advanceTimersByTime(5_000)
    expect(store.getElapsedTime()).toBeCloseTo(1, 1)
  })

  it('resumes after a pause without counting paused time', () => {
    const store = freshStore()
    store.startGame()
    vi.advanceTimersByTime(1_000)
    store.pauseGame()
    vi.advanceTimersByTime(5_000)
    store.resumeGame()
    vi.advanceTimersByTime(1_000)
    expect(store.getElapsedTime()).toBeCloseTo(2, 1)
  })

  it('stops at completion', () => {
    const store = freshStore()
    store.startGame()
    vi.advanceTimersByTime(1_000)
    typeString(store, 'hello world')
    expect(store.isComplete).toBe(true)
    vi.advanceTimersByTime(5_000)
    expect(store.getElapsedTime()).toBeCloseTo(1, 1)
  })
})
