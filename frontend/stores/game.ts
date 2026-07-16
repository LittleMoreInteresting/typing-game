import { defineStore } from 'pinia'
import type { TextItem } from '~/types'

export const useGameStore = defineStore('game', () => {
  const currentText = ref<TextItem | null>(null)
  const difficulty = ref<'easy' | 'medium' | 'hard'>('easy')
  const currentIndex = ref(0)
  const startTime = ref<number | null>(null)
  const endTime = ref<number | null>(null)
  const isPlaying = ref(false)
  const isPaused = ref(false)
  const isComplete = ref(false)
  const correctCount = ref(0)
  const errorCount = ref(0)
  const totalKeystrokes = ref(0)
  const errorPositions = ref<Set<number>>(new Set())
  const pausedDuration = ref(0)
  const pauseStartTime = ref<number | null>(null)

  const apiBase = useRuntimeConfig().public.apiBase
  const authStore = useAuthStore()

  function resetState() {
    currentIndex.value = 0
    startTime.value = null
    endTime.value = null
    isPlaying.value = false
    isPaused.value = false
    isComplete.value = false
    correctCount.value = 0
    errorCount.value = 0
    totalKeystrokes.value = 0
    errorPositions.value = new Set()
    pausedDuration.value = 0
    pauseStartTime.value = null
  }

  async function fetchRandomText() {
    const res = await $fetch<TextItem>(`${apiBase}/texts/random`, {
      params: { difficulty: difficulty.value }
    })
    currentText.value = res
    resetState()
    return res
  }

  async function fetchDailyText() {
    const res = await $fetch<TextItem>(`${apiBase}/texts/daily`, {
      params: { difficulty: difficulty.value }
    })
    currentText.value = res
    resetState()
    return res
  }

  function startGame() {
    if (isPlaying.value || isComplete.value) return
    isPlaying.value = true
    startTime.value = Date.now()
  }

  function pauseGame() {
    if (!isPlaying.value || isComplete.value) return
    isPaused.value = true
    isPlaying.value = false
    pauseStartTime.value = Date.now()
  }

  function resumeGame() {
    if (isPlaying.value || isComplete.value) return
    isPaused.value = false
    isPlaying.value = true
    if (pauseStartTime.value) {
      pausedDuration.value += Date.now() - pauseStartTime.value
      pauseStartTime.value = null
    }
  }

  function completeGame() {
    isPlaying.value = false
    isComplete.value = true
    endTime.value = Date.now()
  }

  function getElapsedTime(): number {
    if (!startTime.value) return 0
    if (endTime.value) {
      return (endTime.value - startTime.value - pausedDuration.value) / 1000
    }
    if (isPaused.value && pauseStartTime.value) {
      return (pauseStartTime.value - startTime.value - pausedDuration.value) / 1000
    }
    return (Date.now() - startTime.value - pausedDuration.value) / 1000
  }

  function calculateWPM(): number {
    const elapsed = getElapsedTime()
    if (elapsed === 0) return 0
    const wordsTyped = currentIndex.value / 5
    return Math.round(wordsTyped / (elapsed / 60))
  }

  function calculateAccuracy(): number {
    if (totalKeystrokes.value === 0) return 100
    return Math.round((correctCount.value / totalKeystrokes.value) * 100)
  }

  async function submitScore() {
    if (!authStore.isLoggedIn || !currentText.value) return null

    const elapsed = getElapsedTime()
    const wpm = calculateWPM()
    const accuracy = calculateAccuracy()

    try {
      const res = await $fetch('/scores', {
        baseURL: apiBase,
        method: 'POST',
        headers: authStore.getAuthHeaders(),
        body: {
          text_id: currentText.value.id,
          wpm,
          accuracy,
          duration_ms: Math.round(elapsed * 1000),
          error_count: errorCount.value,
          char_count: currentText.value.content.length,
          correct_count: correctCount.value,
          difficulty: currentText.value.difficulty
        }
      })
      return res
    } catch (e) {
      console.error('Failed to submit score:', e)
      return null
    }
  }

  return {
    currentText, difficulty, currentIndex, startTime, endTime,
    isPlaying, isPaused, isComplete, correctCount, errorCount,
    totalKeystrokes, errorPositions, pausedDuration, pauseStartTime,
    resetState, fetchRandomText, fetchDailyText,
    startGame, pauseGame, resumeGame, completeGame,
    getElapsedTime, calculateWPM, calculateAccuracy, submitScore
  }
})
