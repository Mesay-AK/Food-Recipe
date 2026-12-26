import { describe, expect, it } from 'vitest'
import {
  blankIngredient,
  blankStep,
  draftFromRecipe,
  emptyDraft,
  hasErrors,
  parseTags,
  toInput,
  validateDraft,
  validatePrice,
  type RecipeDraft,
} from './recipeDraft'
import type { Recipe } from './recipe'

const valid = (): RecipeDraft => ({
  ...emptyDraft(),
  title: 'Shiro',
  ingredients: [{ ...blankIngredient(), name: 'Shiro powder', quantity: '0.5', unit: 'cup' }, blankIngredient()],
  steps: [{ ...blankStep(), instruction: 'Simmer', minutes: '20' }, blankStep()],
})

describe('validateDraft', () => {
  it('accepts a complete draft and ignores untouched rows', () => {
    expect(hasErrors(validateDraft(valid()))).toBe(false)
  })

  it('needs a title, an ingredient and a step', () => {
    const e = validateDraft(emptyDraft())
    expect(e.fields.title).toBeTruthy()
    expect(e.ingredientList).toBeTruthy()
    expect(e.stepList).toBeTruthy()
  })

  it('points at the broken row, not the whole list', () => {
    const d = valid()
    d.ingredients.push({ ...blankIngredient(), quantity: '2' }) // quantity but no name
    d.steps.push({ ...blankStep(), instruction: 'Serve', minutes: '1.5' })
    const e = validateDraft(d)
    expect(Object.keys(e.ingredients)).toEqual([d.ingredients[2]!.key])
    expect(Object.keys(e.steps)).toEqual([d.steps[2]!.key])
  })

  it('checks numbers', () => {
    const d = { ...valid(), prepMinutes: '-1', cookMinutes: 'abc', servings: '0', price: '12.345' }
    const e = validateDraft(d).fields
    expect(Object.keys(e).sort()).toEqual(['cookMinutes', 'prepMinutes', 'price', 'servings'])
  })

  it('rejects a zero or malformed ingredient quantity', () => {
    for (const q of ['0', '-1', '1/2', 'x']) {
      const d = valid()
      d.ingredients[0]!.quantity = q
      expect(hasErrors(validateDraft(d)), q).toBe(true)
    }
  })
})

describe('price and tags', () => {
  it('treats empty as free', () => expect(validatePrice('')).toBeNull())
  it('normalises tags', () => expect(parseTags(' Vegan, quick meals,, vegan ')).toEqual(['vegan', 'quick-meals']))
})

describe('toInput', () => {
  it('turns text into numbers and drops blank rows', () => {
    const input = toInput({ ...valid(), categoryId: '3', price: '150', tags: 'Vegan' })
    expect(input).toMatchObject({
      title: 'Shiro',
      categoryId: 3,
      prepMinutes: 15,
      price: 150,
      tags: ['vegan'],
      ingredients: [{ name: 'Shiro powder', quantity: 0.5, unit: 'cup', note: null }],
      steps: [{ instruction: 'Simmer', durationMinutes: 20 }],
    })
  })

  it('maps "no price" and "0" to null (free)', () => {
    expect(toInput(valid()).price).toBeNull()
    expect(toInput({ ...valid(), price: '0' }).price).toBeNull()
  })

  it('round-trips with draftFromRecipe', () => {
    const recipe = {
      id: '1', ownerId: 'u', authorName: 'A', category: { id: '4', name: 'C', slug: 'c' }, title: 'T', description: 'D', imageUrl: '',
      prepMinutes: 5, cookMinutes: 10, totalMinutes: 15, servings: 2, calories: null, difficulty: 'hard', rating: null, ratingCount: 0,
      tags: ['vegan', 'spicy'], price: 90, images: [],
      ingredients: [{ id: '1', name: 'Salt', quantity: null, unit: null, note: 'to taste' }],
      steps: [{ position: 1, instruction: 'Cook', durationMinutes: null }],
    } as Recipe
    const d = draftFromRecipe(recipe)
    expect(hasErrors(validateDraft(d))).toBe(false)
    expect(toInput(d)).toMatchObject({ categoryId: 4, price: 90, difficulty: 'hard', tags: ['vegan', 'spicy'], ingredients: [{ name: 'Salt', quantity: null, note: 'to taste' }] })
  })
})

describe('moveRow', () => {
  it('moves a row and ignores impossible moves', async () => {
    const { moveRow } = await import('./recipeDraft')
    expect(moveRow(['a', 'b', 'c'], 0, 1)).toEqual(['b', 'a', 'c'])
    expect(moveRow(['a', 'b', 'c'], 2, 1)).toEqual(['a', 'c', 'b'])
    expect(moveRow(['a', 'b'], 0, -1)).toEqual(['a', 'b'])
    expect(moveRow(['a', 'b'], 1, 2)).toEqual(['a', 'b'])
  })
})
