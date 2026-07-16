import { defineEventHandler, proxyRequest } from 'h3'

export default defineEventHandler(async (event) => {
  if (event.path.startsWith('/api/')) {
    const backendUrl = process.env.BACKEND_URL || 'http://localhost:8000'
    return await proxyRequest(event, `${backendUrl}${event.path}`)
  }
})
