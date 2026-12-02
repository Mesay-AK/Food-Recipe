<script setup lang="ts">
import type { RecipeSummary } from '@/domain/recipe'
import RecipeCard from './RecipeCard.vue'
import RecipeCardSkeleton from './RecipeCardSkeleton.vue'

defineProps<{ recipes: readonly RecipeSummary[] | undefined; loading?: boolean }>()
</script>

<template>
  <div class="grid gap-6 sm:grid-cols-2 lg:grid-cols-3">
    <template v-if="loading && !recipes"><RecipeCardSkeleton v-for="n in 6" :key="n" /></template>
    <template v-else>
      <div v-for="r in recipes" :key="r.id" class="contents">
        <slot :recipe="r"><RecipeCard :recipe="r" /></slot>
      </div>
    </template>
  </div>
</template>
