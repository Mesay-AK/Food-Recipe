<script setup lang="ts">
import type { Component } from 'vue'

defineProps<{ icon: Component; title: string; description: string }>()
</script>

<template>
  <article class="space-y-3 rounded-3xl border border-border bg-card p-6 shadow-soft">
    <span class="grid size-11 place-content-center rounded-2xl bg-sage-soft text-sage"><component :is="icon" class="size-5" aria-hidden="true" /></span>
    <h3 class="font-serif text-xl font-semibold">{{ title }}</h3>
    <p class="text-muted-foreground">{{ description }}</p>
  </article>
</template>
