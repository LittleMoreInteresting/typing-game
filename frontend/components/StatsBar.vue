<template>
  <div class="grid grid-cols-2 md:grid-cols-4 gap-3 mb-6">
    <div class="bg-white rounded-2xl p-4 shadow-sm border border-gray-100 hover:shadow-md transition">
      <div class="text-xs font-semibold text-gray-400 uppercase tracking-wide mb-1">WPM</div>
      <div class="flex items-baseline gap-1">
        <span class="text-3xl font-bold text-gray-800 mono" :class="{ pulse: pulseWpm }">{{ wpm }}</span>
        <span class="text-xs text-gray-400">w/m</span>
      </div>
    </div>
    <div class="bg-white rounded-2xl p-4 shadow-sm border border-gray-100 hover:shadow-md transition">
      <div class="text-xs font-semibold text-gray-400 uppercase tracking-wide mb-1">Accuracy</div>
      <div class="flex items-baseline gap-1">
        <span class="text-3xl font-bold text-gray-800 mono">{{ accuracy }}</span>
        <span class="text-xs text-gray-400">%</span>
      </div>
    </div>
    <div class="bg-white rounded-2xl p-4 shadow-sm border border-gray-100 hover:shadow-md transition">
      <div class="text-xs font-semibold text-gray-400 uppercase tracking-wide mb-1">Time</div>
      <div class="flex items-baseline gap-1">
        <span class="text-3xl font-bold text-gray-800 mono">{{ time }}</span>
        <span class="text-xs text-gray-400">sec</span>
      </div>
    </div>
    <div class="bg-white rounded-2xl p-4 shadow-sm border border-gray-100 hover:shadow-md transition">
      <div class="text-xs font-semibold text-gray-400 uppercase tracking-wide mb-1">Errors</div>
      <div class="flex items-baseline gap-1">
        <span class="text-3xl font-bold text-gray-800 mono">{{ errors }}</span>
        <span class="text-xs text-gray-400">chars</span>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
defineProps<{
  wpm: number
  accuracy: number
  time: string
  errors: number
  pulseWpm?: boolean
}>()
</script>
