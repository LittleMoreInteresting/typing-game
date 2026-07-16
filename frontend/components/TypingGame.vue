<template>
  <div class="w-full max-w-4xl mx-auto">
    <!-- Stats Bar -->
    <StatsBar
      :wpm="gameStore.calculateWPM()"
      :accuracy="gameStore.calculateAccuracy()"
      :time="gameStore.getElapsedTime().toFixed(1)"
      :errors="gameStore.errorCount"
      :pulse-wpm="pulseWpm"
    />

    <!-- Progress Bar -->
    <div class="mb-4">
      <div class="flex justify-between items-center mb-1.5">
        <span class="text-xs font-semibold text-gray-400 uppercase tracking-wide">Progress</span>
        <span class="text-xs font-semibold text-indigo-500">{{ progressPercent }}%</span>
      </div>
      <div class="w-full h-2 bg-gray-200 rounded-full overflow-hidden">
        <div class="h-full bg-gradient-to-r from-indigo-500 to-purple-500 rounded-full transition-all duration-150" :style="{ width: progressPercent + '%' }"></div>
      </div>
    </div>

    <!-- Difficulty Selector -->
    <div class="flex items-center justify-center gap-3 mb-6 flex-wrap">
      <span class="text-sm font-semibold text-gray-500 mr-1">Difficulty:</span>
      <button
        v-for="d in difficulties"
        :key="d.value"
        class="px-5 py-2 rounded-xl text-sm font-semibold transition-all"
        :class="getDifficultyClass(d.value)"
        @click="changeDifficulty(d.value)"
      >
        {{ d.label }}
      </button>
    </div>

    <!-- Text Display Area -->
    <div
      ref="textArea"
      class="bg-white rounded-3xl p-6 md:p-10 shadow-lg shadow-gray-100 border border-gray-100 mb-6 cursor-text relative select-none"
      :class="{ 'ring-3 ring-indigo-200 shadow-indigo-100': gameStore.isPlaying }"
      tabindex="0"
      @click="focusInput"
    >
      <div class="mono text-xl md:text-2xl leading-relaxed tracking-wide break-words min-h-[140px]">
        <span
          v-for="(char, i) in displayChars"
          :key="i"
          class="char"
          :class="getCharClass(i)"
        >{{ char === ' ' ? '\u00A0' : char }}</span>
      </div>

      <!-- Start Overlay -->
      <div v-if="!gameStore.isPlaying && !gameStore.isPaused && !gameStore.isComplete" class="absolute inset-0 flex items-center justify-center bg-white/80 backdrop-blur-sm rounded-3xl">
        <div class="text-center">
          <div class="w-16 h-16 mx-auto mb-3 bg-indigo-50 rounded-full flex items-center justify-center">
            <svg class="w-8 h-8 text-indigo-500 animate-pulse" fill="none" stroke="currentColor" viewBox="0 0 24 24" stroke-width="2">
              <path stroke-linecap="round" stroke-linejoin="round" d="M15.75 5.25a3 3 0 013 3m-9 6a3 3 0 013 3m-9-3a3 3 0 013-3m0 0a3 3 0 100 6m0-6a3 3 0 110 6m0 9V5.25"/>
            </svg>
          </div>
          <p class="text-gray-600 font-semibold">Click here or start typing</p>
          <p class="text-gray-400 text-sm mt-1">Press any key to begin</p>
        </div>
      </div>

      <!-- Pause Overlay -->
      <div v-if="gameStore.isPaused" class="absolute inset-0 flex items-center justify-center bg-white/80 backdrop-blur-sm rounded-3xl">
        <div class="text-center">
          <div class="w-16 h-16 mx-auto mb-3 bg-amber-50 rounded-full flex items-center justify-center">
            <svg class="w-8 h-8 text-amber-500" fill="none" stroke="currentColor" viewBox="0 0 24 24" stroke-width="2">
              <path stroke-linecap="round" stroke-linejoin="round" d="M15.75 5.25v13.5m-7.5-13.5v13.5"/>
            </svg>
          </div>
          <p class="text-gray-600 font-semibold">Paused</p>
          <p class="text-gray-400 text-sm mt-1">Click to resume</p>
        </div>
      </div>

      <!-- Complete Overlay -->
      <div v-if="gameStore.isComplete" class="absolute inset-0 flex items-center justify-center bg-white/80 backdrop-blur-sm rounded-3xl">
        <div class="text-center">
          <div class="w-16 h-16 mx-auto mb-3 bg-emerald-50 rounded-full flex items-center justify-center">
            <svg class="w-8 h-8 text-emerald-500" fill="none" stroke="currentColor" viewBox="0 0 24 24" stroke-width="2.5">
              <path stroke-linecap="round" stroke-linejoin="round" d="M4.5 12.75l6 6 9-13.5"/>
            </svg>
          </div>
          <p class="text-gray-600 font-semibold">Complete!</p>
        </div>
      </div>
    </div>

    <!-- Controls -->
    <div class="flex items-center justify-center gap-3 flex-wrap">
      <button class="flex items-center gap-2 px-6 py-3 rounded-xl text-sm font-semibold bg-indigo-500 text-white shadow-md shadow-indigo-200 hover:bg-indigo-600 transition-all hover:scale-105 active:scale-95" @click="restart">
        <svg class="w-4 h-4" fill="none" stroke="currentColor" viewBox="0 0 24 24" stroke-width="2.5">
          <path stroke-linecap="round" stroke-linejoin="round" d="M16.023 9.348h4.992v-.001M2.985 19.644v-4.992m0 0h4.992m-4.993 0l3.181 3.183a8.25 8.25 0 0013.803-3.7M4.031 9.865a8.25 8.25 0 0113.803-3.7l3.181 3.182m0-4.991v4.99"/>
        </svg>
        Restart
      </button>
      <button class="flex items-center gap-2 px-6 py-3 rounded-xl text-sm font-semibold bg-white text-gray-600 border border-gray-200 hover:border-amber-300 hover:text-amber-500 transition" @click="togglePause">
        <svg v-if="gameStore.isPlaying" class="w-4 h-4" fill="none" stroke="currentColor" viewBox="0 0 24 24" stroke-width="2.5">
          <path stroke-linecap="round" stroke-linejoin="round" d="M15.75 5.25v13.5m-7.5-13.5v13.5"/>
        </svg>
        <svg v-else class="w-4 h-4" fill="none" stroke="currentColor" viewBox="0 0 24 24" stroke-width="2.5">
          <path stroke-linecap="round" stroke-linejoin="round" d="M5.25 5.653c0-.856.917-1.398 1.667-.986l11.54 6.348a1.125 1.125 0 010 1.971l-11.54 6.347a1.125 1.125 0 01-1.667-.985V5.653z"/>
        </svg>
        {{ gameStore.isPlaying ? 'Pause' : 'Resume' }}
      </button>
      <button class="flex items-center gap-2 px-6 py-3 rounded-xl text-sm font-semibold bg-white text-gray-600 border border-gray-200 hover:border-indigo-300 hover:text-indigo-500 transition" @click="newText">
        <svg class="w-4 h-4" fill="none" stroke="currentColor" viewBox="0 0 24 24" stroke-width="2.5">
          <path stroke-linecap="round" stroke-linejoin="round" d="M16.023 9.348h4.992v-.001M2.985 19.644v-4.992m0 0h4.992m-4.993 0l3.181 3.183a8.25 8.25 0 0013.803-3.7M4.031 9.865a8.25 8.25 0 0113.803-3.7l3.181 3.182m0-4.991v4.99"/>
        </svg>
        New Text
      </button>
    </div>

    <!-- Result Panel -->
    <ResultPanel
      :visible="showResult"
      :stats="resultStats"
      @close="showResult = false"
      @restart="restart"
      @new-text="newText"
    />

    <input
      ref="hiddenInput"
      type="text"
      class="absolute opacity-0 w-px h-px pointer-events-none"
      autocomplete="off"
      autocorrect="off"
      autocapitalize="off"
      spellcheck="false"
    >
  </div>
</template>

<script setup lang="ts">
import { useGameStore } from '~/stores/game'
import type { GameStats } from '~/types'

const props = defineProps<{
  mode?: 'random' | 'daily'
}>()

const gameStore = useGameStore()
const textArea = ref<HTMLElement>()
const hiddenInput = ref<HTMLInputElement>()
const showResult = ref(false)
const pulseWpm = ref(false)
const charStates = ref<('pending' | 'correct' | 'incorrect' | 'current')[]>([])

const difficulties = [
  { value: 'easy' as const, label: 'Easy' },
  { value: 'medium' as const, label: 'Medium' },
  { value: 'hard' as const, label: 'Hard' },
]

const displayChars = computed(() => gameStore.currentText?.content.split('') || [])

const progressPercent = computed(() => {
  if (!gameStore.currentText) return 0
  return Math.round((gameStore.currentIndex / gameStore.currentText.content.length) * 100)
})

const resultStats = computed<GameStats>(() => ({
  wpm: gameStore.calculateWPM(),
  accuracy: gameStore.calculateAccuracy(),
  durationMs: Math.round(gameStore.getElapsedTime() * 1000),
  errorCount: gameStore.errorCount,
  charCount: gameStore.currentText?.content.length || 0,
  correctCount: gameStore.correctCount
}))

const colors: Record<string, string> = {
  easy: 'bg-emerald-500 text-white shadow-md shadow-emerald-200',
  medium: 'bg-amber-500 text-white shadow-md shadow-amber-200',
  hard: 'bg-rose-500 text-white shadow-md shadow-rose-200',
}

const inactiveClass = 'bg-white text-gray-600 border border-gray-200 hover:border-indigo-300 hover:text-indigo-500'

function getDifficultyClass(d: string) {
  return gameStore.difficulty === d ? colors[d] : inactiveClass
}

function getCharClass(i: number) {
  if (i < gameStore.currentIndex) {
    return gameStore.errorPositions.has(i) ? 'incorrect' : 'correct'
  }
  if (i === gameStore.currentIndex) {
    return 'current'
  }
  return 'pending'
}

function focusInput() {
  hiddenInput.value?.focus()
  if (gameStore.isPaused) {
    gameStore.resumeGame()
  }
}

function handleKeydown(e: KeyboardEvent) {
  if (e.key === 'Escape') {
    e.preventDefault()
    restart()
    return
  }

  if (gameStore.isComplete) return

  if (!gameStore.isPlaying && !gameStore.isPaused) {
    if (e.key.length === 1 && !e.ctrlKey && !e.metaKey && !e.altKey) {
      gameStore.startGame()
    } else {
      return
    }
  }

  if (gameStore.isPaused) return

  if (e.key === 'Backspace') {
    e.preventDefault()
    handleBackspace()
    return
  }

  if (e.key.length !== 1 || e.ctrlKey || e.metaKey || e.altKey) return

  e.preventDefault()
  handleCharacter(e.key)
}

function handleCharacter(char: string) {
  if (!gameStore.currentText) return
  if (gameStore.currentIndex >= gameStore.currentText.content.length) return

  const expected = gameStore.currentText.content[gameStore.currentIndex]
  gameStore.totalKeystrokes++

  if (char === expected) {
    if (!gameStore.errorPositions.has(gameStore.currentIndex)) {
      gameStore.correctCount++
    }
  } else {
    if (!gameStore.errorPositions.has(gameStore.currentIndex)) {
      gameStore.errorCount++
      gameStore.errorPositions.add(gameStore.currentIndex)
    }
  }

  gameStore.currentIndex++
  pulseWpm.value = true
  setTimeout(() => { pulseWpm.value = false }, 300)

  if (gameStore.currentIndex >= gameStore.currentText.content.length) {
    gameStore.completeGame()
    onGameComplete()
  }
}

function handleBackspace() {
  if (gameStore.currentIndex === 0) return

  gameStore.currentIndex--

  if (gameStore.errorPositions.has(gameStore.currentIndex)) {
    gameStore.errorPositions.delete(gameStore.currentIndex)
    gameStore.errorCount = gameStore.errorPositions.size
  } else {
    if (gameStore.correctCount > 0) gameStore.correctCount--
  }

  gameStore.totalKeystrokes = Math.max(0, gameStore.totalKeystrokes - 1)
}

function onGameComplete() {
  gameStore.submitScore()
  setTimeout(() => {
    showResult.value = true
  }, 800)
}

function restart() {
  gameStore.resetState()
  showResult.value = false
  nextTick(() => hiddenInput.value?.focus())
}

async function newText() {
  showResult.value = false
  await gameStore.fetchRandomText()
  nextTick(() => hiddenInput.value?.focus())
}

async function changeDifficulty(d: 'easy' | 'medium' | 'hard') {
  gameStore.difficulty = d
  await newText()
}

function togglePause() {
  if (gameStore.isPaused) {
    gameStore.resumeGame()
  } else if (gameStore.isPlaying) {
    gameStore.pauseGame()
  }
}

onMounted(async () => {
  await gameStore.fetchRandomText()
  document.addEventListener('keydown', handleKeydown)
})

onUnmounted(() => {
  document.removeEventListener('keydown', handleKeydown)
})

watch(() => props.mode, async (mode) => {
  if (mode === 'daily') {
    await gameStore.fetchDailyText()
  } else {
    await gameStore.fetchRandomText()
  }
})
</script>
