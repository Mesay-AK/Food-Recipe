import { fileURLToPath, URL } from 'node:url'
import { defineConfig, loadEnv } from 'vite'
import vue from '@vitejs/plugin-vue'
import tailwindcss from '@tailwindcss/vite'

// In development the browser talks only to the Vite server; these proxies forward to the
// services started by `docker compose up` (see ../docker-compose.yml). In production the
// nginx in this image does the same job (see nginx.conf), so the app is always
// same-origin: no CORS, and the refresh-token cookie works.
export default defineConfig(({ mode }) => {
  const env = loadEnv(mode, process.cwd(), '')
  const hasura = env.DEV_HASURA_URL || 'http://localhost:8080'
  const api = env.DEV_API_URL || 'http://localhost:8081'

  return {
    plugins: [vue(), tailwindcss()],
    resolve: { alias: { '@': fileURLToPath(new URL('./src', import.meta.url)) } },
    server: {
      port: 5173,
      proxy: {
        // Hasura's GraphQL endpoint, plus the /graphql and /query aliases.
        '/v1/graphql': { target: hasura, changeOrigin: true, ws: true },
        '/graphql': { target: hasura, changeOrigin: true, rewrite: () => '/v1/graphql' },
        '/query': { target: hasura, changeOrigin: true, rewrite: () => '/v1/graphql' },
        // The Go REST API (auth, uploads, payments).
        '/api': { target: api, changeOrigin: true },
      },
    },
    test: {
      environment: 'happy-dom',
      // localStorage/sessionStorage need a real origin in happy-dom.
      environmentOptions: { happyDOM: { url: 'http://localhost:3000' } },
      include: ['src/**/*.test.ts'],
      setupFiles: ['src/test/setup.ts'],
    },
  }
})
