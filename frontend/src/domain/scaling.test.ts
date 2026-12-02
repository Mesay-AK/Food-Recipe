import { describe, expect, it } from 'vitest'
import { formatQuantity, ingredientAmount, scaleIngredient, scaleServings } from './scaling'
import type { Ingredient } from './recipe'

const ing = (over: Partial<Ingredient> = {}): Ingredient => ({
  id: '1', name: 'Flour', quantity: 1.5, unit: 'cups', note: null, ...over,
})

describe('formatQuantity', () => {
  it.each([
    [1, '1'], [2, '2'], [0.5, '½'], [0.25, '¼'], [0.75, '¾'], [1.5, '1 ½'], [2.25, '2 ¼'],
    [1 / 3, '⅓'], [2 / 3, '⅔'], [0.125, '⅛'], [3.0000001, '3'], [0.999, '1'],
  ])('%s -> %s', (value, expected) => expect(formatQuantity(value)).toBe(expected))

  it('falls back to at most two decimals', () => {
    expect(formatQuantity(1.17)).toBe('1.17')
    expect(formatQuantity(0.1)).toBe('0.1')
    expect(formatQuantity(2.333333)).toBe('2 ⅓')
  })

  it('renders nothing for zero, negative or non-finite values', () => {
    for (const v of [0, -1, NaN, Infinity]) expect(formatQuantity(v)).toBe('')
  })
})

describe('scaling', () => {
  it('scales quantities', () => {
    expect(scaleIngredient(ing(), 2).quantity).toBe(3)
    expect(scaleIngredient(ing(), 0.5).quantity).toBe(0.75)
  })

  it('never scales "to taste" ingredients', () => {
    const salt = ing({ name: 'Salt', quantity: null, unit: null })
    expect(scaleIngredient(salt, 3)).toBe(salt)
  })

  it('does not mutate the original', () => {
    const original = ing()
    scaleIngredient(original, 3)
    expect(original.quantity).toBe(1.5)
  })

  it('scales servings, never below one', () => {
    expect(scaleServings(4, 2)).toBe(8)
    expect(scaleServings(1, 0.5)).toBe(1)
    expect(scaleServings(3, 0.5)).toBe(2)
  })

  it('builds a readable amount', () => {
    expect(ingredientAmount(ing())).toBe('1 ½ cups')
    expect(ingredientAmount(ing({ quantity: 2, unit: null }))).toBe('2')
    expect(ingredientAmount(ing({ quantity: null }))).toBe('')
  })
})
