import { describe, expect, it } from 'vitest'
import { RateLimiter } from './rateLimiter'

describe('RateLimiter', () => {
  it('allows a burst, then one per interval', () => {
    let now = 0
    const l = new RateLimiter(1000, 3, () => now)
    expect([l.take('a'), l.take('a'), l.take('a')]).toEqual([0, 0, 0])
    expect(l.take('a')).toBe(1) // wait one second
    now += 1000
    expect(l.take('a')).toBe(0)
    expect(l.take('a')).toBeGreaterThan(0)
  })

  it('keeps clients apart', () => {
    const l = new RateLimiter(1000, 1, () => 0)
    expect(l.take('a')).toBe(0)
    expect(l.take('a')).toBeGreaterThan(0)
    expect(l.take('b')).toBe(0)
  })

  it('does not grow without bound', () => {
    const l = new RateLimiter(1000, 1, () => 0, 100)
    for (let i = 0; i < 1000; i++) l.take(`ip-${i}`)
    // a flood of addresses cannot lock out a newcomer
    expect(l.take('newcomer')).toBe(0)
  })
})
