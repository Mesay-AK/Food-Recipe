import type { Category, Creator } from '@/domain/catalogue'
import type { RecipeFilter } from '@/domain/filters'
import type { PurchaseStatus, Recipe, RecipeSummary } from '@/domain/recipe'
import type { Session } from '@/domain/user'

/**
 * What the application needs from its data sources. The adapters in infrastructure/
 * implement these; nothing above this line knows whether they speak GraphQL, REST, or
 * are test doubles.
 */

/** Read side: recipes live in Hasura. */
export interface RecipeRepository {
  list(filter: RecipeFilter, options?: { limit?: number }): Promise<RecipeSummary[]>
  /** Resolves to null when there is no such recipe. */
  get(id: string): Promise<Recipe | null>
  listByIds(ids: readonly string[]): Promise<RecipeSummary[]>
  /** The signed-in user's own recipes. */
  listMine(userId: string): Promise<RecipeSummary[]>
  /** Recipes the signed-in user has bought. */
  listPurchased(): Promise<RecipeSummary[]>
  hasPurchased(recipeId: string): Promise<boolean>
  listCategories(): Promise<Category[]>
  /** Resolves to null when there is no such category. */
  getCategory(slug: string): Promise<Category | null>
  getCreator(id: string): Promise<Creator | null>
}

/** Accounts and sessions: the Go API. */
export interface AuthGateway {
  register(input: { name: string; email: string; password: string }): Promise<void>
  /** Starts a session; the refresh token travels in an HttpOnly cookie. */
  login(email: string, password: string): Promise<Session>
  /** Uses the refresh cookie. Rotates it. Throws when there is no valid session. */
  refresh(): Promise<Session>
  logout(): Promise<void>
  forgotPassword(email: string): Promise<void>
  resetPassword(token: string, password: string): Promise<void>
}

export interface PublishInput {
  title: string
  description: string
  /** The first one becomes the cover. */
  images: File[]
}

export interface PublishedRecipe {
  id: string
  title: string
}

/** Write side of recipes: the Go API. */
export interface RecipePublisher {
  create(input: PublishInput): Promise<PublishedRecipe>
  deleteImage(recipeId: string, imageId: string): Promise<void>
  setFeaturedImage(recipeId: string, imageId: string): Promise<void>
}

export interface StartedPayment {
  checkoutUrl: string
  txRef: string
}

export interface PaymentGateway {
  start(recipeId: string): Promise<StartedPayment>
  verify(txRef: string): Promise<PurchaseStatus>
}
