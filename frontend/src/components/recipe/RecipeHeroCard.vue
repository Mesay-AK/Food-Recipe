<script setup lang="ts">
import { RouterLink } from 'vue-router'
import Badge from '@/components/ui/Badge.vue'
import type { RecipeSummary } from '@/domain/recipe'
import BookmarkButton from './BookmarkButton.vue'
import RecipeMetaRow from './RecipeMetaRow.vue'

defineProps<{ recipe: RecipeSummary }>()
</script>

<template>
  <article class="group relative isolate flex min-h-[26rem] overflow-hidden rounded-3xl bg-foreground shadow-lift">
    <img :src="recipe.imageUrl" :alt="`Photo of ${recipe.title}`" class="absolute inset-0 -z-10 size-full object-cover transition duration-700 group-hover:scale-105" />
    <div class="absolute inset-0 -z-10 bg-gradient-to-t from-stone-950/85 via-stone-950/30 to-transparent" />
    <div class="absolute right-4 top-4 z-10"><BookmarkButton :recipe-id="recipe.id" :title="recipe.title" /></div>
    <div class="mt-auto w-full space-y-3 p-6 text-white md:p-8">
      <Badge variant="primary">Recipe of the day</Badge>
      <h2 class="font-serif text-3xl font-semibold leading-tight md:text-4xl">
        <RouterLink :to="{ name: 'recipe', params: { id: recipe.id } }" class="after:absolute after:inset-0 after:content-['']">
          {{ recipe.title }}
        </RouterLink>
      </h2>
      <p class="line-clamp-2 max-w-xl text-stone-200">{{ recipe.description }}</p>
      <RecipeMetaRow :recipe="recipe" class="!text-stone-200 [&_svg]:text-stone-200" />
    </div>
  </article>
</template>
