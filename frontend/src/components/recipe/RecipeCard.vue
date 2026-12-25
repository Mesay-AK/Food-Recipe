<script setup lang="ts">
import Badge from '@/components/ui/Badge.vue'
import PriceBadge from '@/components/shared/PriceBadge.vue'
import type { RecipeSummary } from '@/domain/recipe'
import BookmarkButton from './BookmarkButton.vue'
import RecipeMetaRow from './RecipeMetaRow.vue'

defineProps<{ recipe: RecipeSummary }>()
</script>

<template>
  <article
    class="group relative flex flex-col overflow-hidden rounded-2xl border border-border bg-card shadow-soft transition duration-300 hover:-translate-y-1 hover:shadow-lift"
  >
    <div class="relative aspect-[4/3] overflow-hidden bg-muted">
      <img
        :src="recipe.imageUrl"
        :alt="`Photo of ${recipe.title}`"
        loading="lazy"
        class="size-full object-cover transition duration-500 group-hover:scale-105"
      />
      <div class="absolute left-3 top-3 flex gap-1.5">
        <PriceBadge :price="recipe.price" />
        <Badge v-if="recipe.tags.includes('vegan')" variant="sage">Vegan</Badge>
      </div>
      <!-- Sits above the stretched link below, so it is a separate, focusable control. -->
      <div class="absolute right-3 top-3 z-10"><BookmarkButton :recipe-id="recipe.id" :title="recipe.title" /></div>
    </div>
    <div class="flex flex-1 flex-col gap-2 p-4">
      <h3 class="text-lg font-semibold leading-snug">
        <NuxtLink :to="paths.recipe(recipe.id)" class="after:absolute after:inset-0 after:content-['']">
          {{ recipe.title }}
        </NuxtLink>
      </h3>
      <p class="text-xs text-muted-foreground">
        by
        <!-- Above the stretched recipe link so it stays clickable. -->
        <NuxtLink :to="paths.creator(recipe.ownerId)" class="relative z-10 font-semibold text-foreground hover:underline">{{ recipe.authorName }}</NuxtLink>
        <template v-if="recipe.category">
          ·
          <NuxtLink :to="paths.category(recipe.category.slug)" class="relative z-10 hover:underline">{{ recipe.category.name }}</NuxtLink>
        </template>
      </p>
      <p class="line-clamp-2 text-sm text-muted-foreground">{{ recipe.description }}</p>
      <RecipeMetaRow :recipe="recipe" class="mt-auto pt-2" />
    </div>
  </article>
</template>
