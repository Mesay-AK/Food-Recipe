<script setup lang="ts">
import { ArrowLeft, Star, Trash2 } from 'lucide-vue-next'
import ConfirmDialog from '@/components/shared/ConfirmDialog.vue'
import EmptyState from '@/components/shared/EmptyState.vue'
import ErrorState from '@/components/shared/ErrorState.vue'
import PageHeader from '@/components/shared/PageHeader.vue'
import Alert from '@/components/ui/Alert.vue'
import Badge from '@/components/ui/Badge.vue'
import Skeleton from '@/components/ui/Skeleton.vue'
import Button from '@/components/ui/button/Button.vue'

definePageMeta({ middleware: 'auth' })
useSeoMeta({ title: 'Manage recipe', robots: 'noindex' })

const route = useRoute()
const id = computed(() => String(route.params.id))
const { publishing } = useContainer()
const { user } = useSession()
const { data: recipe, error, loading, reload } = useRecipeDetail(id)

const isOwner = computed(() => !!recipe.value && recipe.value.ownerId === user.value?.id)
const busy = ref(false)
const actionError = ref('')
const pendingDelete = ref<string | null>(null)
const confirmOpen = computed({ get: () => pendingDelete.value !== null, set: (v) => !v && (pendingDelete.value = null) })

async function run(action: () => Promise<void>) {
  if (busy.value) return
  busy.value = true
  actionError.value = ''
  try {
    await action()
    await reload()
  } catch (e) {
    actionError.value = messageFor(e)
  } finally {
    busy.value = false
  }
}

const setCover = (imageId: string) => run(() => publishing.setCover(id.value, imageId))
function confirmDelete() {
  const imageId = pendingDelete.value
  pendingDelete.value = null
  if (imageId) void run(() => publishing.deleteImage(id.value, imageId))
}
</script>

<template>
  <div class="space-y-8">
    <NuxtLink :to="paths.library" class="inline-flex items-center gap-1.5 text-sm font-semibold text-muted-foreground hover:text-foreground">
      <ArrowLeft class="size-4" /> Library
    </NuxtLink>

    <ErrorState v-if="error" title="We could not load this recipe." @retry="reload" />
    <Skeleton v-else-if="loading && !recipe" class="h-72 w-full" />
    <EmptyState v-else-if="!recipe" title="Recipe not found" />
    <EmptyState v-else-if="!isOwner" title="This is not your recipe" description="Only the author can manage a recipe's photos.">
      <Button as-child variant="outline"><NuxtLink :to="paths.recipe(id)">View recipe</NuxtLink></Button>
    </EmptyState>

    <template v-else>
      <PageHeader :title="recipe.title" description="Choose the cover photo or remove photos.">
        <template #actions>
          <Button as-child variant="outline"><NuxtLink :to="paths.edit(id)">Edit details</NuxtLink></Button>
          <Button as-child variant="outline"><NuxtLink :to="paths.recipe(id)">View recipe</NuxtLink></Button>
        </template>
      </PageHeader>

      <Alert v-if="route.query.created" variant="success">Your recipe is published.</Alert>
      <Alert v-if="actionError" variant="error">{{ actionError }}</Alert>

      <ul class="grid gap-4 sm:grid-cols-2 lg:grid-cols-3">
        <li v-for="img in recipe.images" :key="img.id" class="overflow-hidden rounded-2xl border border-border bg-card shadow-soft">
          <div class="relative">
            <img :src="img.url" alt="Recipe photo" class="aspect-[4/3] size-full object-cover" />
            <Badge v-if="img.isFeatured" variant="primary" class="absolute left-3 top-3">Cover</Badge>
          </div>
          <div class="flex items-center justify-between gap-2 p-3">
            <Button v-if="!img.isFeatured" variant="outline" size="sm" :disabled="busy" @click="setCover(img.id)"><Star /> Make cover</Button>
            <span v-else class="text-sm text-muted-foreground">Cover photo</span>
            <Button
              variant="ghost"
              size="sm"
              :disabled="busy || recipe.images.length <= 1"
              :title="recipe.images.length <= 1 ? 'A recipe needs at least one photo' : undefined"
              :aria-label="`Delete photo`"
              @click="pendingDelete = img.id"
            >
              <Trash2 /> Delete
            </Button>
          </div>
        </li>
      </ul>
      <p v-if="recipe.images.length <= 1" class="text-sm text-muted-foreground">A recipe needs at least one photo, so the last one cannot be deleted.</p>
    </template>

    <ConfirmDialog
      v-model:open="confirmOpen"
      title="Delete this photo?"
      description="The photo is removed from the recipe and from storage. This cannot be undone."
      confirm-label="Delete photo"
      destructive
      @confirm="confirmDelete"
    />
  </div>
</template>
