import type { CategoryRef } from './recipe'

// Things a visitor browses by, besides single recipes.

export interface Category extends CategoryRef {
  description: string
  recipeCount: number
}

/** A recipe author, as shown on their public page. */
export interface Creator {
  id: string
  name: string
  recipeCount: number
}
