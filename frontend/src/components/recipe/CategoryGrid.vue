<script setup lang="ts">
import type { Category } from '@/domain/catalogue'

defineProps<{ categories: readonly Category[] }>()
</script>

<template>
  <ul class="grid grid-cols-2 gap-3 sm:grid-cols-3 lg:grid-cols-5">
    <li v-for="c in categories" :key="c.id">
      <NuxtLink
        :to="paths.category(c.slug)"
        class="flex h-full flex-col justify-between gap-1 rounded-2xl border border-border bg-card p-4 shadow-soft transition hover:-translate-y-0.5 hover:border-primary hover:shadow-lift"
      >
        <span class="font-semibold leading-snug">{{ c.name }}</span>
        <span class="text-xs text-muted-foreground">{{ c.recipeCount }} {{ c.recipeCount === 1 ? 'recipe' : 'recipes' }}</span>
      </NuxtLink>
    </li>
  </ul>
</template>
