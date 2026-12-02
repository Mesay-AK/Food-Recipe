import { describe, expect, it } from 'vitest'
import { FAQS } from './faq'

describe('FAQ content', () => {
  it('has unique, complete entries', () => {
    expect(FAQS.length).toBeGreaterThanOrEqual(8)
    expect(new Set(FAQS.map((f) => f.question)).size).toBe(FAQS.length)
    for (const f of FAQS) {
      expect(f.question.endsWith('?') || f.question.endsWith('.')).toBe(true)
      expect(f.answer.length).toBeGreaterThan(40)
    }
  })

  it('states the real upload limits (kept in step with the validation rules)', async () => {
    const { MAX_IMAGES, MAX_IMAGE_BYTES } = await import('@/domain/rules')
    const text = FAQS.map((f) => f.answer).join(' ')
    expect(text).toContain(`${MAX_IMAGES} photos`)
    expect(text).toContain(`${MAX_IMAGE_BYTES / 1024 / 1024} MB`)
  })
})
