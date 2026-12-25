import { defineVitestConfig } from '@nuxt/test-utils/config'

// Tests run inside Nuxt's own environment: real auto-imports, router and plugins, so a
// component or page is exercised the way it runs in the app. The sample-data mode is on, so
// anything that reads recipes needs no server.
export default defineVitestConfig({
  test: {
    environment: 'nuxt',
    // Everything the plain unit config (vitest.unit.config.ts) does not run.
    include: ['src/components/**/*.test.ts', 'src/content/navigation.test.ts', 'tests/**/*.test.ts'],
    hookTimeout: 120_000,
    testTimeout: 30_000,
    setupFiles: ['tests/setup.ts'],
    environmentOptions: {
      nuxt: {
        domEnvironment: 'happy-dom',
        overrides: { runtimeConfig: { public: { useMocks: 'true' } } },
      },
    },
  },
})
