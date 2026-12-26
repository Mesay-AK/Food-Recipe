import type { ApolloClient } from '@apollo/client/core'
import type { SocialRepository } from '@/application/ports'
import type { RecipeSummary } from '@/domain/recipe'
import type { Comment, RecipeSocial } from '@/domain/social'
import {
  AddCommentDocument,
  BookmarkRecipeDocument,
  DeleteCommentDocument,
  LikeRecipeDocument,
  MyBookmarkIdsDocument,
  MyBookmarksDocument,
  RateRecipeDocument,
  RecipeCommentsDocument,
  RecipeSocialStateDocument,
  UnbookmarkRecipeDocument,
  UnlikeRecipeDocument,
  type CommentFieldsFragment,
} from '@/gql/graphql'
import { run } from './apiError'
import { toSummary } from './mappers'

const toComment = (row: CommentFieldsFragment): Comment => ({
  id: String(row.id),
  body: row.body,
  createdAt: row.created_at,
  authorId: row.user_id,
  authorName: row.author.name,
})

/** SocialRepository over Hasura GraphQL. Writes are limited to the caller's own rows by permissions. */
export class HasuraSocialRepository implements SocialRepository {
  constructor(private readonly client: ApolloClient<unknown>) {}

  async state(recipeId: string): Promise<RecipeSocial> {
    const { data } = await run(() => this.client.query({ query: RecipeSocialStateDocument, variables: { id: Number(recipeId) } }))
    const r = data.recipes_by_pk
    return {
      likeCount: r?.like_count ?? 0,
      commentCount: r?.comment_count ?? 0,
      liked: r?.is_liked_by_me ?? false,
      bookmarked: r?.is_bookmarked_by_me ?? false,
      myRating: r?.my_rating ?? null,
    }
  }

  async setLiked(recipeId: string, on: boolean): Promise<void> {
    const variables = { recipeId: Number(recipeId) }
    await run(() => this.client.mutate({ mutation: on ? LikeRecipeDocument : UnlikeRecipeDocument, variables }))
  }

  async setBookmarked(recipeId: string, on: boolean): Promise<void> {
    const variables = { recipeId: Number(recipeId) }
    await run(() => this.client.mutate({ mutation: on ? BookmarkRecipeDocument : UnbookmarkRecipeDocument, variables }))
  }

  async rate(recipeId: string, stars: number): Promise<void> {
    await run(() => this.client.mutate({ mutation: RateRecipeDocument, variables: { recipeId: Number(recipeId), rating: stars } }))
  }

  async comments(recipeId: string): Promise<Comment[]> {
    const { data } = await run(() => this.client.query({ query: RecipeCommentsDocument, variables: { recipeId: Number(recipeId) } }))
    return data.comments.map(toComment)
  }

  async addComment(recipeId: string, body: string): Promise<Comment> {
    const res = await run(() => this.client.mutate({ mutation: AddCommentDocument, variables: { recipeId: Number(recipeId), body } }))
    if (!res.data?.insert_comments_one) throw new Error('the server did not return the comment')
    return toComment(res.data.insert_comments_one)
  }

  async deleteComment(commentId: string): Promise<void> {
    await run(() => this.client.mutate({ mutation: DeleteCommentDocument, variables: { id: Number(commentId) } }))
  }

  async bookmarkedIds(): Promise<string[]> {
    const { data } = await run(() => this.client.query({ query: MyBookmarkIdsDocument }))
    return data.bookmarks.map((b) => String(b.recipe_id))
  }

  async bookmarkedRecipes(): Promise<RecipeSummary[]> {
    const { data } = await run(() => this.client.query({ query: MyBookmarksDocument }))
    return data.bookmarks.map((b) => toSummary(b.recipe!))
  }
}
