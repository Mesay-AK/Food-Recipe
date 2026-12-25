<script setup lang="ts">
import CategoryGrid from '@/components/recipe/CategoryGrid.vue'
import SectionHeading from '@/components/shared/SectionHeading.vue'
import type { Category } from '@/domain/catalogue'

defineProps<{ categories: readonly Category[] }>()
</script>

<template>
  <section class="space-y-8" aria-labelledby="categories-heading">
    <div class="flex flex-wrap items-end justify-between gap-3">
      <SectionHeading id="categories-heading" eyebrow="Browse by category" title="What are you in the mood for?" />
      <NuxtLink :to="paths.browse" class="text-sm font-semibold text-primary hover:underline">All recipes →</NuxtLink>
    </div>
    <CategoryGrid :categories="categories" />
  </section>
</template>
