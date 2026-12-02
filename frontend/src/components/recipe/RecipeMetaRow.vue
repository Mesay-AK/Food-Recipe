<script setup lang="ts">
import { Clock, Flame, Users } from 'lucide-vue-next'
import { formatMinutes, type RecipeSummary } from '@/domain/recipe'
import StarRating from './StarRating.vue'

defineProps<{ recipe: RecipeSummary }>()
</script>

<template>
  <ul class="flex flex-wrap items-center gap-x-4 gap-y-1 text-sm text-muted-foreground">
    <li class="inline-flex items-center gap-1.5"><Clock class="size-4" aria-hidden="true" />{{ formatMinutes(recipe.totalMinutes) }}</li>
    <li class="inline-flex items-center gap-1.5"><Users class="size-4" aria-hidden="true" />{{ recipe.servings }} servings</li>
    <li v-if="recipe.calories !== null" class="inline-flex items-center gap-1.5">
      <Flame class="size-4" aria-hidden="true" />{{ recipe.calories }} kcal
    </li>
    <li class="capitalize">{{ recipe.difficulty }}</li>
    <li><StarRating :rating="recipe.rating" :count="recipe.ratingCount" /></li>
  </ul>
</template>
