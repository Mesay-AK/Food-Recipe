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
    // Set NUXT_TRUST_PROXY=true only behind a reverse proxy that overwrites X-Forwarded-For with the real
    // client address; otherwise clients could pick their own address and dodge the rate limits.
    trustProxy: false,
    // Lets the browser run schema introspection through the proxy (NUXT_ALLOW_INTROSPECTION). Dev tools only.
    allowIntrospection: false,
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
    // Security headers are not here: see src/server/middleware/security-headers.ts.
  },
})
