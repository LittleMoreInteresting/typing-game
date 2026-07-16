<template>
  <div>
    <AppHeader />
    <main class="max-w-4xl mx-auto p-4 md:p-8">
      <div class="text-center mb-8">
        <h1 class="text-3xl font-extrabold text-gray-800 mb-2">My Profile</h1>
        <p class="text-gray-400 text-sm" v-if="authStore.user">{{ authStore.user.username }}'s typing journey</p>
      </div>

      <!-- Stats Summary -->
      <div class="grid grid-cols-2 md:grid-cols-4 gap-3 mb-8">
        <div class="bg-white rounded-2xl p-4 shadow-sm border border-gray-100 text-center">
          <div class="text-xs font-semibold text-gray-400 uppercase mb-1">Best WPM</div>
          <div class="text-3xl font-extrabold text-indigo-600 mono">{{ bestWpm }}</div>
        </div>
        <div class="bg-white rounded-2xl p-4 shadow-sm border border-gray-100 text-center">
          <div class="text-xs font-semibold text-gray-400 uppercase mb-1">Avg Accuracy</div>
          <div class="text-3xl font-extrabold text-emerald-600 mono">{{ avgAccuracy }}%</div>
        </div>
        <div class="bg-white rounded-2xl p-4 shadow-sm border border-gray-100 text-center">
          <div class="text-xs font-semibold text-gray-400 uppercase mb-1">Total Games</div>
          <div class="text-3xl font-extrabold text-blue-600 mono">{{ scores.length }}</div>
        </div>
        <div class="bg-white rounded-2xl p-4 shadow-sm border border-gray-100 text-center">
          <div class="text-xs font-semibold text-gray-400 uppercase mb-1">My Rank</div>
          <div class="text-3xl font-extrabold text-purple-600 mono">#{{ userRank || '-' }}</div>
        </div>
      </div>

      <!-- History Table -->
      <div class="bg-white rounded-3xl shadow-lg shadow-gray-100 border border-gray-100 overflow-hidden">
        <div class="px-6 py-4 border-b border-gray-100">
          <h2 class="text-lg font-bold text-gray-700">Recent Games</h2>
        </div>
        <div v-if="loading" class="p-12 text-center text-gray-400">Loading...</div>
        <div v-else-if="scores.length === 0" class="p-12 text-center">
          <p class="text-gray-400 mb-4">No games played yet.</p>
          <NuxtLink to="/" class="inline-block px-6 py-3 rounded-xl text-sm font-semibold bg-indigo-500 text-white hover:bg-indigo-600 transition">
            Start Typing
          </NuxtLink>
        </div>
        <table v-else class="w-full">
          <thead>
            <tr class="border-b border-gray-100">
              <th class="px-6 py-3 text-left text-xs font-semibold text-gray-400 uppercase">Date</th>
              <th class="px-6 py-3 text-right text-xs font-semibold text-gray-400 uppercase">WPM</th>
              <th class="px-6 py-3 text-right text-xs font-semibold text-gray-400 uppercase">Accuracy</th>
              <th class="px-6 py-3 text-right text-xs font-semibold text-gray-400 uppercase hidden md:table-cell">Errors</th>
              <th class="px-6 py-3 text-right text-xs font-semibold text-gray-400 uppercase hidden md:table-cell">Time</th>
            </tr>
          </thead>
          <tbody>
            <tr v-for="score in scores" :key="score.id" class="border-b border-gray-50 hover:bg-gray-50/50">
              <td class="px-6 py-3 text-sm text-gray-500">{{ formatDate(score.created_at) }}</td>
              <td class="px-6 py-3 text-right"><span class="font-bold text-indigo-600 mono">{{ score.wpm }}</span></td>
              <td class="px-6 py-3 text-right text-gray-600 mono">{{ score.accuracy.toFixed(1) }}%</td>
              <td class="px-6 py-3 text-right text-gray-500 hidden md:table-cell">{{ score.error_count }}</td>
              <td class="px-6 py-3 text-right text-gray-500 hidden md:table-cell">{{ (score.duration_ms / 1000).toFixed(1) }}s</td>
            </tr>
          </tbody>
        </table>
      </div>
    </main>
  </div>
</template>

<script setup lang="ts">
import type { Score, PaginatedResponse } from '~/types'

const apiBase = useRuntimeConfig().public.apiBase
const authStore = useAuthStore()

const scores = ref<Score[]>([])
const loading = ref(true)
const bestWpm = ref(0)
const avgAccuracy = ref(0)
const userRank = ref(0)

async function fetchHistory() {
  if (!authStore.getToken()) {
    navigateTo('/login')
    return
  }

  loading.value = true
  try {
    const res = await $fetch<PaginatedResponse<Score>>(`${apiBase}/scores/history`, {
      params: { page: 1, page_size: 50 },
      headers: authStore.getAuthHeaders()
    })
    scores.value = res.items || []

    if (scores.value.length > 0) {
      bestWpm.value = Math.max(...scores.value.map(s => s.wpm))
      avgAccuracy.value = Math.round(
        scores.value.reduce((sum, s) => sum + s.accuracy, 0) / scores.value.length
      )
    }

    // Fetch user rank
    try {
      const rankRes = await $fetch<{rank: number}>(`${apiBase}/scores/leaderboard`, {
        params: { limit: 1 },
        headers: authStore.getAuthHeaders()
      })
      // This is simplified - in a real app you'd have a dedicated endpoint
    } catch {}
  } catch {
    scores.value = []
  } finally {
    loading.value = false
  }
}

function formatDate(dateStr: string): string {
  const d = new Date(dateStr)
  return d.toLocaleDateString() + ' ' + d.toLocaleTimeString().slice(0, 5)
}

onMounted(() => {
  authStore.getToken()
  fetchHistory()
})
</script>
