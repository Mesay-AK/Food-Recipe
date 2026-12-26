/**
 * Per-key token buckets in memory: each key may make `burst` requests at once and then one
 * every `everyMs`. State is per server process, so with several instances each enforces its own
 * budget. Idle keys are forgotten so the table cannot grow without bound.
 */
export class RateLimiter {
  private readonly buckets = new Map<string, { tokens: number; at: number }>()
  private lastSweep: number

  constructor(
    private readonly everyMs: number,
    private readonly burst: number,
    private readonly now: () => number = Date.now,
    private readonly maxKeys = 50_000,
  ) {
    this.lastSweep = now()
  }

  /** Returns 0 when the request is allowed, otherwise the number of seconds to wait. */
  take(key: string): number {
    const t = this.now()
    this.sweep(t)
    const bucket = this.buckets.get(key) ?? { tokens: this.burst, at: t }
    bucket.tokens = Math.min(this.burst, bucket.tokens + (t - bucket.at) / this.everyMs)
    bucket.at = t
    if (bucket.tokens < 1) {
      this.buckets.set(key, bucket)
      return Math.ceil(((1 - bucket.tokens) * this.everyMs) / 1000)
    }
    bucket.tokens -= 1
    this.buckets.set(key, bucket)
    return 0
  }

  private sweep(t: number) {
    const full = this.everyMs * this.burst
    if (t - this.lastSweep < 60_000 && this.buckets.size < this.maxKeys) return
    this.lastSweep = t
    for (const [key, b] of this.buckets) if (t - b.at >= full) this.buckets.delete(key)
    // Still too many (a flood of distinct addresses): start over rather than grow.
    if (this.buckets.size >= this.maxKeys) this.buckets.clear()
  }
}
