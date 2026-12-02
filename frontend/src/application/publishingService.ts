import { validateDescription, validateImages, validateTitle } from '@/domain/rules'
import type { PublishedRecipe, PublishInput, RecipePublisher } from './ports'

export class ValidationError extends Error {
  constructor(readonly fields: Partial<Record<'title' | 'description' | 'images', string>>) {
    super('Some fields need attention')
    this.name = 'ValidationError'
  }
}

/** Publishing and managing recipes: validate locally, then hand over to the API. */
export class PublishingService {
  constructor(private readonly publisher: RecipePublisher) {}

  /** Field errors for the form, without sending anything. Empty when the input is fine. */
  check(input: PublishInput): ValidationError['fields'] {
    const fields: ValidationError['fields'] = {}
    const title = validateTitle(input.title)
    const description = validateDescription(input.description)
    const images = validateImages(input.images)
    if (title) fields.title = title
    if (description) fields.description = description
    if (images) fields.images = images
    return fields
  }

  publish(input: PublishInput): Promise<PublishedRecipe> {
    const fields = this.check(input)
    if (Object.keys(fields).length > 0) return Promise.reject(new ValidationError(fields))
    return this.publisher.create(input)
  }

  deleteImage(recipeId: string, imageId: string) {
    return this.publisher.deleteImage(recipeId, imageId)
  }

  setCover(recipeId: string, imageId: string) {
    return this.publisher.setFeaturedImage(recipeId, imageId)
  }
}
