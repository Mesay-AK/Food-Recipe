<script setup lang="ts">
import { RouterLink } from 'vue-router'
import SectionHeading from '@/components/shared/SectionHeading.vue'

const steps = [
  { title: 'Discover', text: 'Search, or filter by Vegan, Spicy, Under 30 minutes and more.' },
  { title: 'Cook', text: 'Scale the servings, tick off ingredients and follow the method in cook mode.' },
  { title: 'Share', text: 'Create a free account and publish your own recipes with photos.' },
]
</script>

<template>
  <section class="space-y-8" aria-labelledby="how-heading">
    <SectionHeading id="how-heading" center eyebrow="How it works" title="From craving to dinner in three steps" />
    <ol class="grid gap-5 md:grid-cols-3">
      <li v-for="(s, i) in steps" :key="s.title" class="relative space-y-2 rounded-3xl border border-border bg-card p-6 shadow-soft">
        <span class="grid size-10 place-content-center rounded-full bg-primary font-serif text-lg font-semibold text-primary-foreground">{{ i + 1 }}</span>
        <h3 class="font-serif text-xl font-semibold">{{ s.title }}</h3>
        <p class="text-muted-foreground">{{ s.text }}</p>
      </li>
    </ol>
    <p class="text-center text-sm"><RouterLink :to="{ name: 'how-it-works' }" class="font-semibold text-primary hover:underline">Read the full guide →</RouterLink></p>
  </section>
</template>
