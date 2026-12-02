<script setup lang="ts">
import PageHeader from './PageHeader.vue'

defineProps<{ title: string; description?: string }>()
</script>

<template>
  <div class="mx-auto max-w-3xl space-y-8">
    <PageHeader :title="title" :description="description" />
    <!-- Long-form text: consistent spacing for headings, paragraphs and lists. -->
    <div
      class="space-y-4 leading-relaxed text-foreground/90 [&_a]:font-semibold [&_a]:text-primary [&_a]:underline-offset-4 hover:[&_a]:underline [&_h2]:mt-10 [&_h2]:font-serif [&_h2]:text-2xl [&_h2]:font-semibold [&_li]:ml-5 [&_li]:list-disc [&_li]:pl-1 [&_ul]:space-y-1.5"
    >
      <slot />
    </div>
  </div>
</template>
