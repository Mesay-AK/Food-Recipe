<script setup lang="ts">
import RecipeGrid from '@/components/recipe/RecipeGrid.vue'
import EmptyState from '@/components/shared/EmptyState.vue'
import ErrorState from '@/components/shared/ErrorState.vue'
import PageHeader from '@/components/shared/PageHeader.vue'
import Button from '@/components/ui/button/Button.vue'

const route = useRoute()
const id = computed(() => String(route.params.id))
const { recipes } = useContainer()

const page = useQueryState(() => `creator-${id.value}`, () => recipes.creator(id.value), { watch: [id] })
useSeoMeta({
  title: () => (page.data.value ? `Recipes by ${page.data.value.creator.name}` : 'Author'),
  description: () => (page.data.value ? `Recipes shared by ${page.data.value.creator.name} on Beautiful Plate.` : undefined),
})
await page.ready
if (import.meta.server && !page.data.value && !page.error.value) setResponseStatus(useRequestEvent()!, 404)

const countLabel = computed(() => {
  const n = page.data.value?.creator.recipeCount ?? 0
  return `${n} ${n === 1 ? 'recipe' : 'recipes'} shared`
})
</script>

<template>
  <ErrorState v-if="page.error.value" title="We could not load this author." @retry="page.reload" />
  <RecipeGrid v-else-if="page.loading.value && !page.data.value" :recipes="undefined" loading />
  <EmptyState v-else-if="!page.data.value" title="Author not found" description="This page does not exist.">
    <Button as-child><NuxtLink :to="paths.browse">Browse recipes</NuxtLink></Button>
  </EmptyState>

  <div v-else class="space-y-10">
    <PageHeader :title="page.data.value.creator.name" :description="countLabel" />
    <RecipeGrid v-if="page.data.value.recipes.length" :recipes="page.data.value.recipes" />
    <EmptyState v-else title="Nothing published yet" description="Check back soon." />
  </div>
</template>
