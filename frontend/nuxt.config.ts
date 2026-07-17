export default defineNuxtConfig({
  devtools: { enabled: true },
  modules: [
    '@element-plus/nuxt',
    '@pinia/nuxt',
    '@nuxtjs/tailwindcss',
  ],
  app: {
    head: {
      title: 'TypeMaster - English Typing Game',
      meta: [
        { name: 'viewport', content: 'width=device-width, initial-scale=1' },
        { name: 'description', content: 'Sharpen your typing skills - one keystroke at a time' }
      ],
      link: [
        { rel: 'preconnect', href: 'https://fonts.googleapis.com' },
        { rel: 'stylesheet', href: 'https://fonts.googleapis.com/css2?family=JetBrains+Mono:wght@400;500;700&family=Inter:wght@400;500;600;700;800&display=swap' }
      ]
    }
  },
  runtimeConfig: {
    public: {
      apiBase: process.env.NUXT_PUBLIC_API_BASE || '/api/v1'
    }
  },
  nitro: {
    // API proxying handled by server/middleware/api-proxy.ts at runtime
    // (routeRules proxy is evaluated at build time, doesn't read runtime env)
  },
  elementPlus: {
    importStyle: 'css'
  },
  tailwindcss: {
    // main.css holds the @tailwind directives + global styles; letting the
    // module own it avoids loading the sheet twice.
    cssPath: '~/assets/css/main.css'
  }
})
