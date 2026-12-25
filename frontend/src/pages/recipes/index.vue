<script setup lang="ts">
import BrowseFilters from '@/components/recipe/BrowseFilters.vue'
import FilterPills from '@/components/recipe/FilterPills.vue'
import EmptyState from '@/components/shared/EmptyState.vue'
import ErrorState from '@/components/shared/ErrorState.vue'
import PageHeader from '@/components/shared/PageHeader.vue'
import DiscoveryBento from '@/components/recipe/DiscoveryBento.vue'
import RecipeGrid from '@/components/recipe/RecipeGrid.vue'
import Button from '@/components/ui/button/Button.vue'

useSeoMeta({ title: 'Browse recipes', description: 'Search and filter recipes from home cooks: vegan, spicy, quick meals and more.' })

const { data, error, loading, selected, time, ingredient, category, toggle, clear, reload, isFiltered } = useDiscovery()
const { recipes } = useContainer()
const categories = useQueryState('browse-categories', () => recipes.categories())
const showBento = computed(() => !!data.value?.recipeOfTheDay)
const empty = computed(() => !loading.value && !error.value && data.value && !showBento.value && data.value.rest.length === 0)

function pick(id: string) {
  if (!selected.value.includes(id)) toggle(id)
  document.getElementById('all-recipes')?.scrollIntoView({ behavior: 'smooth' })
}
</script>

<template>
  <div class="space-y-10">
    <PageHeader title="What shall we cook today?" description="Recipes from home cooks, tested in real kitchens." />

    <BrowseFilters v-model:time="time" v-model:ingredient="ingredient" v-model:category="category" :categories="categories.data.value ?? []" />
    <FilterPills :selected="selected" @toggle="toggle" @clear="clear" />

    <ErrorState v-if="error" title="We could not load recipes." @retry="reload" />

    <template v-else>
      <RecipeGrid v-if="loading && !data" :recipes="undefined" loading />

      <template v-if="data">
        <DiscoveryBento v-if="showBento" :discovery="data" @pick="pick" />

        <section v-if="data.rest.length" id="all-recipes" class="scroll-mt-24 space-y-5" aria-live="polite">
          <h2 v-if="showBento" class="text-2xl font-semibold">More to cook</h2>
          <h2 v-else-if="isFiltered" class="text-2xl font-semibold">{{ data.rest.length }} {{ data.rest.length === 1 ? 'recipe' : 'recipes' }}</h2>
          <RecipeGrid :recipes="data.rest" />
        </section>

        <EmptyState v-if="empty" title="Nothing matches those filters" description="Try removing a filter to see more recipes.">
          <Button variant="outline" @click="clear">Clear filters</Button>
        </EmptyState>
      </template>
    </template>
  </div>
</template>
