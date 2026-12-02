import type { AuthGateway } from './ports'
import type { Session } from '@/domain/user'

/** Refresh this long before the access token expires. */
const REFRESH_MARGIN_MS = 60_000
const MIN_DELAY_MS = 5_000

export interface SessionManagerOptions {
  now?: () => number
  setTimer?: (fn: () => void, ms: number) => unknown
  clearTimer?: (handle: unknown) => void
  /**
   * Runs `fn` so that only one tab refreshes at a time. Refresh tokens are single use
   * and shared through one cookie: two tabs refreshing at once would look like token
   * theft to the server and end every session.
   */
  exclusive?: <T>(fn: () => Promise<T>) => Promise<T>
}

const webLocksExclusive = <T>(fn: () => Promise<T>): Promise<T> =>
  typeof navigator !== 'undefined' && navigator.locks
    ? navigator.locks.request('bp-session-refresh', fn)
    : fn()

/**
 * Owns the signed-in session. Framework-free: the UI subscribes to changes. The access
 * token is kept in memory only (never localStorage), so a script injected into the page
 * cannot read a long-lived credential; the refresh token is an HttpOnly cookie.
 */
export class SessionManager {
  private session: Session | null = null
  private readonly listeners = new Set<() => void>()
  private inflight: Promise<boolean> | null = null
  private timer: unknown
  private readonly now: () => number
  private readonly setTimer: (fn: () => void, ms: number) => unknown
  private readonly clearTimer: (handle: unknown) => void
  private readonly exclusive: <T>(fn: () => Promise<T>) => Promise<T>

  /** Resolves once the initial "am I signed in?" check has finished. */
  readonly ready: Promise<void>
  private markReady!: () => void

  constructor(private readonly auth: AuthGateway, options: SessionManagerOptions = {}) {
    this.now = options.now ?? Date.now
    this.setTimer = options.setTimer ?? ((fn, ms) => setTimeout(fn, ms))
    this.clearTimer = options.clearTimer ?? ((h) => clearTimeout(h as ReturnType<typeof setTimeout>))
    this.exclusive = options.exclusive ?? webLocksExclusive
    this.ready = new Promise((resolve) => (this.markReady = resolve))
  }

  get current(): Session | null {
    return this.session
  }

  get accessToken(): string | null {
    return this.session?.accessToken ?? null
  }

  subscribe(listener: () => void): () => void {
    this.listeners.add(listener)
    return () => this.listeners.delete(listener)
  }

  /** Called once at startup: resumes a session from the refresh cookie, if there is one. */
  async restore(): Promise<void> {
    try {
      await this.refresh()
    } finally {
      this.markReady()
    }
  }

  async login(email: string, password: string): Promise<void> {
    this.set(await this.auth.login(email, password))
  }

  async register(input: { name: string; email: string; password: string }): Promise<void> {
    await this.auth.register(input)
    await this.login(input.email, input.password)
  }

  async logout(): Promise<void> {
    try {
      await this.auth.logout()
    } finally {
      this.set(null) // signed out locally even if the server could not be reached
    }
  }

  /** Gets a new access token with the refresh cookie. Concurrent callers share one attempt. */
  refresh(): Promise<boolean> {
    this.inflight ??= this.exclusive(async () => {
      try {
        this.set(await this.auth.refresh())
        return true
      } catch {
        this.set(null)
        return false
      }
    }).finally(() => (this.inflight = null))
    return this.inflight
  }

  private set(session: Session | null) {
    this.session = session
    if (this.timer !== undefined) this.clearTimer(this.timer)
    this.timer = undefined
    if (session) {
      const delay = Math.max(MIN_DELAY_MS, session.expiresAt - this.now() - REFRESH_MARGIN_MS)
      this.timer = this.setTimer(() => void this.refresh(), delay)
    }
    this.listeners.forEach((l) => l())
  }
}
