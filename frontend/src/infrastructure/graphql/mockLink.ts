import { ApolloLink, Observable } from '@apollo/client/core'
import { MOCK_AUTHORS, MOCK_CATEGORIES, MOCK_RECIPES, type RecipeRow } from '@/infrastructure/mock/recipes'

// An Apollo link that answers queries from the sample data instead of the network, so the UI
// runs before Hasura has any recipes. It understands exactly the subset of Hasura's
// `where`/`order_by` that the documents in src/graphql use. Operations it has no sample data
// for (the login/upload/payment actions, ...) go on to the real network.

type Json = Record<string, unknown>
type Comparison = { _eq?: unknown; _in?: unknown[]; _ilike?: string; _lte?: number; _gte?: number }

function compare(value: unknown, c: Comparison): boolean {
  if (c._eq !== undefined && value !== c._eq) return false
  if (c._in !== undefined && !c._in.includes(value)) return false
  if (c._lte !== undefined && !(Number(value) <= c._lte)) return false
  if (c._gte !== undefined && !(Number(value) >= c._gte)) return false
  if (c._ilike !== undefined) {
    const pattern = c._ilike
      .split('')
      .reduce<string[]>((acc, ch, i, all) => {
        if (ch === '\\' && i + 1 < all.length) return acc // escape marker; next char is literal
        const escaped = i > 0 && all[i - 1] === '\\'
        if (!escaped && ch === '%') acc.push('.*')
        else if (!escaped && ch === '_') acc.push('.')
        else acc.push(ch.replace(/[.*+?^${}()|[\]\\]/g, '\\$&'))
        return acc
      }, [])
      .join('')
    if (!new RegExp(`^${pattern}$`, 'i').test(String(value))) return false
  }
  return true
}

export function matchesWhere(row: RecipeRow, where: Json | null | undefined): boolean {
  if (!where) return true
  return Object.entries(where).every(([key, cond]) => {
    switch (key) {
      case '_and':
        return (cond as Json[]).every((w) => matchesWhere(row, w))
      case '_or':
        return (cond as Json[]).some((w) => matchesWhere(row, w))
      case 'recipe_tags':
        return row.recipe_tags.some((t) => compare(t.tag, (cond as { tag: Comparison }).tag))
      case 'recipe_ingredients':
        return row.recipe_ingredients.some((i) => compare(i.name, (cond as { name: Comparison }).name))
      case 'category':
        return !!row.category && compare(row.category.slug, (cond as { slug: Comparison }).slug)
      case 'id':
      case 'user_id':
      case 'title':
      case 'total_minutes':
        return compare(row[key], cond as Comparison)
      default:
        throw new Error(`mock link: unsupported filter "${key}"`)
    }
  })
}

const byRating = (a: RecipeRow, b: RecipeRow) =>
  (Number(b.rating_average) || 0) - (Number(a.rating_average) || 0) || b.rating_count - a.rating_count

const withCount = (c: (typeof MOCK_CATEGORIES)[number]) => ({
  ...c,
  recipes_aggregate: { aggregate: { count: MOCK_RECIPES.filter((r) => r.category?.id === c.id).length } },
})

const handlers: Record<string, (variables: Json) => Json> = {
  RecipeList: (v) => ({
    recipes: MOCK_RECIPES.filter((r) => matchesWhere(r, v.where as Json))
      .sort(byRating)
      .slice(0, (v.limit as number | undefined) ?? 24),
  }),
  // Nobody is signed in to the sample data, so these are the "nothing yet" answers.
  MyRecipes: (v) => ({ recipes: MOCK_RECIPES.filter((r) => r.user_id === v.userId) }),
  MyPurchases: () => ({ purchases: [] }),
  HasPurchased: () => ({ purchases: [] }),
  // Nobody is signed in to the sample data: everyone's counts are zero and there is nothing of "mine".
  RecipeSocialState: (v) => ({
    recipes_by_pk: MOCK_RECIPES.some((r) => r.id === v.id)
      ? { id: v.id, like_count: 0, comment_count: 0, is_liked_by_me: false, is_bookmarked_by_me: false, my_rating: null }
      : null,
  }),
  RecipeComments: () => ({ comments: [] }),
  MyBookmarkIds: () => ({ bookmarks: [] }),
  MyBookmarks: () => ({ bookmarks: [] }),
  Categories: () => ({ categories: MOCK_CATEGORIES.map(withCount) }),
  CategoryBySlug: (v) => ({ categories: MOCK_CATEGORIES.filter((c) => c.slug === v.slug).map(withCount) }),
  CreatorById: (v) => {
    const author = MOCK_AUTHORS.find((a) => a.id === v.id)
    return { users_by_pk: author ? { ...author, recipe_count: MOCK_RECIPES.filter((r) => r.user_id === author.id).length } : null }
  },
  RecipeById: (v) => ({ recipes_by_pk: MOCK_RECIPES.find((r) => r.id === v.id) ?? null }),
}

// A real server tags every object with its type; Apollo needs that to apply fragments. The sample
// data has no tags, so they are added here from the field each object sits under.
const TYPE_OF_FIELD: Record<string, string> = {
  recipes: 'recipes',
  recipes_by_pk: 'recipes',
  recipe: 'recipes',
  recipe_images: 'recipe_images',
  recipe_tags: 'recipe_tags',
  recipe_ingredients: 'recipe_ingredients',
  recipe_steps: 'recipe_steps',
  purchases: 'purchases',
  categories: 'categories',
  comments: 'comments',
  bookmarks: 'bookmarks',
  category: 'categories',
  author: 'users',
  users_by_pk: 'users',
  recipes_aggregate: 'recipes_aggregate',
  aggregate: 'recipes_aggregate_fields',
}

export function withTypenames(value: unknown, type?: string): unknown {
  if (Array.isArray(value)) return value.map((v) => withTypenames(v, type))
  if (value === null || typeof value !== 'object') return value
  const out: Record<string, unknown> = type ? { __typename: type } : {}
  for (const [key, child] of Object.entries(value)) out[key] = withTypenames(child, TYPE_OF_FIELD[key])
  return out
}

const LATENCY_MS = 120

export function mockLink(): ApolloLink {
  return new ApolloLink((operation, forward) => {
    const handler = handlers[operation.operationName]
    if (!handler) return forward(operation)
    return new Observable((observer) => {
      const timer = setTimeout(() => {
        try {
          observer.next({ data: withTypenames(handler((operation.variables ?? {}) as Json)) as Json })
          observer.complete()
        } catch (e) {
          observer.error(e)
        }
      }, LATENCY_MS)
      return () => clearTimeout(timer)
    })
  })
}
