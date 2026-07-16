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

  function setAuth(tokenVal: string, userVal: User) {
    token.value = tokenVal
    user.value = userVal
    localStorage.setItem('token', tokenVal)
    localStorage.setItem('user', JSON.stringify(userVal))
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

  async function login(username: string, password: string) {
    const res = await $fetch<{ token: string; id: number; username: string; role: string }>(`${apiBase}/auth/login`, {
      method: 'POST',
      body: { username, password }
    })
    const u: User = { id: res.id, username: res.username, email: '', role: res.role as User['role'] }
    setAuth(res.token, u)
    return res
  }

  async function register(username: string, email: string, password: string) {
    const res = await $fetch<{ id: number; username: string; token: string }>(`${apiBase}/auth/register`, {
      method: 'POST',
      body: { username, email, password }
    })
    const u: User = { id: res.id, username: res.username, email, role: 'user' }
    setAuth(res.token, u)
    return res
  }

  function logout() {
    clearAuth()
    navigateTo('/')
  }

  async function fetchMe() {
    if (!getToken()) return
    try {
      const res = await $fetch<{ id: number; username: string; email: string; role: string; created_at: string }>(`${apiBase}/auth/profile`, {
        headers: getAuthHeaders()
      })
      user.value = { id: res.id, username: res.username, email: res.email, role: res.role as User['role'] }
      localStorage.setItem('user', JSON.stringify(user.value))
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
