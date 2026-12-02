<script setup lang="ts">
import { RouterLink } from 'vue-router'
import RecipeGrid from '@/components/recipe/RecipeGrid.vue'
import SectionHeading from '@/components/shared/SectionHeading.vue'
import type { RecipeSummary } from '@/domain/recipe'

defineProps<{ recipes: readonly RecipeSummary[] }>()
</script>

<template>
  <section class="space-y-8" aria-labelledby="featured-heading">
    <div class="flex flex-wrap items-end justify-between gap-3">
      <SectionHeading id="featured-heading" eyebrow="Popular right now" title="Cooks are loving these" />
      <RouterLink :to="{ name: 'browse' }" class="text-sm font-semibold text-primary hover:underline">See all recipes →</RouterLink>
    </div>
    <RecipeGrid :recipes="recipes" />
  </section>
</template>
