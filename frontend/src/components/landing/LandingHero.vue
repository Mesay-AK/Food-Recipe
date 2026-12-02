<script setup lang="ts">
import { computed } from 'vue'
import { RouterLink } from 'vue-router'
import Badge from '@/components/ui/Badge.vue'
import Button from '@/components/ui/button/Button.vue'
import type { RecipeSummary } from '@/domain/recipe'

const props = defineProps<{ recipes: readonly RecipeSummary[]; signedIn: boolean }>()
const photos = computed(() => props.recipes.slice(0, 3))
const tilt = ['-rotate-3', 'rotate-2 translate-y-6', '-rotate-1']
</script>

<template>
  <section class="grid items-center gap-10 py-4 md:py-10 lg:grid-cols-2">
    <div class="space-y-6">
      <Badge variant="sage">Home cooking, shared</Badge>
      <h1 class="font-serif text-5xl font-semibold leading-[1.05] tracking-tight md:text-6xl">Cook something you’ll be proud of.</h1>
      <p class="max-w-xl text-lg text-muted-foreground">
        Discover tried-and-tested recipes from home cooks, follow them step by step with a kitchen-friendly cook mode,
        and share your own with the world.
      </p>
      <div class="flex flex-wrap gap-3">
        <Button as-child size="lg"><RouterLink :to="{ name: 'browse' }">Browse recipes</RouterLink></Button>
        <Button v-if="signedIn" as-child size="lg" variant="outline"><RouterLink :to="{ name: 'submit' }">Share a recipe</RouterLink></Button>
        <Button v-else as-child size="lg" variant="outline"><RouterLink :to="{ name: 'register' }">Create a free account</RouterLink></Button>
      </div>
      <p class="text-sm text-muted-foreground">Free to browse · Premium recipes priced in birr (ETB), paid securely with Chapa</p>
    </div>

    <div class="grid grid-cols-3 gap-3 sm:gap-4" aria-hidden="true">
      <template v-if="photos.length">
        <div v-for="(r, i) in photos" :key="r.id" :class="['overflow-hidden rounded-3xl border-4 border-card shadow-lift', tilt[i]]">
          <img :src="r.imageUrl" alt="" class="aspect-[3/4] size-full object-cover" />
        </div>
      </template>
      <div v-else class="col-span-3 aspect-[3/2] rounded-3xl bg-gradient-to-br from-orange-200 to-primary shadow-lift" />
    </div>
  </section>
</template>
