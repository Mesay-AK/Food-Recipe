import type { Client } from '@urql/vue'
import type { RecipeRepository } from '@/application/ports'
import type { RecipeFilter } from '@/domain/filters'
import type { Recipe, RecipeSummary } from '@/domain/recipe'
import {
  HasPurchasedDocument,
  MyPurchasesDocument,
  MyRecipesDocument,
  RecipeByIdDocument,
  RecipeListDocument,
  RecipesByIdsDocument,
  type Recipes_Bool_Exp,
} from '@/gql/graphql'
import { toRecipe, toSummary } from './mappers'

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
  for (const tag of filter.tags) all.push({ recipe_tags: { tag: { _eq: tag } } })
  return all.length ? { _and: all } : {}
}

/** RecipeRepository backed by Hasura's GraphQL API (or the mock exchange, see client.ts). */
export class HasuraRecipeRepository implements RecipeRepository {
  constructor(private readonly client: Client) {}

  async list(filter: RecipeFilter, options: { limit?: number } = {}): Promise<RecipeSummary[]> {
    const result = await this.client
      .query(RecipeListDocument, { where: toWhere(filter), limit: options.limit ?? 24 })
      .toPromise()
    if (result.error) throw new RepositoryError('Could not load recipes', { cause: result.error })
    return (result.data?.recipes ?? []).map(toSummary)
  }

  async get(id: string): Promise<Recipe | null> {
    const numericId = Number(id)
    if (!Number.isInteger(numericId)) return null
    const result = await this.client.query(RecipeByIdDocument, { id: numericId }, { requestPolicy: 'network-only' }).toPromise()
    if (result.error) throw new RepositoryError('Could not load the recipe', { cause: result.error })
    return result.data?.recipes_by_pk ? toRecipe(result.data.recipes_by_pk) : null
  }

  async listByIds(ids: readonly string[]): Promise<RecipeSummary[]> {
    const numeric = ids.map(Number).filter(Number.isInteger)
    if (numeric.length === 0) return []
    const result = await this.client.query(RecipesByIdsDocument, { ids: numeric }).toPromise()
    if (result.error) throw new RepositoryError('Could not load recipes', { cause: result.error })
    return (result.data?.recipes ?? []).map(toSummary)
  }

  async listMine(userId: string): Promise<RecipeSummary[]> {
    const result = await this.client.query(MyRecipesDocument, { userId }, { requestPolicy: 'network-only' }).toPromise()
    if (result.error) throw new RepositoryError('Could not load your recipes', { cause: result.error })
    return (result.data?.recipes ?? []).map(toSummary)
  }

  async listPurchased(): Promise<RecipeSummary[]> {
    const result = await this.client.query(MyPurchasesDocument, {}, { requestPolicy: 'network-only' }).toPromise()
    if (result.error) throw new RepositoryError('Could not load your purchases', { cause: result.error })
    return (result.data?.purchases ?? []).flatMap((p) => (p.recipe ? [toSummary(p.recipe)] : []))
  }

  async hasPurchased(recipeId: string): Promise<boolean> {
    const id = Number(recipeId)
    if (!Number.isInteger(id)) return false
    const result = await this.client.query(HasPurchasedDocument, { recipeId: id }, { requestPolicy: 'network-only' }).toPromise()
    if (result.error) throw new RepositoryError('Could not check your purchase', { cause: result.error })
    return (result.data?.purchases.length ?? 0) > 0
  }
}
