import { describe, expect, it } from 'vitest'
import { buildDiscovery } from './discovery'
import type { RecipeSummary } from './recipe'

const r = (id: string, rating: number | null, count: number, minutes = 60): RecipeSummary => ({
  id, ownerId: 'u1', authorName: 'Abebe', category: null, title: id, description: '', imageUrl: '', prepMinutes: 0, cookMinutes: minutes, totalMinutes: minutes,
  servings: 1, calories: null, difficulty: 'easy', rating, ratingCount: count, tags: [], price: null,
})

describe('buildDiscovery', () => {
  const recipes = [r('a', 4.9, 400), r('b', 4.8, 300), r('c', 4.7, 200), r('q1', 4.0, 50, 15), r('q2', 3.9, 20, 10), r('z', null, 0)]

  it('puts the most popular recipe in the hero slot', () => {
    expect(buildDiscovery(recipes).recipeOfTheDay?.id).toBe('a')
  })

  it('uses each recipe at most once across slots', () => {
    const d = buildDiscovery(recipes)
    const all = [d.recipeOfTheDay, ...d.trending, ...d.quickMeals, ...d.rest].filter(Boolean).map((x) => x!.id)
    expect(new Set(all).size).toBe(recipes.length)
    expect(all).toHaveLength(recipes.length)
  })

  it('fills quick meals only with quick recipes', () => {
    expect(buildDiscovery(recipes).quickMeals.map((x) => x.id).sort()).toEqual(['q1', 'q2'])
  })

  it('does not depend on input order', () => {
    expect(buildDiscovery([...recipes].reverse())).toEqual(buildDiscovery(recipes))
  })

  it('handles nothing and unrated recipes', () => {
    expect(buildDiscovery([])).toEqual({ recipeOfTheDay: null, trending: [], quickMeals: [], rest: [] })
    expect(buildDiscovery([r('z', null, 0)]).recipeOfTheDay?.id).toBe('z')
  })
})
