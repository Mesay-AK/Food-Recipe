import { mount } from '@vue/test-utils'
import { createMemoryHistory, createRouter } from 'vue-router'
import { beforeEach, describe, expect, it } from 'vitest'
import type { RecipeSummary } from '@/domain/recipe'
import RecipeCard from './RecipeCard.vue'

const recipe: RecipeSummary = {
  id: '7', ownerId: 'u1', title: 'Shiro Wat', description: 'Chickpea stew', imageUrl: 'data:image/svg+xml;utf8,x', prepMinutes: 10,
  cookMinutes: 30, totalMinutes: 40, servings: 4, calories: 310, difficulty: 'easy', rating: 4.7, ratingCount: 298,
  tags: ['vegan'], price: 150,
}

async function render() {
  const router = createRouter({ history: createMemoryHistory(), routes: [{ path: '/recipes/:id', name: 'recipe', component: { template: '<div />' } }] })
  await router.push('/recipes/7')
  return mount(RecipeCard, { props: { recipe }, global: { plugins: [router] } })
}

beforeEach(() => localStorage.clear())

describe('RecipeCard', () => {
  it('shows the key facts', async () => {
    const text = (await render()).text()
    for (const part of ['Shiro Wat', '40 min', '4 servings', '310 kcal', 'easy', '4.7', '(298)', '150 ETB', 'Vegan']) {
      expect(text).toContain(part)
    }
  })

  it('links to the recipe', async () => {
    expect((await render()).find('a').attributes('href')).toBe('/recipes/7')
  })

  it('has an accessible image', async () => {
    expect((await render()).find('img').attributes('alt')).toBe('Photo of Shiro Wat')
  })

  it('toggles the bookmark without navigating', async () => {
    const w = await render()
    const button = w.find('button')
    expect(button.attributes('aria-pressed')).toBe('false')
    await button.trigger('click')
    expect(button.attributes('aria-pressed')).toBe('true')
    expect(JSON.parse(localStorage.getItem('bp:bookmarks') ?? '[]')).toEqual(['7'])
    await button.trigger('click')
    expect(button.attributes('aria-pressed')).toBe('false')
  })
})
