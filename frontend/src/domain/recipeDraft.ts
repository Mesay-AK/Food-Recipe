import type { Difficulty, Recipe } from './recipe'
import { DESCRIPTION_MAX, TITLE_MAX, validateDescription, validateTitle, type Rule } from './rules'

// What the recipe editor works with. Everything a person types is text, so the draft holds
// strings; `toInput` turns a draft that passed `validateDraft` into real numbers for the API.

export const MAX_INGREDIENTS = 60
export const MAX_STEPS = 60
export const MAX_TAGS = 10
export const INGREDIENT_NAME_MAX = 200
export const UNIT_MAX = 30
export const NOTE_MAX = 200
export const INSTRUCTION_MAX = 2000
export const MAX_MINUTES = 24 * 60
export const MAX_SERVINGS = 100
export const MAX_PRICE = 100_000
export const TAG_MAX = 30

export const DIFFICULTIES: readonly Difficulty[] = ['easy', 'medium', 'hard']

export interface IngredientRow {
  /** Identity of the row in the editor (for keyed rendering and error lookup); never sent anywhere. */
  key: string
  name: string
  quantity: string
  unit: string
  note: string
}

export interface StepRow {
  key: string
  instruction: string
  minutes: string
}

export interface RecipeDraft {
  title: string
  description: string
  /** Category id, or '' for none. */
  categoryId: string
  prepMinutes: string
  cookMinutes: string
  servings: string
  difficulty: Difficulty
  /** In ETB; '' means free. */
  price: string
  /** Comma-separated, e.g. "vegan, quick". */
  tags: string
  ingredients: IngredientRow[]
  steps: StepRow[]
}

export interface RecipeInput {
  title: string
  description: string
  categoryId: number | null
  prepMinutes: number
  cookMinutes: number
  servings: number
  difficulty: Difficulty
  price: number | null
  tags: string[]
  ingredients: { name: string; quantity: number | null; unit: string | null; note: string | null }[]
  steps: { instruction: string; durationMinutes: number | null }[]
}

let counter = 0
const nextKey = () => `row-${++counter}`

export const blankIngredient = (): IngredientRow => ({ key: nextKey(), name: '', quantity: '', unit: '', note: '' })
export const blankStep = (): StepRow => ({ key: nextKey(), instruction: '', minutes: '' })

export function emptyDraft(): RecipeDraft {
  return {
    title: '',
    description: '',
    categoryId: '',
    prepMinutes: '15',
    cookMinutes: '15',
    servings: '4',
    difficulty: 'easy',
    price: '',
    tags: '',
    ingredients: [blankIngredient()],
    steps: [blankStep()],
  }
}

/** Fills the editor from an existing recipe. */
export function draftFromRecipe(r: Recipe): RecipeDraft {
  return {
    title: r.title,
    description: r.description,
    categoryId: r.category?.id ?? '',
    prepMinutes: String(r.prepMinutes),
    cookMinutes: String(r.cookMinutes),
    servings: String(r.servings),
    difficulty: r.difficulty,
    price: r.price ? String(r.price) : '',
    tags: r.tags.join(', '),
    ingredients: r.ingredients.length
      ? r.ingredients.map((i) => ({
          key: nextKey(),
          name: i.name,
          quantity: i.quantity === null ? '' : String(i.quantity),
          unit: i.unit ?? '',
          note: i.note ?? '',
        }))
      : [blankIngredient()],
    steps: r.steps.length
      ? r.steps.map((s) => ({ key: nextKey(), instruction: s.instruction, minutes: s.durationMinutes === null ? '' : String(s.durationMinutes) }))
      : [blankStep()],
  }
}

// ---- field rules (each returns an error message or null) ----

const isWhole = (s: string) => /^\d+$/.test(s.trim())

export function validateMinutes(label: string, value: string): Rule {
  if (!isWhole(value)) return `${label} must be a whole number of minutes`
  return Number(value) <= MAX_MINUTES ? null : `${label} can be at most ${MAX_MINUTES} minutes`
}

export function validateServings(value: string): Rule {
  if (!isWhole(value) || Number(value) < 1) return 'Servings must be at least 1'
  return Number(value) <= MAX_SERVINGS ? null : `Servings can be at most ${MAX_SERVINGS}`
}

export function validatePrice(value: string): Rule {
  const v = value.trim()
  if (v === '') return null
  if (!/^\d+(\.\d{1,2})?$/.test(v)) return 'Enter a price like 150 or 99.50, or leave it empty for a free recipe'
  return Number(v) <= MAX_PRICE ? null : `Price can be at most ${MAX_PRICE} ETB`
}

/** "Vegan, Quick meals" -> ["vegan", "quick-meals"]; duplicates and blanks dropped. */
export function parseTags(value: string): string[] {
  const tags = value
    .split(',')
    .map((t) =>
      t
        .trim()
        .toLowerCase()
        .replace(/[^a-z0-9]+/g, '-')
        .replace(/^-+|-+$/g, ''),
    )
    .filter(Boolean)
  return [...new Set(tags)]
}

export function validateTags(value: string): Rule {
  const tags = parseTags(value)
  if (tags.length > MAX_TAGS) return `Use at most ${MAX_TAGS} tags`
  return tags.some((t) => t.length > TAG_MAX) ? `Each tag can be at most ${TAG_MAX} characters` : null
}

// ---- rows ----

const isBlank = (...values: string[]) => values.every((v) => v.trim() === '')

/** Rows the person actually filled in; an untouched row is ignored rather than an error. */
export const filledIngredients = (rows: readonly IngredientRow[]) => rows.filter((r) => !isBlank(r.name, r.quantity, r.unit, r.note))
export const filledSteps = (rows: readonly StepRow[]) => rows.filter((r) => !isBlank(r.instruction, r.minutes))

export function validateIngredient(row: IngredientRow): Rule {
  const name = row.name.trim()
  if (!name) return 'Name this ingredient'
  if ([...name].length > INGREDIENT_NAME_MAX) return `Name is too long (max ${INGREDIENT_NAME_MAX} characters)`
  const q = row.quantity.trim()
  if (q !== '' && !(/^\d+(\.\d{1,3})?$/.test(q) && Number(q) > 0)) return 'Quantity must be a number above 0 (or empty for "to taste")'
  if ([...row.unit.trim()].length > UNIT_MAX) return `Unit is too long (max ${UNIT_MAX} characters)`
  if ([...row.note.trim()].length > NOTE_MAX) return `Note is too long (max ${NOTE_MAX} characters)`
  return null
}

export function validateStep(row: StepRow): Rule {
  const text = row.instruction.trim()
  if (!text) return 'Describe this step'
  if ([...text].length > INSTRUCTION_MAX) return `Step is too long (max ${INSTRUCTION_MAX} characters)`
  const m = row.minutes.trim()
  if (m !== '' && !(isWhole(m) && Number(m) <= MAX_MINUTES)) return `Minutes must be a whole number up to ${MAX_MINUTES}`
  return null
}

export interface DraftErrors {
  /** By field name: title, description, prepMinutes, ... */
  fields: Record<string, string>
  /** By row key. */
  ingredients: Record<string, string>
  steps: Record<string, string>
  /** Problems with the lists as a whole ("add at least one step"). */
  ingredientList?: string
  stepList?: string
}

export function validateDraft(d: RecipeDraft): DraftErrors {
  const errors: DraftErrors = { fields: {}, ingredients: {}, steps: {} }
  const field = (name: string, rule: Rule) => {
    if (rule) errors.fields[name] = rule
  }
  field('title', validateTitle(d.title))
  field('description', validateDescription(d.description))
  field('prepMinutes', validateMinutes('Prep time', d.prepMinutes))
  field('cookMinutes', validateMinutes('Cook time', d.cookMinutes))
  field('servings', validateServings(d.servings))
  field('price', validatePrice(d.price))
  field('tags', validateTags(d.tags))

  const ingredients = filledIngredients(d.ingredients)
  const steps = filledSteps(d.steps)
  for (const row of ingredients) {
    const e = validateIngredient(row)
    if (e) errors.ingredients[row.key] = e
  }
  for (const row of steps) {
    const e = validateStep(row)
    if (e) errors.steps[row.key] = e
  }
  if (ingredients.length === 0) errors.ingredientList = 'Add at least one ingredient'
  else if (ingredients.length > MAX_INGREDIENTS) errors.ingredientList = `At most ${MAX_INGREDIENTS} ingredients`
  if (steps.length === 0) errors.stepList = 'Add at least one step'
  else if (steps.length > MAX_STEPS) errors.stepList = `At most ${MAX_STEPS} steps`
  return errors
}

export function hasErrors(e: DraftErrors): boolean {
  return (
    Object.keys(e.fields).length > 0 ||
    Object.keys(e.ingredients).length > 0 ||
    Object.keys(e.steps).length > 0 ||
    !!e.ingredientList ||
    !!e.stepList
  )
}

/** The API input for a draft that passed validateDraft. */
export function toInput(d: RecipeDraft): RecipeInput {
  return {
    title: d.title.trim(),
    description: d.description.trim(),
    categoryId: d.categoryId === '' ? null : Number(d.categoryId),
    prepMinutes: Number(d.prepMinutes),
    cookMinutes: Number(d.cookMinutes),
    servings: Number(d.servings),
    difficulty: d.difficulty,
    price: d.price.trim() === '' || Number(d.price) === 0 ? null : Number(d.price),
    tags: parseTags(d.tags),
    ingredients: filledIngredients(d.ingredients).map((r) => ({
      name: r.name.trim(),
      quantity: r.quantity.trim() === '' ? null : Number(r.quantity),
      unit: r.unit.trim() || null,
      note: r.note.trim() || null,
    })),
    steps: filledSteps(d.steps).map((r) => ({
      instruction: r.instruction.trim(),
      durationMinutes: r.minutes.trim() === '' ? null : Number(r.minutes),
    })),
  }
}

export { DESCRIPTION_MAX, TITLE_MAX }

/** A copy of `rows` with the row at `from` moved to `to`; out-of-range moves change nothing. */
export function moveRow<T>(rows: readonly T[], from: number, to: number): T[] {
  const copy = [...rows]
  if (from < 0 || from >= copy.length || to < 0 || to >= copy.length) return copy
  const [row] = copy.splice(from, 1)
  copy.splice(to, 0, row as T)
  return copy
}
