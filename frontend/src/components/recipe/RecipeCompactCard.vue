<script setup lang="ts">
import { RouterLink } from 'vue-router'
import { formatMinutes, type RecipeSummary } from '@/domain/recipe'
import BookmarkButton from './BookmarkButton.vue'
import StarRating from './StarRating.vue'

defineProps<{ recipe: RecipeSummary }>()
</script>

<template>
  <article class="group relative isolate flex min-h-52 overflow-hidden rounded-3xl bg-foreground shadow-soft transition hover:shadow-lift">
    <img :src="recipe.imageUrl" :alt="`Photo of ${recipe.title}`" loading="lazy" class="absolute inset-0 -z-10 size-full object-cover transition duration-500 group-hover:scale-105" />
    <div class="absolute inset-0 -z-10 bg-gradient-to-t from-stone-950/80 to-transparent" />
    <div class="absolute right-3 top-3 z-10"><BookmarkButton :recipe-id="recipe.id" :title="recipe.title" /></div>
    <div class="mt-auto space-y-1 p-4 text-white">
      <h3 class="font-serif text-lg font-semibold leading-snug">
        <RouterLink :to="{ name: 'recipe', params: { id: recipe.id } }" class="after:absolute after:inset-0 after:content-['']">
          {{ recipe.title }}
        </RouterLink>
      </h3>
      <p class="flex items-center gap-3 text-xs text-stone-200">
        <span>{{ formatMinutes(recipe.totalMinutes) }}</span>
        <StarRating :rating="recipe.rating" />
      </p>
    </div>
  </article>
</template>
