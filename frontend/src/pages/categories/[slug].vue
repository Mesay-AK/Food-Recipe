<script setup lang="ts">
import CategoryGrid from '@/components/recipe/CategoryGrid.vue'
import RecipeGrid from '@/components/recipe/RecipeGrid.vue'
import EmptyState from '@/components/shared/EmptyState.vue'
import ErrorState from '@/components/shared/ErrorState.vue'
import PageHeader from '@/components/shared/PageHeader.vue'
import Button from '@/components/ui/button/Button.vue'

const route = useRoute()
const slug = computed(() => String(route.params.slug))
const { recipes } = useContainer()

const page = useQueryState(() => `category-${slug.value}`, () => recipes.category(slug.value), { watch: [slug] })
const others = useQueryState('all-categories', () => recipes.categories())
useSeoMeta({
  title: () => page.data.value?.category.name ?? 'Category',
  description: () => page.data.value?.category.description,
})
await page.ready
if (import.meta.server && !page.data.value && !page.error.value) setResponseStatus(useRequestEvent()!, 404)
</script>

<template>
  <ErrorState v-if="page.error.value" title="We could not load this category." @retry="page.reload" />
  <RecipeGrid v-else-if="page.loading.value && !page.data.value" :recipes="undefined" loading />
  <EmptyState v-else-if="!page.data.value" title="Category not found" description="It may have been renamed.">
    <Button as-child><NuxtLink :to="paths.browse">Browse all recipes</NuxtLink></Button>
  </EmptyState>

  <div v-else class="space-y-10">
    <PageHeader :title="page.data.value.category.name" :description="page.data.value.category.description" />
    <RecipeGrid v-if="page.data.value.recipes.length" :recipes="page.data.value.recipes" />
    <EmptyState v-else title="No recipes here yet" description="Be the first to share one in this category.">
      <Button as-child><NuxtLink :to="paths.submit">Share a recipe</NuxtLink></Button>
    </EmptyState>

    <section v-if="others.data.value?.length" class="space-y-4" aria-labelledby="other-categories">
      <h2 id="other-categories" class="text-xl font-semibold">Other categories</h2>
      <CategoryGrid :categories="others.data.value.filter((c) => c.slug !== slug)" />
    </section>
  </div>
</template>
