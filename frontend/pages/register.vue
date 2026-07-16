<template>
  <div>
    <AppHeader />
    <main class="flex items-center justify-center min-h-[calc(100vh-4rem)] p-4">
      <div class="w-full max-w-md">
        <div class="text-center mb-8">
          <h1 class="text-3xl font-extrabold text-gray-800 mb-2">Create Account</h1>
          <p class="text-gray-400 text-sm">Join TypeMaster and start practicing</p>
        </div>

        <div class="bg-white rounded-3xl shadow-lg shadow-gray-100 border border-gray-100 p-8">
          <form @submit.prevent="handleRegister">
            <div class="mb-5">
              <label class="block text-sm font-semibold text-gray-600 mb-2">Username</label>
              <el-input v-model="username" placeholder="Choose a username" size="large" />
            </div>
            <div class="mb-5">
              <label class="block text-sm font-semibold text-gray-600 mb-2">Email</label>
              <el-input v-model="email" type="email" placeholder="you@example.com" size="large" />
            </div>
            <div class="mb-6">
              <label class="block text-sm font-semibold text-gray-600 mb-2">Password</label>
              <el-input v-model="password" type="password" placeholder="At least 6 characters" size="large" show-password />
            </div>
            <p v-if="error" class="text-red-500 text-sm mb-4">{{ error }}</p>
            <el-button type="primary" size="large" class="w-full" :loading="loading" native-type="submit">
              Create Account
            </el-button>
          </form>

          <div class="mt-6 text-center">
            <p class="text-sm text-gray-400">Already have an account?
              <NuxtLink to="/login" class="text-indigo-500 font-semibold hover:text-indigo-600">Sign In</NuxtLink>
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
const email = ref('')
const password = ref('')
const error = ref('')
const loading = ref(false)

async function handleRegister() {
  error.value = ''
  if (password.value.length < 6) {
    error.value = 'Password must be at least 6 characters'
    return
  }
  loading.value = true
  try {
    await authStore.register(username.value, email.value, password.value)
    navigateTo('/')
  } catch (e: any) {
    error.value = e?.data?.error || 'Registration failed. Please try again.'
  } finally {
    loading.value = false
  }
}
</script>
