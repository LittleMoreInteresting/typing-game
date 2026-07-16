<template>
  <div>
    <AppHeader />
    <main class="flex items-center justify-center min-h-[calc(100vh-4rem)] p-4">
      <div class="w-full max-w-md">
        <div class="text-center mb-8">
          <h1 class="text-3xl font-extrabold text-gray-800 mb-2">Welcome Back</h1>
          <p class="text-gray-400 text-sm">Sign in to track your progress</p>
        </div>

        <div class="bg-white rounded-3xl shadow-lg shadow-gray-100 border border-gray-100 p-8">
          <form @submit.prevent="handleLogin">
            <div class="mb-5">
              <label class="block text-sm font-semibold text-gray-600 mb-2">Username</label>
              <el-input v-model="username" placeholder="Enter your username" size="large" />
            </div>
            </div>
            <div class="mb-6">
              <label class="block text-sm font-semibold text-gray-600 mb-2">Password</label>
              <el-input v-model="password" type="password" placeholder="Enter your password" size="large" show-password />
            </div>
            <p v-if="error" class="text-red-500 text-sm mb-4">{{ error }}</p>
            <el-button type="primary" size="large" class="w-full" :loading="loading" native-type="submit">
              Sign In
            </el-button>
          </form>

          <div class="mt-6 text-center">
            <p class="text-sm text-gray-400">Don't have an account?
              <NuxtLink to="/register" class="text-indigo-500 font-semibold hover:text-indigo-600">Sign Up</NuxtLink>
            </p>
          </div>
        </div>
      </div>
    </main>
  </div>
</template>

<script setup lang="ts">
const authStore = useAuthStore()

const username = ref('')
const password = ref('')
const error = ref('')
const loading = ref(false)

async function handleLogin() {
  error.value = ''
  loading.value = true
  try {
    await authStore.login(username.value, password.value)
    navigateTo('/')
  } catch (e: any) {
    error.value = e?.data?.error || e?.data?.message || 'Login failed. Please check your credentials.'
  } finally {
    loading.value = false
  }
}
</script>
