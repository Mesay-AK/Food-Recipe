import { describe, expect, it } from 'vitest'
import { emptyFilter } from '@/domain/filters'
import { createApolloClient } from './client'
import { HasuraRecipeRepository, toWhere } from './hasuraRecipeRepository'
import { toNumber } from './mappers'

// These run the real repository, Apollo client and mappers against the mock link, so
// they cover the GraphQL documents' shapes end to end without a server.
const repo = new HasuraRecipeRepository(createApolloClient({ url: 'http://localhost/unused', useMocks: true }))

describe('HasuraRecipeRepository (mock exchange)', () => {
  it('lists recipes, best rated first, mapped to the domain model', async () => {
    const recipes = await repo.list(emptyFilter())
    expect(recipes.length).toBeGreaterThan(5)
    const ratings = recipes.map((r) => r.rating ?? 0)
    expect(ratings).toEqual([...ratings].sort((a, b) => b - a))
    expect(recipes[0]).toMatchObject({ id: expect.any(String), title: expect.any(String), imageUrl: expect.stringMatching(/^data:image/) })
  })

  it('filters by tag, time and title', async () => {
    const vegan = await repo.list({ ...emptyFilter(), tags: ['vegan'] })
    expect(vegan.length).toBeGreaterThan(0)
    expect(vegan.every((r) => r.tags.includes('vegan'))).toBe(true)

    const quick = await repo.list({ ...emptyFilter(), maxMinutes: 30 })
    expect(quick.every((r) => r.totalMinutes <= 30)).toBe(true)

    const both = await repo.list({ ...emptyFilter(), tags: ['vegan', 'spicy'] })
    expect(both.every((r) => r.tags.includes('vegan') && r.tags.includes('spicy'))).toBe(true)

    const byTitle = await repo.list({ ...emptyFilter(), query: 'DORO' })
    expect(byTitle.map((r) => r.title)).toEqual(['Doro Wat'])
  })

  it('treats % and _ in a search as literal characters', async () => {
    expect(await repo.list({ ...emptyFilter(), query: '%' })).toEqual([])
    expect(await repo.list({ ...emptyFilter(), query: '_' })).toEqual([])
  })

  it('respects the limit', async () => {
    expect(await repo.list(emptyFilter(), { limit: 3 })).toHaveLength(3)
  })

  it('loads a recipe with scalable ingredients and ordered steps', async () => {
    const recipe = await repo.get('1')
    expect(recipe?.title).toBe('Doro Wat')
    expect(recipe?.price).toBe(150)
    expect(recipe?.ingredients.some((i) => i.quantity === null)).toBe(true) // "to taste"
    expect(recipe?.steps.map((s) => s.position)).toEqual([...Array(recipe?.steps.length).keys()].map((i) => i + 1))
  })

  it('returns null for unknown or malformed ids', async () => {
    expect(await repo.get('99999')).toBeNull()
    expect(await repo.get('abc')).toBeNull()
  })
})

describe('toWhere', () => {
  it('is empty for an empty filter', () => expect(toWhere(emptyFilter())).toEqual({}))

  it('builds Hasura boolean expressions', () => {
    expect(toWhere({ query: 'a_b', tags: ['vegan'], maxMinutes: 30 })).toEqual({
      _and: [
        { title: { _ilike: '%a\\_b%' } },
        { total_minutes: { _lte: 30 } },
        { recipe_tags: { tag: { _eq: 'vegan' } } },
      ],
    })
  })
})

describe('toNumber', () => {
  it('accepts numbers and numeric strings, rejects the rest', () => {
    expect(toNumber(4.5)).toBe(4.5)
    expect(toNumber('150.00')).toBe(150)
    for (const v of [null, undefined, '', 'abc']) expect(toNumber(v as never)).toBeNull()
  })
})
