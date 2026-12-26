import type { Comment, RecipeSocial } from '@/domain/social'
import type { Category, Creator } from '@/domain/catalogue'
import type { RecipeFilter } from '@/domain/filters'
import type { RecipeInput } from '@/domain/recipeDraft'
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

export interface PublishedRecipe {
  id: string
  title: string
}

/** Write side of recipes. */
export interface RecipePublisher {
  /** Creates the recipe with its ingredients, steps and tags, then uploads the photos (the first becomes the cover). */
  create(input: RecipeInput, images: File[]): Promise<PublishedRecipe>
  /** Replaces the recipe's fields, ingredients, steps and tags in one step. Photos are managed separately. */
  update(id: string, input: RecipeInput): Promise<void>
  /** Deletes the recipe and its photos. Refused once someone has bought it. */
  remove(id: string): Promise<void>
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

/** Likes, bookmarks, ratings and comments: stored in the database through Hasura. */
export interface SocialRepository {
  /** Counts for everyone; the "mine" fields are false/null when nobody is signed in. */
  state(recipeId: string): Promise<RecipeSocial>
  setLiked(recipeId: string, on: boolean): Promise<void>
  setBookmarked(recipeId: string, on: boolean): Promise<void>
  /** Creates or replaces the signed-in user's rating. */
  rate(recipeId: string, stars: number): Promise<void>
  comments(recipeId: string): Promise<Comment[]>
  addComment(recipeId: string, body: string): Promise<Comment>
  deleteComment(commentId: string): Promise<void>
  /** Ids of the signed-in user's bookmarks, newest first. */
  bookmarkedIds(): Promise<string[]>
  bookmarkedRecipes(): Promise<RecipeSummary[]>
}
