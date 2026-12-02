<script setup lang="ts">
import { RouterView } from 'vue-router'
import { provideClient } from '@urql/vue'
import AppFooter from '@/components/layout/AppFooter.vue'
import AppNavbar from '@/components/layout/AppNavbar.vue'
import { useContainer } from '@/composables/useContainer'
import { useCookMode } from '@/composables/useCookMode'

// Makes the urql client available to anything that wants @urql/vue's own composables.
provideClient(useContainer().graphql)
const { active: cookMode } = useCookMode()
</script>

<template>
  <a href="#main" class="sr-only focus:not-sr-only focus:fixed focus:left-4 focus:top-4 focus:z-50 focus:rounded-full focus:bg-card focus:px-4 focus:py-2 focus:shadow-lift">Skip to content</a>
  <AppNavbar v-if="!cookMode" />
  <main id="main" class="mx-auto max-w-7xl px-4 py-8">
    <RouterView />
  </main>
  <AppFooter v-if="!cookMode" />
</template>
