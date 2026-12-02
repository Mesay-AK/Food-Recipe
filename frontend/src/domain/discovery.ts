import { QUICK_MINUTES } from './filters'
import type { RecipeSummary } from './recipe'

/** How the home page's bento layout is filled from one list of recipes. */
export interface Discovery {
  recipeOfTheDay: RecipeSummary | null
  trending: RecipeSummary[]
  quickMeals: RecipeSummary[]
  /** Everything not already featured above, for the card grid. */
  rest: RecipeSummary[]
}

const byPopularity = (a: RecipeSummary, b: RecipeSummary) =>
  (b.rating ?? 0) * Math.log2(b.ratingCount + 2) - (a.rating ?? 0) * Math.log2(a.ratingCount + 2)

/**
 * Picks the featured recipes. Each recipe appears in at most one slot, so the grid never
 * repeats what the bento shows. Input order is irrelevant.
 */
export function buildDiscovery(recipes: readonly RecipeSummary[]): Discovery {
  const pool = [...recipes].sort(byPopularity)
  const take = (pred: (r: RecipeSummary) => boolean, n: number) => {
    const picked: RecipeSummary[] = []
    for (let i = 0; i < pool.length && picked.length < n; ) {
      const r = pool[i]!
      if (pred(r)) {
        picked.push(r)
        pool.splice(i, 1)
      } else i++
    }
    return picked
  }

  const [recipeOfTheDay = null] = take(() => true, 1)
  const trending = take(() => true, 2)
  const quickMeals = take((r) => r.totalMinutes <= QUICK_MINUTES, 3)
  return { recipeOfTheDay, trending, quickMeals, rest: pool }
}
