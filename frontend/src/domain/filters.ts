import type { RecipeSummary } from './recipe'

/** A recipe qualifies as "quick" at or under this many minutes. */
export const QUICK_MINUTES = 30

export interface RecipeFilter {
  /** Free-text search over the title. */
  query: string
  /** Every one of these tags must be present. */
  tags: string[]
  maxMinutes: number | null
}

export const emptyFilter = (): RecipeFilter => ({ query: '', tags: [], maxMinutes: null })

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
export function filterFromSelection(selectedIds: readonly string[], query = ''): RecipeFilter {
  const filter = emptyFilter()
  filter.query = query.trim()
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
  return f.query === '' && f.tags.length === 0 && f.maxMinutes === null
}

/** Client-side equivalent of the server filter; used by the mock data source. */
export function matchesFilter(r: RecipeSummary, f: RecipeFilter): boolean {
  if (f.query && !r.title.toLowerCase().includes(f.query.toLowerCase())) return false
  if (f.maxMinutes !== null && r.totalMinutes > f.maxMinutes) return false
  return f.tags.every((t) => r.tags.includes(t))
}
