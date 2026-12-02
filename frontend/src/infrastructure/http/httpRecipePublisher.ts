import type { PublishedRecipe, PublishInput, RecipePublisher } from '@/application/ports'
import type { ApiClient } from './apiClient'

export class HttpRecipePublisher implements RecipePublisher {
  constructor(private readonly http: ApiClient) {}

  async create(input: PublishInput): Promise<PublishedRecipe> {
    const form = new FormData()
    form.set('title', input.title.trim())
    form.set('description', input.description.trim())
    for (const file of input.images) form.append('images', file)
    const res = await this.http.request<{ recipe: { id: number; title: string } }>('POST', '/recipes', { form })
    return { id: String(res.recipe.id), title: res.recipe.title }
  }

  deleteImage(recipeId: string, imageId: string): Promise<void> {
    return this.http.request('DELETE', `/recipes/${enc(recipeId)}/images/${enc(imageId)}`)
  }

  setFeaturedImage(recipeId: string, imageId: string): Promise<void> {
    return this.http.request('PUT', `/recipes/${enc(recipeId)}/images/${enc(imageId)}/featured`)
  }
}

const enc = encodeURIComponent
