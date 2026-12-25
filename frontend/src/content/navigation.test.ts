import { describe, expect, it } from 'vitest'
import { FOOTER_SECTIONS, PRIMARY_NAV } from './navigation'
import { paths } from '~/utils/paths'

/** A path is a real page when the router resolves it to something other than the catch-all 404. */
function isPage(path: string): boolean {
  const resolved = useRouter().resolve(path)
  return resolved.matched.length > 0 && resolved.name !== 'slug'
}

describe('navigation', () => {
  it('only links to pages that exist', () => {
    for (const { to } of [...PRIMARY_NAV, ...FOOTER_SECTIONS.flatMap((s) => s.links)]) {
      expect(isPage(to), `${to} is not a page`).toBe(true)
    }
  })

  it('every path in utils/paths.ts is a page', () => {
    for (const [name, path] of Object.entries(paths)) {
      const url = typeof path === 'function' ? path('7') : path
      expect(isPage(url), `paths.${name} (${url}) is not a page`).toBe(true)
    }
  })

  it('links every public page from the footer', () => {
    const linked = new Set(FOOTER_SECTIONS.flatMap((s) => s.links.map((l) => l.to)))
    for (const path of [paths.browse, paths.howItWorks, paths.about, paths.faq, paths.terms, paths.privacy]) {
      expect(linked.has(path), `footer is missing ${path}`).toBe(true)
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
    const router = useRouter()
    expect(router.resolve('/').name).toBe('index')
    expect(router.resolve('/recipes').name).toBe('recipes')
    expect(router.resolve('/recipes/7').name).toBe('recipes-id')
    expect(router.resolve('/recipes/7/manage').name).toBe('recipes-id-manage')
  })

  it('sends unknown paths to the not-found page', () => {
    expect(useRouter().resolve('/no/such/page').name).toBe('slug')
  })
})
