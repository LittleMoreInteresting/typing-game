import { defineStore } from 'pinia'
import type { User, AuthResponse } from '~/types'

export const useAuthStore = defineStore('auth', () => {
  const token = ref<string | null>(null)
  const user = ref<User | null>(null)
  const isLoggedIn = computed(() => !!token.value && !!user.value)
  const isAdmin = computed(() => user.value?.role === 'admin')

  const apiBase = useRuntimeConfig().public.apiBase

  function getToken() {
    if (!token.value) {
      token.value = localStorage.getItem('token')
      const userStr = localStorage.getItem('user')
      if (userStr) {
        user.value = JSON.parse(userStr)
      }
    }
    return token.value
  }

  function setAuth(auth: AuthResponse) {
    token.value = auth.token
    user.value = auth.user
    localStorage.setItem('token', auth.token)
    localStorage.setItem('user', JSON.stringify(auth.user))
  }

  function clearAuth() {
    token.value = null
    user.value = null
    localStorage.removeItem('token')
    localStorage.removeItem('user')
  }

  function getAuthHeaders() {
    const t = getToken()
    return t ? { Authorization: `Bearer ${t}` } : {}
  }

  async function login(email: string, password: string) {
    const res = await $fetch<AuthResponse>(`${apiBase}/auth/login`, {
      method: 'POST',
      body: { email, password }
    })
    setAuth(res)
    return res
  }

  async function register(username: string, email: string, password: string) {
    const res = await $fetch<AuthResponse>(`${apiBase}/auth/register`, {
      method: 'POST',
      body: { username, email, password }
    })
    setAuth(res)
    return res
  }

  function logout() {
    clearAuth()
    navigateTo('/')
  }

  async function fetchMe() {
    if (!getToken()) return
    try {
      const res = await $fetch<User>(`${apiBase}/auth/me`, {
        headers: getAuthHeaders()
      })
      user.value = res
      localStorage.setItem('user', JSON.stringify(res))
    } catch {
      clearAuth()
    }
  }

  return {
    token, user, isLoggedIn, isAdmin,
    getToken, setAuth, clearAuth, getAuthHeaders,
    login, register, logout, fetchMe
  }
})
