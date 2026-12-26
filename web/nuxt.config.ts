// Where the Go API runs. Requests to /api on this site are passed on to it.
const apiUrl = process.env.API_URL || 'http://127.0.0.1:8000'

export default defineNuxtConfig({
  compatibilityDate: '2026-12-01',
  ssr: false,
  telemetry: false,
  // Its button covers the Work tab on a phone
  devtools: { enabled: false },
  css: ['@fontsource-variable/anek-latin/wdth.css', '~/assets/main.css'],
  routeRules: {
    '/api/**': { proxy: `${apiUrl}/api/**` },
  },
  app: {
    head: {
      title: 'Labor register',
      htmlAttrs: { lang: 'en' },
      meta: [{ name: 'viewport', content: 'width=device-width, initial-scale=1' }],
    },
  },
})
