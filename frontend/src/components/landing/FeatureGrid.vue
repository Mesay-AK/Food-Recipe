<script setup lang="ts">
import { ChefHat, ListChecks, Lock, Scaling, Smartphone, Camera } from 'lucide-vue-next'
import FeatureCard from '@/components/shared/FeatureCard.vue'
import SectionHeading from '@/components/shared/SectionHeading.vue'

const features = [
  { icon: ChefHat, title: 'Cook mode', description: 'Bigger text, one highlighted step at a time, and ingredients you can tick off as you go.' },
  { icon: Smartphone, title: 'Screen stays awake', description: 'On supported phones and tablets the screen will not dim while your hands are covered in flour.' },
  { icon: Scaling, title: 'Scale any recipe', description: 'Cooking for two or for twelve? Switch between 0.5×, 1×, 2× and 3× and every quantity updates.' },
  { icon: ListChecks, title: 'Shopping list', description: 'Add a recipe’s ingredients to your list in one tap and check them off at the market.' },
  { icon: Camera, title: 'Photo-first sharing', description: 'Publish a recipe with up to 10 photos and choose the cover that makes people hungry.' },
  { icon: Lock, title: 'Premium recipes', description: 'Creators can offer premium recipes. You pay in birr through Chapa, and the recipe unlocks once the payment is confirmed.' },
]
</script>

<template>
  <section class="space-y-8" aria-labelledby="features-heading">
    <SectionHeading id="features-heading" center eyebrow="Made for real kitchens" title="Everything you need between the market and the table" />
    <div class="grid gap-5 sm:grid-cols-2 lg:grid-cols-3">
      <FeatureCard v-for="f in features" :key="f.title" v-bind="f" />
    </div>
  </section>
</template>
