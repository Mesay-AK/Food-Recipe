<script setup lang="ts">
import { ArrowLeft, Images, Trash2 } from 'lucide-vue-next'
import RecipeForm from '@/components/editor/RecipeForm.vue'
import ConfirmDialog from '@/components/shared/ConfirmDialog.vue'
import EmptyState from '@/components/shared/EmptyState.vue'
import ErrorState from '@/components/shared/ErrorState.vue'
import PageHeader from '@/components/shared/PageHeader.vue'
import Alert from '@/components/ui/Alert.vue'
import Skeleton from '@/components/ui/Skeleton.vue'
import Button from '@/components/ui/button/Button.vue'
import { draftFromRecipe, type RecipeDraft } from '@/domain/recipeDraft'

definePageMeta({ middleware: 'auth' })
useSeoMeta({ title: 'Edit recipe', robots: 'noindex' })

const route = useRoute()
const id = computed(() => String(route.params.id))
const { publishing, recipes } = useContainer()
const { user } = useSession()
const { data: recipe, error, loading, reload } = useRecipeDetail(id)
const categories = useQueryState('editor-categories', () => recipes.categories())

const isOwner = computed(() => !!recipe.value && recipe.value.ownerId === user.value?.id)
// Built once the recipe has arrived, so the form starts with its values.
const initial = computed(() => (recipe.value && isOwner.value ? draftFromRecipe(recipe.value) : null))

const confirmDelete = ref(false)
const deleting = ref(false)
const deleteError = ref('')
async function remove() {
  deleting.value = true
  deleteError.value = ''
  try {
    await publishing.remove(id.value)
    await navigateTo(paths.library)
  } catch (e) {
    deleteError.value = messageFor(e)
  } finally {
    deleting.value = false
  }
}

async function save(draft: RecipeDraft) {
  await publishing.update(id.value, draft)
  await navigateTo({ path: paths.recipe(id.value), query: { saved: '1' } })
}
</script>

<template>
  <div class="mx-auto max-w-3xl space-y-8">
    <NuxtLink :to="paths.library" class="inline-flex items-center gap-1.5 text-sm font-semibold text-muted-foreground hover:text-foreground">
      <ArrowLeft class="size-4" /> Library
    </NuxtLink>

    <ErrorState v-if="error" title="We could not load this recipe." @retry="reload" />
    <Skeleton v-else-if="loading && !recipe" class="h-96 w-full" />
    <EmptyState v-else-if="!recipe" title="Recipe not found" />
    <EmptyState v-else-if="!isOwner" title="This is not your recipe" description="Only the author can edit a recipe.">
      <Button as-child variant="outline"><NuxtLink :to="paths.recipe(id)">View recipe</NuxtLink></Button>
    </EmptyState>

    <template v-else-if="initial">
      <PageHeader :title="`Edit “${recipe.title}”`">
        <template #actions>
          <Button as-child variant="outline"><NuxtLink :to="paths.manage(id)"><Images /> Manage photos</NuxtLink></Button>
        </template>
      </PageHeader>
      <Alert v-if="deleteError" variant="error">{{ deleteError }}</Alert>
      <RecipeForm :initial="initial" :categories="categories.data.value ?? []" submit-label="Save changes" :action="save" />

      <section class="space-y-3 rounded-2xl border border-red-200 bg-red-50/50 p-5" aria-labelledby="danger">
        <h2 id="danger" class="font-semibold text-red-900">Delete this recipe</h2>
        <p class="text-sm text-muted-foreground">
          Removes the recipe, its photos, comments and ratings for good. A recipe that someone has bought cannot be deleted.
        </p>
        <Button variant="outline" class="border-red-300 text-red-800 hover:bg-red-50" :disabled="deleting" @click="confirmDelete = true"><Trash2 /> Delete recipe</Button>
      </section>
      <ConfirmDialog
        v-model:open="confirmDelete"
        title="Delete this recipe?"
        description="This cannot be undone. The recipe and all its photos will be removed."
        confirm-label="Delete recipe"
        destructive
        @confirm="remove"
      />
    </template>
  </div>
</template>
