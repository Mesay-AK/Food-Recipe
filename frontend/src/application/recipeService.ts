import type { Category, Creator } from '@/domain/catalogue'
import { buildDiscovery, type Discovery } from '@/domain/discovery'
import { emptyFilter, isEmptyFilter, type RecipeFilter } from '@/domain/filters'
import type { Recipe, RecipeSummary } from '@/domain/recipe'
import type { RecipeRepository } from './ports'

const DISCOVERY_LIMIT = 24
const SEARCH_LIMIT = 6
const PAGE_LIMIT = 48

/** The use cases of the recipe catalogue. Views reach them through composables. */
export class RecipeService {
  constructor(private readonly repo: RecipeRepository) {}

  async discover(filter: RecipeFilter): Promise<Discovery> {
    const recipes = await this.repo.list(filter, { limit: DISCOVERY_LIMIT })
    // When filtering, show a plain result grid; the bento is for browsing.
    if (!isEmptyFilter(filter)) {
      return { recipeOfTheDay: null, trending: [], quickMeals: [], rest: recipes }
    }
    return buildDiscovery(recipes)
  }

  /** The best-rated recipes, for the landing page. */
  featured(count: number): Promise<RecipeSummary[]> {
    return this.repo.list(emptyFilter(), { limit: count })
  }

  /** Quick search for the navbar; short queries return nothing. */
  async search(query: string): Promise<RecipeSummary[]> {
    const q = query.trim()
    if (q.length < 2) return []
    return this.repo.list({ ...emptyFilter(), query: q }, { limit: SEARCH_LIMIT })
  }

  getRecipe(id: string): Promise<Recipe | null> {
    return this.repo.get(id)
  }

  /** The user's bookmarked recipes, in the order they were saved (newest first). */
  async bookmarked(ids: readonly string[]): Promise<RecipeSummary[]> {
    const found = new Map((await this.repo.listByIds(ids)).map((r) => [r.id, r]))
    return [...ids].reverse().flatMap((id) => (found.has(id) ? [found.get(id)!] : []))
  }

  mine(userId: string): Promise<RecipeSummary[]> {
    return this.repo.listMine(userId)
  }

  purchased(): Promise<RecipeSummary[]> {
    return this.repo.listPurchased()
  }

  categories(): Promise<Category[]> {
    return this.repo.listCategories()
  }

  /** A category with its recipes, or null when the slug is unknown. */
  async category(slug: string): Promise<{ category: Category; recipes: RecipeSummary[] } | null> {
    const category = await this.repo.getCategory(slug)
    if (!category) return null
    return { category, recipes: await this.repo.list({ ...emptyFilter(), categorySlug: slug }, { limit: PAGE_LIMIT }) }
  }

  /** An author with their recipes, or null when there is no such author. */
  async creator(id: string): Promise<{ creator: Creator; recipes: RecipeSummary[] } | null> {
    const creator = await this.repo.getCreator(id)
    if (!creator) return null
    return { creator, recipes: await this.repo.list({ ...emptyFilter(), ownerId: id }, { limit: PAGE_LIMIT }) }
  }

  /** Browse-page results for any combination of filters. */
  filtered(filter: RecipeFilter): Promise<RecipeSummary[]> {
    return this.repo.list(filter, { limit: PAGE_LIMIT })
  }

  hasPurchased(recipeId: string): Promise<boolean> {
    return this.repo.hasPurchased(recipeId)
  }
}
