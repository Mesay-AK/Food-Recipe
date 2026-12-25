import { ref } from 'vue'
import { describe, expect, it } from 'vitest'
import type { Recipe } from '@/domain/recipe'
import { useRecipeScaler } from '~/composables/useRecipeScaler'

const recipe: Recipe = {
  id: '1', ownerId: 'u1', authorName: 'Abebe', category: null, images: [], title: 'T', description: '', imageUrl: '', prepMinutes: 0, cookMinutes: 0, totalMinutes: 0, servings: 4,
  calories: null, difficulty: 'easy', rating: null, ratingCount: 0, tags: [], price: null, steps: [],
  ingredients: [
    { id: 'a', name: 'Flour', quantity: 2, unit: 'cups', note: null },
    { id: 'b', name: 'Salt', quantity: null, unit: null, note: 'to taste' },
  ],
}

describe('useRecipeScaler', () => {
  it('recalculates ingredients and servings reactively', () => {
    const s = useRecipeScaler(recipe)
    expect(s.ingredients.value[0]?.quantity).toBe(2)
    s.setMultiplier(3)
    expect(s.ingredients.value[0]?.quantity).toBe(6)
    expect(s.servings.value).toBe(12)
    s.setMultiplier(0.5)
    expect(s.ingredients.value[0]?.quantity).toBe(1)
    expect(s.servings.value).toBe(2)
    expect(s.ingredients.value[1]?.quantity).toBeNull()
  })

  it('offers the four multipliers', () => expect(useRecipeScaler(recipe).options).toEqual([0.5, 1, 2, 3]))

  it('copes with a recipe that has not loaded yet', () => {
    const r = ref<Recipe | undefined>()
    const s = useRecipeScaler(r)
    expect(s.ingredients.value).toEqual([])
    r.value = recipe
    expect(s.ingredients.value).toHaveLength(2)
  })
})
