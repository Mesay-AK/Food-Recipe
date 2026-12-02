<script setup lang="ts">
import { RouterLink } from 'vue-router'
import { Bookmark, BookOpen, ChefHat, Plus } from 'lucide-vue-next'
import RecipeCard from '@/components/recipe/RecipeCard.vue'
import RecipeGrid from '@/components/recipe/RecipeGrid.vue'
import EmptyState from '@/components/shared/EmptyState.vue'
import ErrorState from '@/components/shared/ErrorState.vue'
import PageHeader from '@/components/shared/PageHeader.vue'
import Button from '@/components/ui/button/Button.vue'
import { Tabs, TabsContent, TabsList, TabsTrigger } from '@/components/ui/tabs'
import { useAsyncData } from '@/composables/useAsyncData'
import { useBookmarks } from '@/composables/useBookmarks'
import { useContainer } from '@/composables/useContainer'
import { useSession } from '@/composables/useSession'

const { recipes } = useContainer()
const { user } = useSession()
const bookmarks = useBookmarks()

// Re-reads when bookmarks change, so un-saving a recipe removes it here.
const saved = useAsyncData(() => recipes.bookmarked(bookmarks.ids.value), () => bookmarks.ids.value.join(','))
const mine = useAsyncData(() => recipes.mine(user.value?.id ?? ''))
const purchased = useAsyncData(() => recipes.purchased())
</script>

<template>
  <div class="space-y-8">
    <PageHeader title="Your library" description="Recipes you have saved, published and bought.">
      <template #actions>
        <Button as-child><RouterLink :to="{ name: 'submit' }"><Plus /> Share a recipe</RouterLink></Button>
      </template>
    </PageHeader>

    <Tabs default-value="saved" class="space-y-6">
      <TabsList>
        <TabsTrigger value="saved">Saved</TabsTrigger>
        <TabsTrigger value="mine">My recipes</TabsTrigger>
        <TabsTrigger value="purchased">Purchased</TabsTrigger>
      </TabsList>

      <TabsContent value="saved">
        <ErrorState v-if="saved.error.value" @retry="saved.reload" />
        <EmptyState v-else-if="saved.data.value && !saved.data.value.length" :icon="Bookmark" title="Nothing saved yet" description="Tap the bookmark on any recipe to keep it here.">
          <Button as-child variant="outline"><RouterLink :to="{ name: 'browse' }">Browse recipes</RouterLink></Button>
        </EmptyState>
        <RecipeGrid v-else :recipes="saved.data.value" :loading="saved.loading.value" />
      </TabsContent>

      <TabsContent value="mine">
        <ErrorState v-if="mine.error.value" @retry="mine.reload" />
        <EmptyState v-else-if="mine.data.value && !mine.data.value.length" :icon="ChefHat" title="You have not shared a recipe yet" description="Publish your first one and it will show up here.">
          <Button as-child><RouterLink :to="{ name: 'submit' }"><Plus /> Share a recipe</RouterLink></Button>
        </EmptyState>
        <RecipeGrid v-else :recipes="mine.data.value" :loading="mine.loading.value">
          <template #default="{ recipe }">
            <div class="flex flex-col gap-2">
              <RecipeCard :recipe="recipe" />
              <Button as-child variant="outline" size="sm"><RouterLink :to="{ name: 'manage-recipe', params: { id: recipe.id } }">Manage photos</RouterLink></Button>
            </div>
          </template>
        </RecipeGrid>
      </TabsContent>

      <TabsContent value="purchased">
        <ErrorState v-if="purchased.error.value" @retry="purchased.reload" />
        <EmptyState v-else-if="purchased.data.value && !purchased.data.value.length" :icon="BookOpen" title="No purchases yet" description="Premium recipes you buy are unlocked here.">
          <Button as-child variant="outline"><RouterLink :to="{ name: 'browse' }">Browse recipes</RouterLink></Button>
        </EmptyState>
        <RecipeGrid v-else :recipes="purchased.data.value" :loading="purchased.loading.value" />
      </TabsContent>
    </Tabs>
  </div>
</template>
