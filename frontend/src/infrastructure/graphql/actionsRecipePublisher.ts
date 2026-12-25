import type { ApolloClient } from '@apollo/client/core'
import type { PublishedRecipe, PublishInput, RecipePublisher } from '@/application/ports'
import {
  CreateRecipeDocument,
  DeleteRecipeDocument,
  DeleteRecipeImageDocument,
  SetFeaturedImageDocument,
  UploadRecipeImageDocument,
} from '@/gql/graphql'
import { run } from './apiError'

/**
 * RecipePublisher over GraphQL: the recipe row is created with an ordinary mutation (Hasura
 * permissions make the signed-in user the author), and each photo goes through the
 * upload_recipe_image action, because only the Go service holds the Cloudinary secret.
 */
export class ActionsRecipePublisher implements RecipePublisher {
  constructor(private readonly client: ApolloClient<unknown>) {}

  async create(input: PublishInput): Promise<PublishedRecipe> {
    const created = await run(() =>
      this.client.mutate({ mutation: CreateRecipeDocument, variables: { title: input.title.trim(), description: input.description.trim() } }),
    )
    const recipe = created.data?.insert_recipes_one
    if (!recipe) throw new Error('the server did not return the new recipe')

    // Photos are uploaded one after another so the first one becomes the cover. If one fails,
    // undo everything, including the files already stored, rather than leave half a recipe.
    const uploaded: number[] = []
    try {
      for (const file of input.images) {
        const content = await toBase64(file)
        const res = await run(() =>
          this.client.mutate({
            mutation: UploadRecipeImageDocument,
            variables: { recipeId: recipe.id, filename: file.name, content },
          }),
        )
        const image = res.data?.upload_recipe_image
        if (image) uploaded.push(image.id)
      }
    } catch (e) {
      await this.rollback(recipe.id, uploaded)
      throw e
    }
    return { id: String(recipe.id), title: recipe.title }
  }

  deleteImage(recipeId: string, imageId: string): Promise<void> {
    return run(() =>
      this.client.mutate({ mutation: DeleteRecipeImageDocument, variables: { recipeId: Number(recipeId), imageId: Number(imageId) } }),
    ).then(() => undefined)
  }

  setFeaturedImage(_recipeId: string, imageId: string): Promise<void> {
    // The database keeps exactly one cover, so marking this one is enough.
    return run(() => this.client.mutate({ mutation: SetFeaturedImageDocument, variables: { imageId: Number(imageId) } })).then(() => undefined)
  }

  private async rollback(recipeId: number, imageIds: number[]): Promise<void> {
    for (const imageId of imageIds) {
      await this.client.mutate({ mutation: DeleteRecipeImageDocument, variables: { recipeId, imageId } }).catch(() => undefined)
    }
    await this.client.mutate({ mutation: DeleteRecipeDocument, variables: { id: recipeId } }).catch(() => undefined)
  }
}

/** The file's bytes as base64 (GraphQL carries JSON, not files). */
export async function toBase64(file: Blob): Promise<string> {
  const bytes = new Uint8Array(await file.arrayBuffer())
  let binary = ''
  const chunk = 0x8000 // keep each String.fromCharCode call small
  for (let i = 0; i < bytes.length; i += chunk) binary += String.fromCharCode(...bytes.subarray(i, i + chunk))
  return btoa(binary)
}
