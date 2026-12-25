import type { RecipeSummary } from './recipe'

/** A recipe qualifies as "quick" at or under this many minutes. */
export const QUICK_MINUTES = 30

export interface RecipeFilter {
  /** Free-text search over the title. */
  query: string
  /** Every one of these tags must be present. */
  tags: string[]
  maxMinutes: number | null
  /** Part of an ingredient name, e.g. "lentil". Premium recipes hide their ingredients, so they never match. */
  ingredient: string
  categorySlug: string | null
  /** Only recipes by this author (user id). */
  ownerId: string | null
}

export const emptyFilter = (): RecipeFilter => ({ query: '', tags: [], maxMinutes: null, ingredient: '', categorySlug: null, ownerId: null })

/** The "ready in" choices of the browse page. */
export const TIME_OPTIONS: readonly { value: number | null; label: string }[] = [
  { value: null, label: 'Any time' },
  { value: 15, label: 'Up to 15 min' },
  { value: 30, label: 'Up to 30 min' },
  { value: 60, label: 'Up to 1 hour' },
]

export interface FilterOption {
  id: string
  label: string
  /** Tag the option requires, if it is a tag filter. */
  tag?: string
  maxMinutes?: number
}

/** The pills shown on the home page. */
export const FILTER_OPTIONS: readonly FilterOption[] = [
  { id: 'vegan', label: 'Vegan', tag: 'vegan' },
  { id: 'quick', label: `Under ${QUICK_MINUTES} mins`, maxMinutes: QUICK_MINUTES },
  { id: 'spicy', label: 'Spicy', tag: 'spicy' },
  { id: 'vegetarian', label: 'Vegetarian', tag: 'vegetarian' },
  { id: 'gluten-free', label: 'Gluten-free', tag: 'gluten-free' },
  { id: 'dessert', label: 'Dessert', tag: 'dessert' },
]

/** Combines the selected pills (and a search string) into one filter. */
export function filterFromSelection(
  selectedIds: readonly string[],
  query = '',
  extra: { maxMinutes?: number | null; ingredient?: string; categorySlug?: string | null } = {},
): RecipeFilter {
  const filter = emptyFilter()
  filter.query = query.trim()
  filter.ingredient = (extra.ingredient ?? '').trim()
  filter.categorySlug = extra.categorySlug || null
  filter.maxMinutes = extra.maxMinutes ?? null
  for (const option of FILTER_OPTIONS) {
    if (!selectedIds.includes(option.id)) continue
    if (option.tag) filter.tags.push(option.tag)
    if (option.maxMinutes !== undefined) {
      filter.maxMinutes = Math.min(filter.maxMinutes ?? Infinity, option.maxMinutes)
    }
  }
  return filter
}

export function isEmptyFilter(f: RecipeFilter): boolean {
  return (
    f.query === '' && f.tags.length === 0 && f.maxMinutes === null && f.ingredient === '' && f.categorySlug === null && f.ownerId === null
  )
}

/** Client-side equivalent of the server filter; used by the mock data source. */
export function matchesFilter(r: RecipeSummary, f: RecipeFilter): boolean {
  if (f.query && !r.title.toLowerCase().includes(f.query.toLowerCase())) return false
  if (f.maxMinutes !== null && r.totalMinutes > f.maxMinutes) return false
  if (f.categorySlug !== null && r.category?.slug !== f.categorySlug) return false
  if (f.ownerId !== null && r.ownerId !== f.ownerId) return false
  return f.tags.every((t) => r.tags.includes(t))
}
