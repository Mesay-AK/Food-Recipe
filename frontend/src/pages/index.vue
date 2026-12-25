<script setup lang="ts">
import { RouterLink } from 'vue-router'
import FeatureGrid from '@/components/landing/FeatureGrid.vue'
import FeaturedRecipes from '@/components/landing/FeaturedRecipes.vue'
import HowItWorksSteps from '@/components/landing/HowItWorksSteps.vue'
import LandingHero from '@/components/landing/LandingHero.vue'
import CallToAction from '@/components/shared/CallToAction.vue'
import Button from '@/components/ui/button/Button.vue'
import { useAsyncData } from '@/composables/useAsyncData'
import { useContainer } from '@/composables/useContainer'
import { useSession } from '@/composables/useSession'

const { recipes } = useContainer()
const { isAuthenticated } = useSession()
// Decoration, not essential: if it fails the page simply has no featured recipes.
const featured = useAsyncData(() => recipes.featured(3))
</script>

<template>
  <div class="space-y-20 md:space-y-28">
    <LandingHero :recipes="featured.data.value ?? []" :signed-in="isAuthenticated" />
    <FeaturedRecipes v-if="featured.data.value?.length" :recipes="featured.data.value" />
    <FeatureGrid />
    <HowItWorksSteps />
    <CallToAction
      title="Your next favourite dinner is one tap away"
      description="Browse for free. Create an account to save recipes, buy premium ones and share your own."
    >
      <Button as-child size="lg"><RouterLink :to="{ name: 'browse' }">Browse recipes</RouterLink></Button>
      <Button v-if="isAuthenticated" as-child size="lg" variant="secondary"><RouterLink :to="{ name: 'library' }">Your library</RouterLink></Button>
      <Button v-else as-child size="lg" variant="secondary"><RouterLink :to="{ name: 'register' }">Create a free account</RouterLink></Button>
    </CallToAction>
  </div>
</template>
