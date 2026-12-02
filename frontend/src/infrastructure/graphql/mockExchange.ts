import { fromValue, delay, mergeMap, pipe, filter } from 'wonka'
import { getOperationName, makeResult, type Exchange, type Operation } from '@urql/vue'
import { MOCK_RECIPES, type RecipeRow } from '@/infrastructure/mock/recipes'

// A urql exchange that answers queries from the sample data instead of the network, so
// the whole UI runs before Hasura has the recipe tables. It understands exactly the
// subset of Hasura's `where`/`order_by` that the documents in src/graphql use.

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
      case 'id':
      case 'user_id':
      case 'title':
      case 'total_minutes':
        return compare(row[key], cond as Comparison)
      default:
        throw new Error(`mock exchange: unsupported filter "${key}"`)
    }
  })
}

const byRating = (a: RecipeRow, b: RecipeRow) =>
  (Number(b.rating_average) || 0) - (Number(a.rating_average) || 0) || b.rating_count - a.rating_count

const handlers: Record<string, (variables: Json) => Json> = {
  RecipeList: (v) => ({
    recipes: MOCK_RECIPES.filter((r) => matchesWhere(r, v.where as Json))
      .sort(byRating)
      .slice(0, (v.limit as number | undefined) ?? 24),
  }),
  RecipesByIds: (v) => ({
    recipes: MOCK_RECIPES.filter((r) => (v.ids as number[]).includes(r.id)),
  }),
  // Nobody is signed in to the sample data, so these are the "nothing yet" answers.
  MyRecipes: (v) => ({ recipes: MOCK_RECIPES.filter((r) => r.user_id === v.userId) }),
  MyPurchases: () => ({ purchases: [] }),
  HasPurchased: () => ({ purchases: [] }),
  RecipeById: (v) => ({ recipes_by_pk: MOCK_RECIPES.find((r) => r.id === v.id) ?? null }),
}

const LATENCY_MS = 120

export function mockExchange(): Exchange {
  return () => (operations$) =>
    pipe(
      operations$,
      filter((op: Operation) => op.kind === 'query'),
      mergeMap((op: Operation) => {
        const name = getOperationName(op.query) ?? ''
        const handler = handlers[name]
        if (!handler) throw new Error(`mock exchange: no sample data for operation "${name}"`)
        return pipe(fromValue(makeResult(op, { data: handler((op.variables ?? {}) as Json) })), delay(LATENCY_MS))
      }),
    )
}
