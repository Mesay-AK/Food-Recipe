import { describe, expect, it } from 'vitest'
import { safeRedirect, validateEmail, validateImages, validateName, validatePassword, validateTitle } from './rules'

const img = (over = {}) => ({ name: 'a.jpg', type: 'image/jpeg', size: 1000, ...over })

describe('validation rules', () => {
  it('names', () => {
    expect(validateName('ab')).not.toBeNull()
    expect(validateName('  Abe  ')).toBeNull()
    expect(validateName('x'.repeat(51))).not.toBeNull()
  })
  it('emails', () => {
    for (const ok of ['a@b.co', ' a@b.co ']) expect(validateEmail(ok)).toBeNull()
    for (const bad of ['', 'nope', 'a@b', 'a b@c.co']) expect(validateEmail(bad)).not.toBeNull()
  })
  it('passwords count characters for the minimum and bytes for the maximum', () => {
    expect(validatePassword('short')).not.toBeNull()
    expect(validatePassword('longenough')).toBeNull()
    expect(validatePassword('é'.repeat(37))).not.toBeNull() // 74 bytes
    expect(validatePassword('x'.repeat(72))).toBeNull()
    expect(validatePassword('x'.repeat(73))).not.toBeNull()
  })
  it('titles', () => {
    expect(validateTitle('   ')).not.toBeNull()
    expect(validateTitle('Doro Wat')).toBeNull()
    expect(validateTitle('x'.repeat(151))).not.toBeNull()
  })
  it('images', () => {
    expect(validateImages([])).not.toBeNull()
    expect(validateImages([img()])).toBeNull()
    expect(validateImages(Array.from({ length: 11 }, () => img()))).not.toBeNull()
    expect(validateImages([img({ type: 'image/gif' })])).toMatch(/JPEG, PNG and WebP/)
    expect(validateImages([img({ size: 5 * 1024 * 1024 + 1 })])).toMatch(/5 MB/)
    expect(validateImages([img({ size: 5 * 1024 * 1024 })])).toBeNull()
  })
})

describe('safeRedirect', () => {
  it('allows only same-site paths', () => {
    expect(safeRedirect('/library')).toBe('/library')
    expect(safeRedirect('/recipes/1?x=1')).toBe('/recipes/1?x=1')
    for (const bad of ['https://evil.example', '//evil.example', '/\\evil', 'javascript:alert(1)', undefined, 42, null]) {
      expect(safeRedirect(bad)).toBe('/')
    }
    expect(safeRedirect('nope', '/home')).toBe('/home')
  })
})
