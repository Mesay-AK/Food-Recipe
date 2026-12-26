import { isStars, validateComment, type Comment, type RecipeSocial } from '@/domain/social'
import type { RecipeSummary } from '@/domain/recipe'
import type { SocialRepository } from './ports'

/** Raised for input the server would refuse anyway; the message is fit to show. */
export class SocialInputError extends Error {
  constructor(message: string) {
    super(message)
    this.name = 'SocialInputError'
  }
}

/** The social use cases. Whether the reader is signed in is the UI's concern; the server enforces it. */
export class SocialService {
  constructor(private readonly repo: SocialRepository) {}

  state(recipeId: string): Promise<RecipeSocial> {
    return this.repo.state(recipeId)
  }

  setLiked(recipeId: string, on: boolean) {
    return this.repo.setLiked(recipeId, on)
  }

  setBookmarked(recipeId: string, on: boolean) {
    return this.repo.setBookmarked(recipeId, on)
  }

  rate(recipeId: string, stars: number) {
    if (!isStars(stars)) return Promise.reject(new SocialInputError('Choose 1 to 5 stars'))
    return this.repo.rate(recipeId, stars)
  }

  comments(recipeId: string): Promise<Comment[]> {
    return this.repo.comments(recipeId)
  }

  addComment(recipeId: string, body: string): Promise<Comment> {
    const problem = validateComment(body)
    if (problem) return Promise.reject(new SocialInputError(problem))
    return this.repo.addComment(recipeId, body.trim())
  }

  deleteComment(commentId: string) {
    return this.repo.deleteComment(commentId)
  }

  bookmarkedIds(): Promise<string[]> {
    return this.repo.bookmarkedIds()
  }

  bookmarkedRecipes(): Promise<RecipeSummary[]> {
    return this.repo.bookmarkedRecipes()
  }
}
