// The domain model: plain data and pure functions, no Vue, no GraphQL, no browser APIs.
// Everything else in the app depends on this; this depends on nothing.

export type Difficulty = 'easy' | 'medium' | 'hard'

export interface Ingredient {
  id: string
  name: string
  /** null for "to taste" style ingredients; these are never scaled. */
  quantity: number | null
  unit: string | null
  note: string | null
}

export interface Step {
  position: number
  instruction: string
  durationMinutes: number | null
}

export interface RecipeImage {
  id: string
  url: string
  isFeatured: boolean
}

export interface CategoryRef {
  id: string
  name: string
  slug: string
}

export interface RecipeSummary {
  id: string
  /** User id of the author. */
  ownerId: string
  authorName: string
  category: CategoryRef | null
  title: string
  description: string
  imageUrl: string
  prepMinutes: number
  cookMinutes: number
  totalMinutes: number
  servings: number
  calories: number | null
  difficulty: Difficulty
  /** 0-5, or null when nobody has rated it yet. */
  rating: number | null
  ratingCount: number
  tags: string[]
  /** ETB; null means free. */
  price: number | null
}

export interface Recipe extends RecipeSummary {
  images: RecipeImage[]
  ingredients: Ingredient[]
  steps: Step[]
}

export function isPremium(recipe: Pick<RecipeSummary, 'price'>): boolean {
  return recipe.price !== null && recipe.price > 0
}

export function formatMinutes(minutes: number): string {
  if (minutes < 60) return `${minutes} min`
  const h = Math.floor(minutes / 60)
  const m = minutes % 60
  return m === 0 ? `${h} hr` : `${h} hr ${m} min`
}

export type PurchaseStatus = 'pending' | 'success' | 'failed'
