import type { ApolloClient, TypedDocumentNode } from '@apollo/client/core'
import type { RecipeRepository } from '@/application/ports'
import type { Category, Creator } from '@/domain/catalogue'
import type { RecipeFilter } from '@/domain/filters'
import type { Recipe, RecipeSummary } from '@/domain/recipe'
import {
  CategoriesDocument,
  CategoryBySlugDocument,
  CreatorByIdDocument,
  HasPurchasedDocument,
  MyPurchasesDocument,
  MyRecipesDocument,
  RecipeByIdDocument,
  RecipeListDocument,
  RecipesByIdsDocument,
  type Recipes_Bool_Exp,
} from '@/gql/graphql'
import { toCategory, toCreator, toRecipe, toSummary } from './mappers'

export class RepositoryError extends Error {
  constructor(message: string, options?: { cause?: unknown }) {
    super(message, options)
    this.name = 'RepositoryError'
  }
}

/** `%` and `_` are wildcards in ILIKE; user input must not act as one. */
const escapeLike = (s: string) => s.replace(/[\\%_]/g, (c) => `\\${c}`)

export function toWhere(filter: RecipeFilter): Recipes_Bool_Exp {
  const all: Recipes_Bool_Exp[] = []
  if (filter.query) all.push({ title: { _ilike: `%${escapeLike(filter.query)}%` } })
  if (filter.maxMinutes !== null) all.push({ total_minutes: { _lte: filter.maxMinutes } })
  if (filter.ingredient) all.push({ recipe_ingredients: { name: { _ilike: `%${escapeLike(filter.ingredient)}%` } } })
  if (filter.categorySlug) all.push({ category: { slug: { _eq: filter.categorySlug } } })
  if (filter.ownerId) all.push({ user_id: { _eq: filter.ownerId } })
  for (const tag of filter.tags) all.push({ recipe_tags: { tag: { _eq: tag } } })
  return all.length ? { _and: all } : {}
}

/** RecipeRepository backed by Hasura's GraphQL API (or the mock link, see client.ts). */
export class HasuraRecipeRepository implements RecipeRepository {
  constructor(private readonly client: ApolloClient<unknown>) {}

  /** Runs a query; any failure becomes a RepositoryError (the cause is kept for logs). */
  private async read<D, V extends Record<string, unknown>>(query: TypedDocumentNode<D, V>, variables: V, failure: string): Promise<D> {
    try {
      const { data } = await this.client.query({ query, variables })
      return data
    } catch (cause) {
      throw new RepositoryError(failure, { cause })
    }
  }

  async list(filter: RecipeFilter, options: { limit?: number } = {}): Promise<RecipeSummary[]> {
    const data = await this.read(RecipeListDocument, { where: toWhere(filter), limit: options.limit ?? 24 }, 'Could not load recipes')
    return data.recipes.map(toSummary)
  }

  async get(id: string): Promise<Recipe | null> {
    const numericId = Number(id)
    if (!Number.isInteger(numericId)) return null
    const data = await this.read(RecipeByIdDocument, { id: numericId }, 'Could not load the recipe')
    return data.recipes_by_pk ? toRecipe(data.recipes_by_pk) : null
  }

  async listByIds(ids: readonly string[]): Promise<RecipeSummary[]> {
    const numeric = ids.map(Number).filter(Number.isInteger)
    if (numeric.length === 0) return []
    const data = await this.read(RecipesByIdsDocument, { ids: numeric }, 'Could not load recipes')
    return data.recipes.map(toSummary)
  }

  async listMine(userId: string): Promise<RecipeSummary[]> {
    const data = await this.read(MyRecipesDocument, { userId }, 'Could not load your recipes')
    return data.recipes.map(toSummary)
  }

  async listPurchased(): Promise<RecipeSummary[]> {
    const data = await this.read(MyPurchasesDocument, {}, 'Could not load your purchases')
    return data.purchases.flatMap((p) => (p.recipe ? [toSummary(p.recipe)] : []))
  }

  async hasPurchased(recipeId: string): Promise<boolean> {
    const id = Number(recipeId)
    if (!Number.isInteger(id)) return false
    const data = await this.read(HasPurchasedDocument, { recipeId: id }, 'Could not check your purchase')
    return data.purchases.length > 0
  }

  async listCategories(): Promise<Category[]> {
    const data = await this.read(CategoriesDocument, {}, 'Could not load categories')
    return data.categories.map(toCategory)
  }

  async getCategory(slug: string): Promise<Category | null> {
    const data = await this.read(CategoryBySlugDocument, { slug }, 'Could not load the category')
    return data.categories[0] ? toCategory(data.categories[0]) : null
  }

  async getCreator(id: string): Promise<Creator | null> {
    // A malformed id would be a GraphQL validation error, not "not found".
    if (!/^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$/i.test(id)) return null
    const data = await this.read(CreatorByIdDocument, { id }, 'Could not load the author')
    return data.users_by_pk ? toCreator(data.users_by_pk) : null
  }
}
