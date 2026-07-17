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

  // Reactive clock for the stats bar. Date.now() is not reactive, so without
  // a ticker the displayed time/WPM would freeze between keystrokes.
  const now = ref(Date.now())
  let ticker: ReturnType<typeof setInterval> | undefined

  function startTicker() {
    stopTicker()
    now.value = Date.now()
    ticker = setInterval(() => { now.value = Date.now() }, 100)
  }

  function stopTicker() {
    if (ticker !== undefined) {
      clearInterval(ticker)
      ticker = undefined
    }
  }

  function resetState() {
    stopTicker()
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
    startTicker()
  }

  function pauseGame() {
    if (!isPlaying.value || isComplete.value) return
    isPaused.value = true
    isPlaying.value = false
    pauseStartTime.value = Date.now()
    stopTicker()
  }

  function resumeGame() {
    if (isPlaying.value || isComplete.value) return
    isPaused.value = false
    isPlaying.value = true
    if (pauseStartTime.value) {
      pausedDuration.value += Date.now() - pauseStartTime.value
      pauseStartTime.value = null
    }
    startTicker()
  }

  function completeGame() {
    isPlaying.value = false
    isComplete.value = true
    endTime.value = Date.now()
    stopTicker()
  }

  // typeChar records one printable keypress at the cursor. Errors are
  // historical: fixing a mistake with backspace must not restore accuracy.
  function typeChar(char: string) {
    if (!currentText.value) return
    if (currentIndex.value >= currentText.value.content.length) return

    const expected = currentText.value.content[currentIndex.value]
    totalKeystrokes.value++
    if (char === expected) {
      correctCount.value++
      errorPositions.value.delete(currentIndex.value)
    } else {
      errorCount.value++
      errorPositions.value.add(currentIndex.value)
    }
    currentIndex.value++
    if (currentIndex.value >= currentText.value.content.length) {
      completeGame()
    }
  }

  // backspace moves the cursor back one position. totalKeystrokes and
  // errorCount are NOT decremented — only the net correct count (which feeds
  // WPM) follows the cursor backwards.
  function backspace() {
    if (currentIndex.value === 0) return
    currentIndex.value--
    if (errorPositions.value.has(currentIndex.value)) {
      // Display marker only; re-evaluated when the char is retyped.
      errorPositions.value.delete(currentIndex.value)
    } else if (correctCount.value > 0) {
      correctCount.value--
    }
  }

  function getElapsedTime(): number {
    if (!startTime.value) return 0
    if (endTime.value) {
      return (endTime.value - startTime.value - pausedDuration.value) / 1000
    }
    if (isPaused.value && pauseStartTime.value) {
      return (pauseStartTime.value - startTime.value - pausedDuration.value) / 1000
    }
    return (now.value - startTime.value - pausedDuration.value) / 1000
  }

  function calculateWPM(): number {
    const elapsed = getElapsedTime()
    if (elapsed === 0) return 0
    // Only net-correct characters count — mistyped chars must not inflate WPM.
    const wordsTyped = correctCount.value / 5
    return Math.round(wordsTyped / (elapsed / 60))
  }

  function calculateAccuracy(): number {
    if (totalKeystrokes.value === 0) return 100
    // Accuracy = correct keypresses / all keypresses, counted at press time.
    // Backspace never rewrites history: totalKeystrokes and errorCount only
    // ever increase. (correctCount is net-of-backspace and feeds WPM only.)
    return Math.round(((totalKeystrokes.value - errorCount.value) / totalKeystrokes.value) * 100)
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
    startGame, pauseGame, resumeGame, completeGame, stopTicker,
    typeChar, backspace,
    getElapsedTime, calculateWPM, calculateAccuracy, submitScore
  }
})
