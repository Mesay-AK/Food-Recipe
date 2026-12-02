import type { Ingredient } from './recipe'

export const SERVING_MULTIPLIERS = [0.5, 1, 2, 3] as const
export type ServingMultiplier = (typeof SERVING_MULTIPLIERS)[number]

export function scaleIngredient(ingredient: Ingredient, factor: number): Ingredient {
  if (ingredient.quantity === null) return ingredient
  return { ...ingredient, quantity: ingredient.quantity * factor }
}

export function scaleServings(servings: number, factor: number): number {
  return Math.max(1, Math.round(servings * factor))
}

const FRACTIONS: ReadonlyArray<readonly [number, string]> = [
  [1 / 8, '⅛'],
  [1 / 4, '¼'],
  [1 / 3, '⅓'],
  [3 / 8, '⅜'],
  [1 / 2, '½'],
  [5 / 8, '⅝'],
  [2 / 3, '⅔'],
  [3 / 4, '¾'],
  [7 / 8, '⅞'],
]

/**
 * Formats a cooking quantity the way a cookbook would: 1.5 -> "1 ½", 0.25 -> "¼",
 * 2 -> "2". Values that are not close to a common fraction fall back to at most two
 * decimals.
 */
export function formatQuantity(value: number): string {
  if (!Number.isFinite(value) || value <= 0) return ''
  const whole = Math.floor(value + 1e-9)
  const rest = value - whole

  if (rest < 0.02) return String(whole)
  if (rest > 0.98) return String(whole + 1)

  const match = FRACTIONS.find(([n]) => Math.abs(rest - n) < 0.02)
  if (match) return whole === 0 ? match[1] : `${whole} ${match[1]}`

  return String(Math.round(value * 100) / 100)
}

/** "1 ½ cups flour" style label for an ingredient already scaled. */
export function ingredientAmount(ingredient: Ingredient): string {
  if (ingredient.quantity === null) return ''
  const qty = formatQuantity(ingredient.quantity)
  return [qty, ingredient.unit].filter(Boolean).join(' ')
}
