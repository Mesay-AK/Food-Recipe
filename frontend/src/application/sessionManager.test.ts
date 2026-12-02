import { describe, expect, it, vi } from 'vitest'
import type { AuthGateway } from './ports'
import { SessionManager } from './sessionManager'
import type { Session } from '@/domain/user'

const session = (token: string, expiresAt = 1_000_000): Session => ({
  accessToken: token, expiresAt, user: { id: 'u1', name: 'Abe', email: 'a@b.co', role: 'user' },
})

function setup(overrides: Partial<AuthGateway> = {}) {
  const auth: AuthGateway = {
    register: vi.fn(async () => undefined),
    login: vi.fn(async () => session('login')),
    refresh: vi.fn(async () => session('refreshed')),
    logout: vi.fn(async () => undefined),
    forgotPassword: vi.fn(async () => undefined),
    resetPassword: vi.fn(async () => undefined),
    ...overrides,
  }
  const timers: Array<{ fn: () => void; ms: number; cleared: boolean }> = []
  const manager = new SessionManager(auth, {
    now: () => 0,
    setTimer: (fn, ms) => timers.push({ fn, ms, cleared: false }) - 1,
    clearTimer: (h) => { timers[h as number]!.cleared = true },
    exclusive: (fn) => fn(),
  })
  return { auth, manager, timers }
}

describe('SessionManager', () => {
  it('restores a session from the refresh cookie and signals readiness', async () => {
    const { manager } = setup()
    await manager.restore()
    await manager.ready
    expect(manager.accessToken).toBe('refreshed')
  })

  it('stays signed out, but ready, when there is no valid session', async () => {
    const { manager } = setup({ refresh: vi.fn(async () => { throw new Error('401') }) })
    await manager.restore()
    await manager.ready
    expect(manager.current).toBeNull()
  })

  it('logs in, then registers by logging in', async () => {
    const { manager, auth } = setup()
    await manager.register({ name: 'Abe', email: 'a@b.co', password: 'longenough' })
    expect(auth.register).toHaveBeenCalled()
    expect(auth.login).toHaveBeenCalledWith('a@b.co', 'longenough')
    expect(manager.accessToken).toBe('login')
  })

  it('does not log in when registration fails', async () => {
    const { manager, auth } = setup({ register: vi.fn(async () => { throw new Error('email_taken') }) })
    await expect(manager.register({ name: 'Abe', email: 'a@b.co', password: 'longenough' })).rejects.toThrow('email_taken')
    expect(auth.login).not.toHaveBeenCalled()
  })

  it('shares one refresh between concurrent callers', async () => {
    const { manager, auth } = setup()
    await Promise.all([manager.refresh(), manager.refresh(), manager.refresh()])
    expect(auth.refresh).toHaveBeenCalledTimes(1)
  })

  it('signs out locally even if the server is unreachable', async () => {
    const { manager } = setup({ logout: vi.fn(async () => { throw new Error('offline') }) })
    await manager.login('a@b.co', 'x')
    await expect(manager.logout()).rejects.toThrow('offline')
    expect(manager.current).toBeNull()
  })

  it('schedules a refresh shortly before expiry and replaces the previous timer', async () => {
    const { manager, timers } = setup({ login: vi.fn(async () => session('login', 300_000)) })
    await manager.login('a@b.co', 'x')
    expect(timers[0]!.ms).toBe(240_000) // 300s - 60s margin
    await manager.login('a@b.co', 'x')
    expect(timers[0]!.cleared).toBe(true)
    expect(timers).toHaveLength(2)
  })

  it('notifies subscribers and stops after unsubscribe', async () => {
    const { manager } = setup()
    const seen = vi.fn()
    const off = manager.subscribe(seen)
    await manager.login('a@b.co', 'x')
    expect(seen).toHaveBeenCalledTimes(1)
    off()
    await manager.logout()
    expect(seen).toHaveBeenCalledTimes(1)
  })
})
