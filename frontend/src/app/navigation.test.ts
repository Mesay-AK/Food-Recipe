import { createMemoryHistory } from 'vue-router'
import { describe, expect, it } from 'vitest'
import { createAppRouter } from '@/router'
import { FOOTER_SECTIONS, PRIMARY_NAV } from './navigation'

const router = createAppRouter({ ready: Promise.resolve(), current: null }, createMemoryHistory())

describe('navigation', () => {
  it('only links to routes that exist', () => {
    const names = [...PRIMARY_NAV, ...FOOTER_SECTIONS.flatMap((s) => s.links)].map((l) => l.to)
    for (const name of names) expect(router.hasRoute(name), `no route named "${name}"`).toBe(true)
  })

  it('links every public page from the footer', () => {
    const linked = new Set(FOOTER_SECTIONS.flatMap((s) => s.links.map((l) => l.to)))
    for (const name of ['browse', 'how-it-works', 'about', 'faq', 'terms', 'privacy']) {
      expect(linked.has(name), `footer is missing "${name}"`).toBe(true)
    }
  })

  it('gives every footer link a label and no duplicates within a section', () => {
    for (const section of FOOTER_SECTIONS) {
      const targets = section.links.map((l) => l.to)
      expect(new Set(targets).size).toBe(targets.length)
      for (const link of section.links) expect(link.label.trim()).not.toBe('')
    }
  })

  it('serves the landing page at / and browsing at /recipes', () => {
    expect(router.resolve('/').name).toBe('home')
    expect(router.resolve('/recipes').name).toBe('browse')
    expect(router.resolve('/recipes/7').name).toBe('recipe')
  })

  it('gives every named page a document title (except the landing page)', () => {
    for (const r of router.getRoutes()) {
      if (['home', 'recipe'].includes(String(r.name))) continue
      expect(r.meta.title, `route "${String(r.name)}" has no title`).toBeTruthy()
    }
  })
})
