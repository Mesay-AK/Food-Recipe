<script setup lang="ts">
import CallToAction from '@/components/shared/CallToAction.vue'
import PageHeader from '@/components/shared/PageHeader.vue'
import SectionHeading from '@/components/shared/SectionHeading.vue'
import Button from '@/components/ui/button/Button.vue'

const guides = [
  {
    title: 'If you love to cook',
    steps: [
      'Browse, search by name, or use the filter pills (Vegan, Spicy, Under 30 mins…).',
      'Open a recipe and pick 0.5×, 1×, 2× or 3× to scale every ingredient.',
      'Tap “Start cooking” for cook mode: larger text, one active step, and a screen that stays awake.',
      'Bookmark recipes to find them in your library, and add ingredients to your shopping list.',
    ],
  },
  {
    title: 'If you want a premium recipe',
    steps: [
      'Premium recipes show a price in birr (ETB). Photos and the description are free to view.',
      'Sign in, choose “Buy”, and pay on Chapa’s secure page.',
      'You are brought back here, where we confirm the payment with Chapa and check the amount.',
      'The ingredients and method unlock and the recipe is added to “Purchased” in your library.',
    ],
  },
  {
    title: 'If you want to share your recipes',
    steps: [
      'Create a free account and choose “Share a recipe”.',
      'Add a title, a description and up to 10 photos (JPEG, PNG or WebP, up to 5 MB each).',
      'Pick the cover photo. You can change it, or remove photos, any time from your library.',
      'Your recipe is published immediately and appears when people browse.',
    ],
  },
]

useSeoMeta({ title: 'How it works', description: 'How to cook, buy premium recipes and share your own on Beautiful Plate.' })
</script>

<template>
  <div class="space-y-12">
    <PageHeader title="How Beautiful Plate works" description="Whether you are here to cook, to buy or to share." />
    <section v-for="g in guides" :key="g.title" class="space-y-4">
      <SectionHeading :title="g.title" />
      <ol class="grid gap-3 md:grid-cols-2">
        <li v-for="(step, i) in g.steps" :key="step" class="flex gap-4 rounded-2xl border border-border bg-card p-4 shadow-soft">
          <span class="grid size-8 shrink-0 place-content-center rounded-full bg-primary text-sm font-bold text-primary-foreground">{{ i + 1 }}</span>
          <span class="leading-relaxed">{{ step }}</span>
        </li>
      </ol>
    </section>
    <CallToAction title="Ready to start?" description="Questions? The FAQ has answers to the common ones.">
      <Button as-child size="lg"><NuxtLink :to="paths.browse">Browse recipes</NuxtLink></Button>
      <Button as-child size="lg" variant="secondary"><NuxtLink :to="paths.faq">Read the FAQ</NuxtLink></Button>
    </CallToAction>
  </div>
</template>
