import tailwindcss from '@tailwindcss/vite'

// Nuxt renders the public pages (landing, recipes, creators...) on the server so they can be
// indexed and shared; pages that belong to a signed-in user render in the browser only.
export default defineNuxtConfig({
  compatibilityDate: '2025-07-15',
  srcDir: 'src',
  devtools: { enabled: false },
  telemetry: false,

  css: ['~/assets/css/main.css'],
  vite: { plugins: [tailwindcss()] },

  // Components are imported explicitly, so there is exactly one way to find where one comes from.
  components: { dirs: [] },

  typescript: { strict: true },

  app: {
    head: {
      htmlAttrs: { lang: 'en' },
      meta: [
        { name: 'viewport', content: 'width=device-width, initial-scale=1' },
        { name: 'theme-color', content: '#FAF9F6' },
        { name: 'description', content: 'Beautiful Plate: discover, cook and share recipes.' },
      ],
      link: [{ rel: 'icon', type: 'image/svg+xml', href: '/favicon.svg' }],
    },
  },

  runtimeConfig: {
    // Server only. Where the server reaches Hasura (SSR queries and the /v1/graphql proxy).
    // Override at run time with NUXT_HASURA_URL (in compose: http://hasura:8080).
    hasuraUrl: 'http://localhost:8080',
    public: {
      // "true" serves built-in sample recipes instead of calling Hasura (NUXT_PUBLIC_USE_MOCKS).
      useMocks: 'false',
      // Shown on the About page (NUXT_PUBLIC_CONTACT_EMAIL).
      contactEmail: '',
    },
  },

  // Pages that belong to the signed-in user are rendered in the browser: the server never has
  // the user's session (the refresh token is an HttpOnly cookie that the browser sends to Hasura).
  routeRules: {
    '/library': { ssr: false },
    '/submit': { ssr: false },
    '/login': { ssr: false },
    '/register': { ssr: false },
    '/forgot-password': { ssr: false },
    '/reset-password': { ssr: false },
    '/payment/**': { ssr: false },
    '/recipes/*/manage': { ssr: false },
    '/recipes/*/edit': { ssr: false },
    '/**': {
      headers: {
        // Nuxt's server-rendered pages carry a small inline bootstrap script, so scripts need
        // 'unsafe-inline' until a nonce-based policy (nuxt-security) is added.
        'Content-Security-Policy':
          "default-src 'self'; img-src 'self' data: https://res.cloudinary.com; style-src 'self' 'unsafe-inline'; script-src 'self' 'unsafe-inline'; font-src 'self'; connect-src 'self'; object-src 'none'; base-uri 'self'; form-action 'self'; frame-ancestors 'none'",
        'X-Content-Type-Options': 'nosniff',
        'Referrer-Policy': 'strict-origin-when-cross-origin',
        'X-Frame-Options': 'DENY',
        'Permissions-Policy': 'camera=(), microphone=(), geolocation=(), screen-wake-lock=(self)',
      },
    },
  },
})
