import type { CategoriesQuery, CreatorByIdQuery, RecipeByIdQuery, RecipeListQuery } from '@/gql/graphql'
import type { Category, Creator } from '@/domain/catalogue'
import type { Difficulty, Ingredient, Recipe, RecipeImage, RecipeSummary, Step } from '@/domain/recipe'
import { placeholderImage } from '@/infrastructure/mock/placeholder'

// Translation between the GraphQL (Hasura) shapes and the domain model. This is the only
// place that knows snake_case column names; a schema change lands here and nowhere else.

type SummaryRow = RecipeListQuery['recipes'][number]
type DetailRow = NonNullable<RecipeByIdQuery['recipes_by_pk']>

/** Hasura serialises `numeric` as a number or a string depending on its configuration. */
export function toNumber(value: number | string | null | undefined): number | null {
  if (value === null || value === undefined || value === '') return null
  const n = typeof value === 'number' ? value : Number(value)
  return Number.isFinite(n) ? n : null
}

const DIFFICULTIES: readonly Difficulty[] = ['easy', 'medium', 'hard']
const toDifficulty = (v: string): Difficulty =>
  (DIFFICULTIES as readonly string[]).includes(v) ? (v as Difficulty) : 'medium'

export function toSummary(row: SummaryRow): RecipeSummary {
  const featured = row.recipe_images.find((i) => i.is_featured) ?? row.recipe_images[0]
  return {
    id: String(row.id),
    ownerId: row.user_id,
    authorName: row.author.name,
    category: row.category ? { id: String(row.category.id), name: row.category.name, slug: row.category.slug } : null,
    title: row.title,
    description: row.description ?? '',
    imageUrl: featured?.image_url ?? placeholderImage(row.title, '🍽️'),
    prepMinutes: row.prep_minutes,
    cookMinutes: row.cook_minutes,
    // A generated column: Hasura types it as nullable even though it is always set.
    totalMinutes: row.total_minutes ?? row.prep_minutes + row.cook_minutes,
    servings: row.servings,
    calories: row.calories ?? null,
    difficulty: toDifficulty(row.difficulty),
    rating: toNumber(row.rating_average),
    ratingCount: row.rating_count,
    tags: row.recipe_tags.map((t) => t.tag),
    price: toNumber(row.price),
  }
}

export function toRecipe(row: DetailRow): Recipe {
  const ingredients: Ingredient[] = row.recipe_ingredients.map((i) => ({
    id: String(i.id),
    name: i.name,
    quantity: toNumber(i.quantity),
    unit: i.unit ?? null,
    note: i.note ?? null,
  }))
  const steps: Step[] = row.recipe_steps.map((s) => ({
    position: s.position,
    instruction: s.instruction,
    durationMinutes: s.duration_minutes ?? null,
  }))
  const images: RecipeImage[] = row.recipe_images.map((i) => ({ id: String(i.id), url: i.image_url, isFeatured: i.is_featured }))
  return { ...toSummary(row), images, ingredients, steps }
}

export function toCategory(row: CategoriesQuery['categories'][number]): Category {
  return {
    id: String(row.id),
    name: row.name,
    slug: row.slug,
    description: row.description ?? '',
    recipeCount: row.recipes_aggregate.aggregate?.count ?? 0,
  }
}

export function toCreator(row: NonNullable<CreatorByIdQuery['users_by_pk']>): Creator {
  return { id: row.id, name: row.name, recipeCount: toNumber(row.recipe_count) ?? 0 }
}
