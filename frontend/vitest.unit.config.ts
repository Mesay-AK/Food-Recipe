import { fileURLToPath } from 'node:url'
import { defineConfig } from 'vitest/config'

// Pure logic: domain rules, application services, the GraphQL gateways. No Nuxt, so it starts
// instantly. (Everything that needs components, pages, the router or auto-imports is in
// vitest.config.ts, which runs inside Nuxt.)
const src = fileURLToPath(new URL('./src', import.meta.url))

export default defineConfig({
  resolve: { alias: { '@': src, '~': src } },
  test: {
    environment: 'happy-dom',
    environmentOptions: { happyDOM: { url: 'http://localhost:3000' } },
    setupFiles: ['tests/setup.ts'],
    include: ['src/domain/**/*.test.ts', 'src/application/**/*.test.ts', 'src/infrastructure/**/*.test.ts', 'src/content/faq.test.ts', 'src/server/**/*.test.ts'],
  },
})
