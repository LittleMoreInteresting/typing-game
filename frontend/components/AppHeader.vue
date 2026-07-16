<template>
  <header class="bg-white/80 backdrop-blur-sm border-b border-gray-100 sticky top-0 z-40">
    <div class="max-w-6xl mx-auto px-4 h-16 flex items-center justify-between">
      <NuxtLink to="/" class="flex items-center gap-2">
        <div class="w-9 h-9 bg-gradient-to-br from-indigo-500 to-purple-600 rounded-xl flex items-center justify-center shadow-md shadow-indigo-200">
          <svg class="w-5 h-5 text-white" fill="none" stroke="currentColor" viewBox="0 0 24 24" stroke-width="2.5">
            <path stroke-linecap="round" stroke-linejoin="round" d="M3.75 6.75h16.5M3.75 12h16.5m-16.5 5.25H12"/>
          </svg>
        </div>
        <span class="text-xl font-extrabold bg-gradient-to-r from-indigo-600 to-purple-600 bg-clip-text text-transparent">TypeMaster</span>
      </NuxtLink>

      <nav class="flex items-center gap-1">
        <NuxtLink to="/" class="px-3 py-2 rounded-lg text-sm font-medium text-gray-600 hover:bg-gray-50 hover:text-indigo-600 transition">
          Practice
        </NuxtLink>
        <NuxtLink to="/daily" class="px-3 py-2 rounded-lg text-sm font-medium text-gray-600 hover:bg-gray-50 hover:text-indigo-600 transition">
          Daily
        </NuxtLink>
        <NuxtLink to="/leaderboard" class="px-3 py-2 rounded-lg text-sm font-medium text-gray-600 hover:bg-gray-50 hover:text-indigo-600 transition">
          Leaderboard
        </NuxtLink>
        <template v-if="authStore.isLoggedIn">
          <NuxtLink to="/profile" class="px-3 py-2 rounded-lg text-sm font-medium text-gray-600 hover:bg-gray-50 hover:text-indigo-600 transition">
            Profile
          </NuxtLink>
          <template v-if="authStore.isAdmin">
            <NuxtLink to="/admin/texts" class="px-3 py-2 rounded-lg text-sm font-medium text-gray-600 hover:bg-gray-50 hover:text-indigo-600 transition">
              Admin
            </NuxtLink>
          </template>
          <el-dropdown @command="handleCommand">
            <span class="px-3 py-2 rounded-lg text-sm font-medium text-indigo-600 hover:bg-indigo-50 cursor-pointer">
              {{ authStore.user?.username }}
            </span>
            <template #dropdown>
              <el-dropdown-menu>
                <el-dropdown-item command="profile">Profile</el-dropdown-item>
                <el-dropdown-item command="logout" divided>Logout</el-dropdown-item>
              </el-dropdown-menu>
            </template>
          </el-dropdown>
        </template>
        <template v-else>
          <NuxtLink to="/login" class="px-4 py-2 rounded-lg text-sm font-semibold text-indigo-500 hover:bg-indigo-50 transition">
            Login
          </NuxtLink>
          <NuxtLink to="/register" class="px-4 py-2 rounded-lg text-sm font-semibold bg-indigo-500 text-white hover:bg-indigo-600 transition shadow-sm shadow-indigo-200">
            Sign Up
          </NuxtLink>
        </template>
      </nav>
    </div>
  </header>
</template>

<script setup lang="ts">
const authStore = useAuthStore()

onMounted(() => {
  authStore.getToken()
})

function handleCommand(command: string) {
  if (command === 'logout') {
    authStore.logout()
  } else if (command === 'profile') {
    navigateTo('/profile')
  }
}
</script>
