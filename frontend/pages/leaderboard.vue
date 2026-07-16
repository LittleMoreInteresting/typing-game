<template>
  <div>
    <AppHeader />
    <main class="max-w-4xl mx-auto p-4 md:p-8">
      <div class="text-center mb-8">
        <h1 class="text-3xl font-extrabold text-gray-800 mb-2">Leaderboard</h1>
        <p class="text-gray-400 text-sm">Top typists around the world</p>
      </div>

      <!-- Difficulty Filter -->
      <div class="flex items-center justify-center gap-3 mb-6 flex-wrap">
        <button
          v-for="d in difficulties"
          :key="d.value"
          class="px-5 py-2 rounded-xl text-sm font-semibold transition-all"
          :class="selectedDifficulty === d.value
            ? colors[d.value]
            : 'bg-white text-gray-600 border border-gray-200 hover:border-indigo-300 hover:text-indigo-500'"
          @click="selectedDifficulty = d.value; fetchLeaderboard()"
        >
          {{ d.label }}
        </button>
      </div>

      <!-- Leaderboard Table -->
      <div class="bg-white rounded-3xl shadow-lg shadow-gray-100 border border-gray-100 overflow-hidden">
        <div v-if="loading" class="p-12 text-center text-gray-400">Loading...</div>
        <div v-else-if="entries.length === 0" class="p-12 text-center text-gray-400">No scores yet. Be the first!</div>
        <table v-else class="w-full">
          <thead>
            <tr class="border-b border-gray-100">
              <th class="px-6 py-4 text-left text-xs font-semibold text-gray-400 uppercase tracking-wide">Rank</th>
              <th class="px-6 py-4 text-left text-xs font-semibold text-gray-400 uppercase tracking-wide">User</th>
              <th class="px-6 py-4 text-right text-xs font-semibold text-gray-400 uppercase tracking-wide">WPM</th>
              <th class="px-6 py-4 text-right text-xs font-semibold text-gray-400 uppercase tracking-wide hidden md:table-cell">Accuracy</th>
              <th class="px-6 py-4 text-right text-xs font-semibold text-gray-400 uppercase tracking-wide hidden md:table-cell">Games</th>
            </tr>
          </thead>
          <tbody>
            <tr
              v-for="entry in entries"
              :key="entry.user_id"
              class="border-b border-gray-50 hover:bg-gray-50/50 transition"
              :class="isCurrentUser(entry.user_id) ? 'bg-indigo-50/50' : ''"
            >
              <td class="px-6 py-4">
                <div class="flex items-center gap-2">
                  <span class="text-lg font-bold mono" :class="getRankClass(entry.rank)">{{ entry.rank }}</span>
                  <span v-if="entry.rank === 1" class="text-xl">🥇</span>
                  <span v-else-if="entry.rank === 2" class="text-xl">🥈</span>
                  <span v-else-if="entry.rank === 3" class="text-xl">🥉</span>
                </div>
              </td>
              <td class="px-6 py-4">
                <span class="font-semibold text-gray-700">{{ entry.username }}</span>
                <span v-if="isCurrentUser(entry.user_id)" class="ml-2 text-xs text-indigo-500 font-medium">(You)</span>
              </td>
              <td class="px-6 py-4 text-right">
                <span class="text-lg font-bold text-indigo-600 mono">{{ entry.wpm }}</span>
              </td>
              <td class="px-6 py-4 text-right hidden md:table-cell">
                <span class="text-gray-600 mono">{{ entry.accuracy.toFixed(1) }}%</span>
              </td>
              <td class="px-6 py-4 text-right hidden md:table-cell">
                <span class="text-gray-500 mono">{{ entry.score_count }}</span>
              </td>
            </tr>
          </tbody>
        </table>
      </div>
    </main>
  </div>
</template>

<script setup lang="ts">
import type { LeaderboardEntry } from '~/types'

const apiBase = useRuntimeConfig().public.apiBase
const authStore = useAuthStore()

const entries = ref<LeaderboardEntry[]>([])
const loading = ref(true)
const selectedDifficulty = ref('')

const difficulties = [
  { value: '', label: 'All' },
  { value: 'easy', label: 'Easy' },
  { value: 'medium', label: 'Medium' },
  { value: 'hard', label: 'Hard' },
]

const colors: Record<string, string> = {
  '': 'bg-indigo-500 text-white shadow-md shadow-indigo-200',
  easy: 'bg-emerald-500 text-white shadow-md shadow-emerald-200',
  medium: 'bg-amber-500 text-white shadow-md shadow-amber-200',
  hard: 'bg-rose-500 text-white shadow-md shadow-rose-200',
}

async function fetchLeaderboard() {
  loading.value = true
  try {
    const params: Record<string, string> = {}
    if (selectedDifficulty.value) params.difficulty = selectedDifficulty.value
    const res = await $fetch<{ entries: LeaderboardEntry[] }>(`${apiBase}/scores/leaderboard`, { params })
    entries.value = res?.entries || []
  } catch {
    entries.value = []
  } finally {
    loading.value = false
  }
}

function isCurrentUser(userId: number): boolean {
  return authStore.user?.id === userId
}

function getRankClass(rank: number): string {
  if (rank === 1) return 'text-amber-500'
  if (rank === 2) return 'text-gray-400'
  if (rank === 3) return 'text-orange-400'
  return 'text-gray-300'
}

onMounted(() => {
  authStore.getToken()
  fetchLeaderboard()
})
</script>
