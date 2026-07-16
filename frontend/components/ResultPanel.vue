<template>
  <Teleport to="body">
    <div v-if="visible" class="fixed inset-0 z-50 flex items-center justify-center p-4 bg-black/30 backdrop-blur-sm" @click.self="$emit('close')">
      <div class="modal-enter bg-white rounded-3xl shadow-2xl max-w-lg w-full p-8 relative overflow-hidden">
        <div class="absolute top-0 left-0 right-0 h-2" :class="resultConfig.gradientClass"></div>

        <button class="absolute top-4 right-4 w-8 h-8 flex items-center justify-center rounded-full text-gray-400 hover:bg-gray-100 transition" @click="$emit('close')">
          <svg class="w-5 h-5" fill="none" stroke="currentColor" viewBox="0 0 24 24" stroke-width="2">
            <path stroke-linecap="round" stroke-linejoin="round" d="M6 18L18 6M6 6l12 12"/>
          </svg>
        </button>

        <div class="text-center mb-2">
          <div class="w-20 h-20 mx-auto rounded-full flex items-center justify-center mb-3" :class="resultConfig.iconClass">
            <svg class="w-10 h-10 text-white" fill="none" stroke="currentColor" viewBox="0 0 24 24" stroke-width="2">
              <path stroke-linecap="round" stroke-linejoin="round" d="M16.5 18.75h-9m9 0a3 3 0 013 3h-15a3 3 0 013-3m9 0v-3.375c0-.621.503-1.125 1.125-1.125h.871M7.5 18.75v-3.375c0-.621-.503-1.125-1.125-1.125H5.504M7.5 15V12m0 0a3 3 0 013-3h3a3 3 0 013 3v3m-9 0V8.25c0-.621-.503-1.125-1.125-1.125H3.375a1.125 1.125 0 00-1.125 1.125V12m0 0v6.75"/>
            </svg>
          </div>
          <h2 class="text-2xl font-extrabold text-gray-800">{{ resultConfig.title }}</h2>
          <p class="text-sm text-gray-400 mt-1">{{ resultConfig.subtitle }}</p>
        </div>

        <div class="grid grid-cols-2 gap-3 my-6">
          <div class="bg-indigo-50 rounded-2xl p-4 text-center">
            <div class="text-xs font-semibold text-indigo-400 uppercase mb-1">WPM</div>
            <div class="text-3xl font-extrabold text-indigo-600 mono">{{ stats.wpm }}</div>
          </div>
          <div class="bg-emerald-50 rounded-2xl p-4 text-center">
            <div class="text-xs font-semibold text-emerald-400 uppercase mb-1">Accuracy</div>
            <div class="text-3xl font-extrabold text-emerald-600 mono">{{ stats.accuracy }}%</div>
          </div>
          <div class="bg-blue-50 rounded-2xl p-4 text-center">
            <div class="text-xs font-semibold text-blue-400 uppercase mb-1">Time</div>
            <div class="text-3xl font-extrabold text-blue-600 mono">{{ (stats.durationMs / 1000).toFixed(1) }}s</div>
          </div>
          <div class="bg-red-50 rounded-2xl p-4 text-center">
            <div class="text-xs font-semibold text-red-400 uppercase mb-1">Errors</div>
            <div class="text-3xl font-extrabold text-red-500 mono">{{ stats.errorCount }}</div>
          </div>
        </div>

        <div class="flex items-center justify-between bg-gray-50 rounded-xl px-4 py-3 mb-6">
          <span class="text-sm text-gray-500">Correct Characters</span>
          <span class="text-sm font-bold text-gray-700 mono">{{ stats.correctCount }} / {{ stats.charCount }}</span>
        </div>

        <div class="flex gap-3">
          <button class="flex-1 py-3 rounded-xl text-sm font-semibold bg-indigo-500 text-white hover:bg-indigo-600 transition shadow-md shadow-indigo-200" @click="$emit('restart')">
            Try Again
          </button>
          <button class="flex-1 py-3 rounded-xl text-sm font-semibold bg-white text-gray-600 border border-gray-200 hover:border-indigo-300 hover:text-indigo-500 transition" @click="$emit('newText')">
            New Text
          </button>
        </div>
      </div>
    </div>
  </Teleport>
</template>

<script setup lang="ts">
import type { GameStats } from '~/types'

const props = defineProps<{
  visible: boolean
  stats: GameStats
}>()

defineEmits<{
  close: []
  restart: []
  newText: []
}>()

const resultConfig = computed(() => {
  const wpm = props.stats.wpm
  if (wpm >= 80) return {
    title: 'Legendary!',
    subtitle: 'You type like a machine! Unbelievable speed!',
    gradientClass: 'bg-gradient-to-r from-amber-400 to-orange-500',
    iconClass: 'bg-gradient-to-br from-amber-400 to-orange-500'
  }
  if (wpm >= 60) return {
    title: 'Excellent!',
    subtitle: 'Impressive speed and precision!',
    gradientClass: 'bg-gradient-to-r from-indigo-500 to-purple-500',
    iconClass: 'bg-gradient-to-br from-indigo-500 to-purple-600'
  }
  if (wpm >= 40) return {
    title: 'Great Job!',
    subtitle: 'Solid typing skills! Keep it up!',
    gradientClass: 'bg-gradient-to-r from-emerald-400 to-teal-500',
    iconClass: 'bg-gradient-to-br from-emerald-400 to-teal-500'
  }
  if (wpm >= 20) return {
    title: 'Good Effort!',
    subtitle: 'You are making good progress!',
    gradientClass: 'bg-gradient-to-r from-blue-400 to-cyan-500',
    iconClass: 'bg-gradient-to-br from-blue-400 to-cyan-500'
  }
  return {
    title: 'Keep Practicing!',
    subtitle: 'Practice makes perfect! Try again!',
    gradientClass: 'bg-gradient-to-r from-gray-400 to-gray-500',
    iconClass: 'bg-gradient-to-br from-gray-400 to-gray-500'
  }
})
</script>
