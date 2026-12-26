<script setup lang="ts">
import RecipeForm from '@/components/editor/RecipeForm.vue'
import PageHeader from '@/components/shared/PageHeader.vue'
import { emptyDraft } from '@/domain/recipeDraft'

definePageMeta({ middleware: 'auth' })
useSeoMeta({ title: 'Share a recipe', robots: 'noindex' })

const { publishing, recipes } = useContainer()
const categories = useQueryState('editor-categories', () => recipes.categories())
const initial = emptyDraft()

async function save(draft: Parameters<typeof publishing.publish>[0], images: File[]) {
  const created = await publishing.publish(draft, images)
  await navigateTo({ path: paths.manage(created.id), query: { created: '1' } })
}
</script>

<template>
  <div class="mx-auto max-w-3xl space-y-8">
    <PageHeader title="Share a recipe" description="Tell people what it is, what goes in, and how to make it." />
    <RecipeForm :initial="initial" :categories="categories.data.value ?? []" submit-label="Publish recipe" with-photos :action="save" />
  </div>
</template>
