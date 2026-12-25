import { flushPromises, mount } from '@vue/test-utils'
import { createMemoryHistory } from 'vue-router'
import { describe, expect, it, vi } from 'vitest'
import { containerKey, type Container } from '@/app/container'
import { FAQS } from '@/content/faq'
import { RecipeService } from '@/application/recipeService'
import { SessionManager } from '@/application/sessionManager'
import { createGraphqlClient } from '@/infrastructure/graphql/client'
import { HasuraRecipeRepository } from '@/infrastructure/graphql/hasuraRecipeRepository'
import type { AuthGateway } from '@/application/ports'
import { createAppRouter } from '@/router'
import AppFooter from '@/components/layout/AppFooter.vue'
import AboutView from './AboutView.vue'
import FaqView from './FaqView.vue'
import HowItWorksView from './HowItWorksView.vue'
import LandingView from './LandingView.vue'
import PrivacyView from './PrivacyView.vue'
import TermsView from './TermsView.vue'

function setup() {
  const gateway = { refresh: vi.fn(async () => { throw new Error('signed out') }) } as unknown as AuthGateway
  const session = new SessionManager(gateway, { exclusive: (fn) => fn(), setTimer: () => 0, clearTimer: () => undefined })
  const router = createAppRouter(session, createMemoryHistory())
  const graphql = createGraphqlClient({ useMocks: true })
  const container = { session, recipes: new RecipeService(new HasuraRecipeRepository(graphql)) } as unknown as Container
  return { router, global: { plugins: [router], provide: { [containerKey as symbol]: container } } }
}

describe('landing page', () => {
  it('has a hero, featured recipes, features, steps and calls to action', async () => {
    const { router, global } = setup()
    await router.push('/')
    const w = mount(LandingView, { global })
    await vi.waitFor(() => expect(w.text()).toContain('Cooks are loving these'))
    await flushPromises()

    expect(w.find('h1').text()).toMatch(/proud of/)
    expect(w.text()).toContain('Cook mode')
    expect(w.text()).toContain('From craving to dinner in three steps')
    expect(w.findAll('article').length).toBeGreaterThanOrEqual(3 + 6) // 3 featured recipes + 6 feature cards

    const hrefs = w.findAll('a').map((a) => a.attributes('href'))
    expect(hrefs).toContain('/recipes') // browse
    expect(hrefs).toContain('/register') // signed-out call to action
    expect(hrefs).toContain('/how-it-works')
  })

  it('has exactly one h1 and labelled sections', async () => {
    const { router, global } = setup()
    await router.push('/')
    const w = mount(LandingView, { global })
    await flushPromises()
    expect(w.findAll('h1')).toHaveLength(1)
    for (const section of w.findAll('section[aria-labelledby]')) {
      expect(w.find(`#${section.attributes('aria-labelledby')}`).exists()).toBe(true)
    }
  })
})

describe('supporting pages', () => {
  it.each([
    ['About', AboutView, /What we are building/],
    ['How it works', HowItWorksView, /If you want a premium recipe/],
    ['Terms', TermsView, /Premium recipes and payments/],
    ['Privacy', PrivacyView, /Cookies and browser storage/],
  ])('%s renders its content', async (_name, view, expected) => {
    const { router, global } = setup()
    await router.push('/')
    const w = mount(view, { global })
    expect(w.find('h1').exists()).toBe(true)
    expect(w.text()).toMatch(expected)
  })

  it('FAQ lists every question', async () => {
    const { router, global } = setup()
    await router.push('/faq')
    const w = mount(FaqView, { global })
    for (const f of FAQS) expect(w.text()).toContain(f.question)
  })
})

describe('footer', () => {
  it('links to every public page', async () => {
    const { router, global } = setup()
    await router.push('/')
    const hrefs = mount(AppFooter, { global }).findAll('a').map((a) => a.attributes('href'))
    for (const path of ['/recipes', '/how-it-works', '/about', '/faq', '/terms', '/privacy']) expect(hrefs).toContain(path)
  })
})
