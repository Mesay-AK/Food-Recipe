import { computed, ref, toValue, type MaybeRefOrGetter } from 'vue'
import type { Recipe } from '@/domain/recipe'
import { SERVING_MULTIPLIERS, scaleIngredient, scaleServings, type ServingMultiplier } from '@/domain/scaling'

/** Serving multiplier state; every ingredient quantity recalculates reactively. */
export function useRecipeScaler(recipe: MaybeRefOrGetter<Recipe | null | undefined>) {
  const multiplier = ref<number>(1)

  const ingredients = computed(() =>
    (toValue(recipe)?.ingredients ?? []).map((i) => scaleIngredient(i, multiplier.value)),
  )
  const servings = computed(() => scaleServings(toValue(recipe)?.servings ?? 0, multiplier.value))

  function setMultiplier(m: ServingMultiplier) {
    multiplier.value = m
  }

  return { multiplier, options: SERVING_MULTIPLIERS, ingredients, servings, setMultiplier }
}
