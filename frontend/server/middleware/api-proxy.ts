import { defineEventHandler, proxyRequest } from 'h3'

const backendUrl = process.env.BACKEND_URL

// Fail fast in production: silently proxying to a container's own localhost
// is a nightmare to diagnose. Local dev keeps the convenient default.
if (!backendUrl && process.env.NODE_ENV === 'production') {
  throw new Error('BACKEND_URL env var is required in production')
}

const target = backendUrl || 'http://localhost:8000'

export default defineEventHandler(async (event) => {
  if (event.path.startsWith('/api/')) {
    return await proxyRequest(event, `${target}${event.path}`)
  }
})
