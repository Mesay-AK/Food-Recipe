import { describe, expect, it } from 'vitest'
import { emptyFilter, filterFromSelection, isEmptyFilter, matchesFilter, QUICK_MINUTES } from './filters'
import type { RecipeSummary } from './recipe'

const recipe = (over: Partial<RecipeSummary> = {}): RecipeSummary => ({
  id: '1', ownerId: 'u1', title: 'Doro Wat', description: '', imageUrl: '', prepMinutes: 10, cookMinutes: 20, totalMinutes: 30,
  servings: 4, calories: null, difficulty: 'easy', rating: 4, ratingCount: 1, tags: ['spicy', 'vegan'], price: null, ...over,
})

describe('filterFromSelection', () => {
  it('is empty for no selection', () => expect(isEmptyFilter(filterFromSelection([]))).toBe(true))

  it('combines tag pills and the time pill', () => {
    expect(filterFromSelection(['vegan', 'spicy', 'quick'])).toEqual({ query: '', tags: ['vegan', 'spicy'], maxMinutes: QUICK_MINUTES })
  })

  it('ignores unknown ids and trims the query', () => {
    expect(filterFromSelection(['nope'], '  soup ')).toEqual({ ...emptyFilter(), query: 'soup' })
  })
})

describe('matchesFilter', () => {
  it('requires every tag', () => {
    expect(matchesFilter(recipe(), { ...emptyFilter(), tags: ['vegan', 'spicy'] })).toBe(true)
    expect(matchesFilter(recipe(), { ...emptyFilter(), tags: ['vegan', 'dessert'] })).toBe(false)
  })
  it('honours the time limit inclusively', () => {
    expect(matchesFilter(recipe({ totalMinutes: 30 }), { ...emptyFilter(), maxMinutes: 30 })).toBe(true)
    expect(matchesFilter(recipe({ totalMinutes: 31 }), { ...emptyFilter(), maxMinutes: 30 })).toBe(false)
  })
  it('searches titles case-insensitively', () => {
    expect(matchesFilter(recipe(), { ...emptyFilter(), query: 'doro' })).toBe(true)
    expect(matchesFilter(recipe(), { ...emptyFilter(), query: 'pasta' })).toBe(false)
  })
})
