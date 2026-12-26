import { describe, expect, it } from 'vitest'
import { isStars, timeAgo, validateComment } from './social'

describe('validateComment', () => {
  it('needs real text and a sane length', () => {
    expect(validateComment('   ')).toBeTruthy()
    expect(validateComment('Lovely!')).toBeNull()
    expect(validateComment('x'.repeat(2001))).toBeTruthy()
  })
})

describe('isStars', () => {
  it('accepts whole numbers 1-5 only', () => {
    expect([1, 3, 5].every(isStars)).toBe(true)
    expect([0, 6, 2.5, NaN].some(isStars)).toBe(false)
  })
})

describe('timeAgo', () => {
  const now = Date.parse('2026-01-10T12:00:00Z')
  const ago = (ms: number) => new Date(now - ms).toISOString()
  it('words recent times', () => {
    expect(timeAgo(ago(5_000), now)).toBe('just now')
    expect(timeAgo(ago(60_000), now)).toBe('1 minute ago')
    expect(timeAgo(ago(3 * 3_600_000), now)).toBe('3 hours ago')
    expect(timeAgo(ago(2 * 86_400_000), now)).toBe('2 days ago')
  })
  it('falls back to a date', () => expect(timeAgo(ago(90 * 86_400_000), now)).toMatch(/2025/))
})
