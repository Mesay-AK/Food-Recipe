<script setup lang="ts">
import CategorySection from '@/components/landing/CategorySection.vue'
import FeatureGrid from '@/components/landing/FeatureGrid.vue'
import FeaturedRecipes from '@/components/landing/FeaturedRecipes.vue'
import HowItWorksSteps from '@/components/landing/HowItWorksSteps.vue'
import LandingHero from '@/components/landing/LandingHero.vue'
import CallToAction from '@/components/shared/CallToAction.vue'
import Button from '@/components/ui/button/Button.vue'

useSeoMeta({
  description: 'Discover tried-and-tested recipes from home cooks, cook them step by step, and share your own.',
  ogTitle: 'Beautiful Plate: recipes worth cooking',
})

const { recipes } = useContainer()
const { isAuthenticated } = useSession()
// Decoration, not essential: if it fails the page simply has no featured recipes. Rendered on the server.
const featured = useQueryState('landing-featured', () => recipes.featured(3))
const categories = useQueryState('landing-categories', () => recipes.categories())
</script>

<template>
  <div class="space-y-20 md:space-y-28">
    <LandingHero :recipes="featured.data.value ?? []" :signed-in="isAuthenticated" />
    <CategorySection v-if="categories.data.value?.length" :categories="categories.data.value" />
    <FeaturedRecipes v-if="featured.data.value?.length" :recipes="featured.data.value" />
    <FeatureGrid />
    <HowItWorksSteps />
    <CallToAction
      title="Your next favourite dinner is one tap away"
      description="Browse for free. Create an account to save recipes, buy premium ones and share your own."
    >
      <Button as-child size="lg"><NuxtLink :to="paths.browse">Browse recipes</NuxtLink></Button>
      <Button v-if="isAuthenticated" as-child size="lg" variant="secondary"><NuxtLink :to="paths.library">Your library</NuxtLink></Button>
      <Button v-else as-child size="lg" variant="secondary"><NuxtLink :to="paths.register">Create a free account</NuxtLink></Button>
    </CallToAction>
  </div>
</template>
