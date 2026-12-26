<script setup lang="ts">
import { ArrowLeft, ArrowRight, ChefHat, Pencil, Settings2, X } from 'lucide-vue-next'
import CommentSection from '@/components/recipe/CommentSection.vue'
import LikeButton from '@/components/recipe/LikeButton.vue'
import StarRatingInput from '@/components/recipe/StarRatingInput.vue'
import BookmarkButton from '@/components/recipe/BookmarkButton.vue'
import IngredientChecklist from '@/components/recipe/IngredientChecklist.vue'
import PaywallCard from '@/components/recipe/PaywallCard.vue'
import RecipeMetaRow from '@/components/recipe/RecipeMetaRow.vue'
import ServingScaler from '@/components/recipe/ServingScaler.vue'
import StepList from '@/components/recipe/StepList.vue'
import Alert from '@/components/ui/Alert.vue'
import EmptyState from '@/components/shared/EmptyState.vue'
import ErrorState from '@/components/shared/ErrorState.vue'
import PriceBadge from '@/components/shared/PriceBadge.vue'
import Badge from '@/components/ui/Badge.vue'
import Skeleton from '@/components/ui/Skeleton.vue'
import Button from '@/components/ui/button/Button.vue'
import { isPremium } from '@/domain/recipe'

const route = useRoute()
const id = computed(() => String(route.params.id))

const { data: recipe, error, loading, reload, ready } = useRecipeDetail(id)
// Served with the page when it is rendered on the server, so search engines and link previews see it.
useSeoMeta({
  title: () => recipe.value?.title ?? 'Recipe',
  description: () => recipe.value?.description,
  ogTitle: () => recipe.value?.title,
  ogDescription: () => recipe.value?.description,
  ogImage: () => recipe.value?.imageUrl,
})
await ready
if (import.meta.server && !recipe.value && !error.value) setResponseStatus(useRequestEvent()!, 404)
const scaler = useRecipeScaler(recipe)
const shopping = useShoppingList()
const wakeLock = useWakeLock()
const cookMode = useCookMode()

const { user, isAuthenticated } = useSession()
const social = useRecipeSocial(id)
const requireSignIn = useRequireSignIn()
// The average on this page is kept by the database; fetch it again after the reader rates.
async function rate(stars: number) {
  await social.rate(stars)
  await reload()
}
const { recipes } = useContainer()

const isOwner = computed(() => !!recipe.value && recipe.value.ownerId === user.value?.id)
const premium = computed(() => !!recipe.value && isPremium(recipe.value))
// Whether the signed-in reader has already bought this premium recipe.
// Depends on who is signed in, which the server does not know: fetched in the browser.
const purchase = useQueryState(
  () => `purchased-${id.value}`,
  async () => (premium.value && isAuthenticated.value && !isOwner.value ? recipes.hasPurchased(id.value) : false),
  { server: false, watch: [() => recipe.value?.id, () => user.value?.id, premium] },
)
const locked = computed(() => premium.value && !isOwner.value && purchase.data.value !== true)
// Do not flash the paywall at someone who has bought it while we are still checking.
const checkingPurchase = computed(() => locked.value && isAuthenticated.value && purchase.loading.value)

const checked = ref<Set<string>>(new Set())
const activeStep = ref(0)

// A different recipe starts fresh.
watch(id, () => {
  checked.value = new Set()
  activeStep.value = 0
  scaler.setMultiplier(1)
  void setCookMode(false)
})

function toggleIngredient(id: string) {
  const next = new Set(checked.value)
  if (!next.delete(id)) next.add(id)
  checked.value = next
}

async function setCookMode(on: boolean) {
  cookMode.set(on)
  if (on) {
    window.scrollTo({ top: 0 })
    await wakeLock.request()
  } else {
    await wakeLock.release()
  }
}

const stepCount = computed(() => recipe.value?.steps.length ?? 0)
const isLastStep = computed(() => activeStep.value >= stepCount.value - 1)
function nextStep() {
  if (!isLastStep.value) activeStep.value++
  else activeStep.value = stepCount.value // everything done
}

// In cook mode, arrow keys move between steps (hands are busy).
function onKey(e: KeyboardEvent) {
  if (!cookMode.active.value) return
  if (e.key === 'ArrowRight' || e.key === 'ArrowDown') {
    e.preventDefault()
    nextStep()
  } else if (e.key === 'ArrowLeft' || e.key === 'ArrowUp') {
    e.preventDefault()
    activeStep.value = Math.max(0, activeStep.value - 1)
  } else if (e.key === 'Escape') void setCookMode(false)
}
onMounted(() => document.addEventListener('keydown', onKey))
onUnmounted(() => {
  document.removeEventListener('keydown', onKey)
  cookMode.set(false)
})
</script>

<template>
  <ErrorState v-if="error" title="We could not load this recipe." @retry="reload" />

  <div v-else-if="loading && !recipe" class="space-y-6">
    <Skeleton class="h-80 w-full" />
    <Skeleton class="h-10 w-2/3" />
    <div class="grid gap-8 lg:grid-cols-[22rem_1fr]"><Skeleton class="h-96" /><Skeleton class="h-96" /></div>
  </div>

  <EmptyState v-else-if="!recipe" title="Recipe not found" description="It may have been removed.">
    <Button as-child><NuxtLink :to="paths.browse">Back to recipes</NuxtLink></Button>
  </EmptyState>

  <article v-else class="space-y-8">
    <!-- Cook mode: a slim, distraction-free header instead of the hero. -->
    <div v-if="cookMode.active.value" class="sticky top-0 z-30 -mx-4 flex items-center gap-3 border-b border-border bg-background/95 px-4 py-3 backdrop-blur">
      <ChefHat class="size-5 text-primary" aria-hidden="true" />
      <h1 class="flex-1 truncate font-serif text-xl font-semibold">{{ recipe.title }}</h1>
      <span class="hidden text-sm text-muted-foreground sm:block">
        {{ wakeLock.isActive.value ? 'Screen will stay on' : wakeLock.isSupported ? '' : 'Screen may dim (not supported here)' }}
      </span>
      <Button variant="outline" size="sm" @click="setCookMode(false)"><X /> Exit</Button>
    </div>

    <template v-else>
      <NuxtLink :to="paths.browse" class="inline-flex items-center gap-1.5 text-sm font-semibold text-muted-foreground hover:text-foreground">
        <ArrowLeft class="size-4" /> All recipes
      </NuxtLink>

      <Alert v-if="route.query.saved" variant="success">Your changes are saved.</Alert>

      <header class="grid gap-6 lg:grid-cols-2 lg:items-center">
        <div class="relative overflow-hidden rounded-3xl shadow-lift">
          <img :src="recipe.imageUrl" :alt="`Photo of ${recipe.title}`" class="aspect-[4/3] size-full object-cover" />
        </div>
        <div class="space-y-4">
          <div class="flex flex-wrap gap-1.5">
            <PriceBadge :price="recipe.price" />
            <Badge v-for="tag in recipe.tags" :key="tag" :variant="['vegan', 'vegetarian', 'gluten-free'].includes(tag) ? 'sage' : 'default'" class="capitalize">{{ tag }}</Badge>
          </div>
          <h1 class="font-serif text-4xl font-semibold leading-tight md:text-5xl">{{ recipe.title }}</h1>
          <p class="text-sm text-muted-foreground">
            By <NuxtLink :to="paths.creator(recipe.ownerId)" class="font-semibold text-foreground hover:underline">{{ recipe.authorName }}</NuxtLink>
            <template v-if="recipe.category">
              in <NuxtLink :to="paths.category(recipe.category.slug)" class="font-semibold text-foreground hover:underline">{{ recipe.category.name }}</NuxtLink>
            </template>
          </p>
          <p class="text-lg text-muted-foreground">{{ recipe.description }}</p>
          <RecipeMetaRow :recipe="recipe" />
          <div class="flex flex-wrap items-center gap-3 pt-2">
            <Button v-if="!locked" size="lg" @click="setCookMode(true)"><ChefHat /> Start cooking</Button>
            <LikeButton :liked="social.state.value.liked" :count="social.state.value.likeCount" @toggle="social.toggleLike" />
            <BookmarkButton :recipe-id="recipe.id" :title="recipe.title" />
            <Button v-if="isOwner" as-child variant="outline">
              <NuxtLink :to="paths.edit(recipe.id)"><Pencil /> Edit</NuxtLink>
            </Button>
            <Button v-if="isOwner" as-child variant="outline">
              <NuxtLink :to="paths.manage(recipe.id)"><Settings2 /> Photos</NuxtLink>
            </Button>
          </div>
        </div>
      </header>
    </template>

    <Skeleton v-if="checkingPurchase" class="h-64 w-full" />
    <PaywallCard v-else-if="locked && recipe.price" :recipe-id="recipe.id" :price="recipe.price" :signed-in="isAuthenticated" />

    <div v-else :class="['grid gap-8 lg:grid-cols-[22rem_1fr]', cookMode.active.value && 'lg:grid-cols-[26rem_1fr]']">
      <!-- Pinned while the steps scroll. -->
      <aside class="space-y-4 lg:sticky lg:top-24 lg:self-start" :class="cookMode.active.value && 'lg:top-20'">
        <div class="flex flex-wrap items-center justify-between gap-3">
          <ServingScaler :options="scaler.options" :model-value="scaler.multiplier.value" @update:model-value="(m) => scaler.setMultiplier(m as 0.5 | 1 | 2 | 3)" />
          <p class="text-sm font-semibold text-muted-foreground" aria-live="polite">Serves {{ scaler.servings.value }}</p>
        </div>
        <IngredientChecklist
          :ingredients="scaler.ingredients.value"
          :checked="checked"
          :large="cookMode.active.value"
          :in-shopping-list="shopping.hasIngredientsOf(recipe.id)"
          @toggle="toggleIngredient"
          @add-all="shopping.addIngredients(recipe, scaler.ingredients.value)"
        />
      </aside>

      <div class="space-y-5">
        <StepList :steps="recipe.steps" :active="activeStep" :large="cookMode.active.value" @select="(i) => (activeStep = i)" />
        <div v-if="cookMode.active.value" class="sticky bottom-4 flex justify-end">
          <Button size="lg" class="shadow-lift" @click="nextStep">
            <template v-if="activeStep >= stepCount">All done! 🎉</template>
            <template v-else-if="isLastStep">Finish</template>
            <template v-else>Next step <ArrowRight /></template>
          </Button>
        </div>
      </div>
    </div>

    <section v-if="!cookMode.active.value" class="mx-auto max-w-3xl space-y-10 border-t border-border pt-10">
      <div v-if="!isOwner" class="space-y-2">
        <h2 class="font-serif text-2xl font-semibold">Rate this recipe</h2>
        <StarRatingInput :model-value="social.state.value.myRating" @update:model-value="rate" />
        <p class="text-sm text-muted-foreground" aria-live="polite">
          <template v-if="social.state.value.myRating">You rated it {{ social.state.value.myRating }} out of 5. Tap a star to change it.</template>
          <template v-else-if="isAuthenticated">Tap a star to rate it.</template>
          <template v-else>Sign in to rate it.</template>
        </p>
      </div>
      <CommentSection
        :comments="social.comments.data.value"
        :signed-in="isAuthenticated"
        :current-user-id="user?.id ?? null"
        :add="social.addComment"
        @remove="social.deleteComment"
        @sign-in="requireSignIn"
      />
    </section>
  </article>
</template>
