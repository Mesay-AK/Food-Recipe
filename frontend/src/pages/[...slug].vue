<script setup lang="ts">
import EmptyState from '@/components/shared/EmptyState.vue'
import Button from '@/components/ui/button/Button.vue'

useSeoMeta({ title: 'Not found', robots: 'noindex' })
// Unknown URLs are real 404s for search engines, not a 200 with a "not found" message.
if (import.meta.server) setResponseStatus(useRequestEvent()!, 404)
</script>

<template>
  <EmptyState title="This page isn’t on the menu" description="The link may be broken, or the page may have moved.">
    <Button as-child><NuxtLink :to="paths.browse">Back to recipes</NuxtLink></Button>
  </EmptyState>
</template>
