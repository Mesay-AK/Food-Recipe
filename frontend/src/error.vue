<script setup lang="ts">
import type { NuxtError } from '#app'
import EmptyState from '@/components/shared/EmptyState.vue'
import Button from '@/components/ui/button/Button.vue'

const props = defineProps<{ error: NuxtError }>()
const notFound = computed(() => props.error.statusCode === 404)
useSeoMeta({ title: () => (notFound.value ? 'Not found' : 'Something went wrong'), robots: 'noindex' })
</script>

<template>
  <NuxtLayout>
    <EmptyState
      :title="notFound ? 'This page isn’t on the menu' : 'Something went wrong on our side'"
      :description="notFound ? 'The link may be broken, or the page may have moved.' : 'Please try again in a moment.'"
    >
      <Button @click="clearError({ redirect: paths.home })">Back to the start</Button>
    </EmptyState>
  </NuxtLayout>
</template>
