import { hasErrors, toInput, validateDraft, type DraftErrors, type RecipeDraft } from '@/domain/recipeDraft'
import { validateImages } from '@/domain/rules'
import type { PublishedRecipe, RecipePublisher } from './ports'

export class ValidationError extends Error {
  constructor(
    readonly errors: DraftErrors,
    /** Problem with the photos, if any (only when creating). */
    readonly images: string = '',
  ) {
    super('Some fields need attention')
    this.name = 'ValidationError'
  }
}

/** Publishing and managing recipes: validate locally, then hand over to the API. */
export class PublishingService {
  constructor(private readonly publisher: RecipePublisher) {}

  /** Errors for the form, without sending anything. */
  check(draft: RecipeDraft, images?: readonly File[]): ValidationError | null {
    const errors = validateDraft(draft)
    const imageError = images ? (validateImages(images) ?? '') : ''
    return hasErrors(errors) || imageError ? new ValidationError(errors, imageError) : null
  }

  publish(draft: RecipeDraft, images: File[]): Promise<PublishedRecipe> {
    const invalid = this.check(draft, images)
    if (invalid) return Promise.reject(invalid)
    return this.publisher.create(toInput(draft), images)
  }

  update(id: string, draft: RecipeDraft): Promise<void> {
    const invalid = this.check(draft)
    if (invalid) return Promise.reject(invalid)
    return this.publisher.update(id, toInput(draft))
  }

  remove(id: string): Promise<void> {
    return this.publisher.remove(id)
  }

  deleteImage(recipeId: string, imageId: string) {
    return this.publisher.deleteImage(recipeId, imageId)
  }

  setCover(recipeId: string, imageId: string) {
    return this.publisher.setFeaturedImage(recipeId, imageId)
  }
}
