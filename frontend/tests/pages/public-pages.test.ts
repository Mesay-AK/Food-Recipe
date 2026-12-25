import { mountSuspended } from '@nuxt/test-utils/runtime'
import { describe, expect, it, vi } from 'vitest'
import AppFooter from '~/components/layout/AppFooter.vue'
import AboutPage from '~/pages/about.vue'
import FaqPage from '~/pages/faq.vue'
import HowItWorksPage from '~/pages/how-it-works.vue'
import IndexPage from '~/pages/index.vue'
import PrivacyPage from '~/pages/privacy.vue'
import TermsPage from '~/pages/terms.vue'
import NotFoundPage from '~/pages/[...slug].vue'
import { FAQS } from '@/content/faq'

describe('landing page', () => {
  it('has a hero, featured recipes, features, steps and calls to action', async () => {
    const w = await mountSuspended(IndexPage)
    await vi.waitFor(() => expect(w.text()).toContain('Cooks are loving these'))

    expect(w.find('h1').text()).toMatch(/proud of/)
    expect(w.text()).toContain('Cook mode')
    expect(w.text()).toContain('From craving to dinner in three steps')
    expect(w.findAll('article').length).toBeGreaterThanOrEqual(3 + 6) // 3 featured recipes + 6 feature cards

    const hrefs = w.findAll('a').map((a) => a.attributes('href'))
    expect(hrefs).toContain('/recipes')
    expect(hrefs).toContain('/register') // signed-out call to action
    expect(hrefs).toContain('/how-it-works')
  })

  it('has exactly one h1 and labelled sections', async () => {
    const w = await mountSuspended(IndexPage)
    expect(w.findAll('h1')).toHaveLength(1)
    for (const section of w.findAll('section[aria-labelledby]')) {
      expect(w.find(`#${section.attributes('aria-labelledby')}`).exists()).toBe(true)
    }
  })
})

describe('supporting pages', () => {
  it.each([
    ['About', AboutPage, /What we are building/],
    ['How it works', HowItWorksPage, /If you want a premium recipe/],
    ['Terms', TermsPage, /Premium recipes and payments/],
    ['Privacy', PrivacyPage, /Cookies and browser storage/],
    ['Not found', NotFoundPage, /isn’t on the menu/],
  ])('%s renders its content', async (_name, page, expected) => {
    const w = await mountSuspended(page)
    expect(w.text()).toMatch(expected)
  })

  it('FAQ lists every question', async () => {
    const w = await mountSuspended(FaqPage)
    for (const f of FAQS) expect(w.text()).toContain(f.question)
  })
})

describe('footer', () => {
  it('links to every public page', async () => {
    const hrefs = (await mountSuspended(AppFooter)).findAll('a').map((a) => a.attributes('href'))
    for (const path of ['/recipes', '/how-it-works', '/about', '/faq', '/terms', '/privacy']) expect(hrefs).toContain(path)
  })
})
