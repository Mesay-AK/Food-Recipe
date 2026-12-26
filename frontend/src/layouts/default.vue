<script setup lang="ts">
import AppFooter from '@/components/layout/AppFooter.vue'
import Alert from '@/components/ui/Alert.vue'
import AppNavbar from '@/components/layout/AppNavbar.vue'

const { active: cookMode } = useCookMode()
const notice = useNotice()
</script>

<template>
  <a href="#main" class="sr-only focus:not-sr-only focus:fixed focus:left-4 focus:top-4 focus:z-50 focus:rounded-full focus:bg-card focus:px-4 focus:py-2 focus:shadow-lift">Skip to content</a>
  <AppNavbar v-if="!cookMode" />
  <main id="main" class="mx-auto max-w-7xl px-4 py-8">
    <slot />
  </main>
  <AppFooter v-if="!cookMode" />
  <div v-if="notice.message.value" class="fixed inset-x-4 bottom-4 z-50 mx-auto max-w-md" role="alert">
    <Alert variant="error" class="shadow-lift">
      <span class="flex-1">{{ notice.message.value }}</span>
      <button type="button" class="font-semibold underline-offset-4 hover:underline cursor-pointer" @click="notice.clear">Dismiss</button>
    </Alert>
  </div>
</template>
