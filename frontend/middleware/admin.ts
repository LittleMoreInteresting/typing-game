// Route guard for admin pages. This is a UX guard only — authorization is
// always enforced by the backend (requireAdmin checks the JWT role claim).
export default defineNuxtRouteMiddleware(() => {
  // Auth state lives in localStorage, unavailable during SSR.
  if (import.meta.server) return

  const authStore = useAuthStore()
  authStore.getToken() // hydrate from localStorage on first client navigation
  if (!authStore.isLoggedIn || !authStore.isAdmin) {
    return navigateTo('/')
  }
})
