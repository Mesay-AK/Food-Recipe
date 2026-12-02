<script setup lang="ts">
import { RouterLink } from 'vue-router'
import { ArrowRight, Zap } from 'lucide-vue-next'
import type { Discovery } from '@/domain/discovery'
import { formatMinutes } from '@/domain/recipe'
import RecipeCompactCard from './RecipeCompactCard.vue'
import RecipeHeroCard from './RecipeHeroCard.vue'

defineProps<{ discovery: Discovery }>()
defineEmits<{ pick: [filterId: string] }>()
</script>

<template>
  <section aria-label="Featured" class="grid gap-4 md:grid-cols-2 lg:grid-cols-4 lg:grid-rows-2">
    <RecipeHeroCard v-if="discovery.recipeOfTheDay" :recipe="discovery.recipeOfTheDay" class="md:col-span-2 lg:row-span-2" />

    <RecipeCompactCard v-for="r in discovery.trending" :key="r.id" :recipe="r" />

    <div v-if="discovery.quickMeals.length" class="flex flex-col rounded-3xl border border-border bg-sage-soft p-5">
      <h3 class="flex items-center gap-2 font-serif text-lg font-semibold text-sage"><Zap class="size-5" aria-hidden="true" /> Quick meals</h3>
      <ul class="mt-3 space-y-2">
        <li v-for="r in discovery.quickMeals" :key="r.id">
          <RouterLink :to="{ name: 'recipe', params: { id: r.id } }" class="flex items-baseline justify-between gap-2 rounded-xl px-2 py-1.5 text-sm hover:bg-white/60">
            <span class="font-semibold">{{ r.title }}</span>
            <span class="shrink-0 text-muted-foreground">{{ formatMinutes(r.totalMinutes) }}</span>
          </RouterLink>
        </li>
      </ul>
      <button type="button" class="mt-auto inline-flex items-center gap-1 pt-3 text-sm font-semibold text-sage cursor-pointer hover:underline" @click="$emit('pick', 'quick')">
        All quick recipes <ArrowRight class="size-4" />
      </button>
    </div>

    <div class="flex flex-col justify-between rounded-3xl bg-primary p-5 text-primary-foreground">
      <div>
        <p class="text-xs font-semibold uppercase tracking-widest text-orange-100">Seasonal collection</p>
        <h3 class="mt-1 font-serif text-2xl font-semibold leading-tight">Fasting-season favourites</h3>
        <p class="mt-2 text-sm text-orange-100">Hearty plant-based stews and platters.</p>
      </div>
      <button type="button" class="mt-4 inline-flex items-center gap-1 text-sm font-semibold cursor-pointer hover:underline" @click="$emit('pick', 'vegan')">
        Browse vegan <ArrowRight class="size-4" />
      </button>
    </div>
  </section>
</template>
