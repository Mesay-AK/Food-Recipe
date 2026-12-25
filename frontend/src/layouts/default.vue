<script setup lang="ts">
import AppFooter from '@/components/layout/AppFooter.vue'
import AppNavbar from '@/components/layout/AppNavbar.vue'

const { active: cookMode } = useCookMode()
</script>

<template>
  <a href="#main" class="sr-only focus:not-sr-only focus:fixed focus:left-4 focus:top-4 focus:z-50 focus:rounded-full focus:bg-card focus:px-4 focus:py-2 focus:shadow-lift">Skip to content</a>
  <AppNavbar v-if="!cookMode" />
  <main id="main" class="mx-auto max-w-7xl px-4 py-8">
    <slot />
  </main>
  <AppFooter v-if="!cookMode" />
</template>
