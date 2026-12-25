import { effectScope } from 'vue'
import { afterEach, describe, expect, it, vi } from 'vitest'
import { useWakeLock } from '~/composables/useWakeLock'

function installWakeLock(request: () => Promise<unknown>) {
  Object.defineProperty(navigator, 'wakeLock', { value: { request }, configurable: true })
}
afterEach(() => Reflect.deleteProperty(navigator, 'wakeLock'))

function fakeSentinel() {
  const listeners: Array<() => void> = []
  return {
    release: vi.fn(async () => listeners.forEach((l) => l())),
    addEventListener: (_: string, cb: () => void) => listeners.push(cb),
  }
}

describe('useWakeLock', () => {
  it('degrades silently when unsupported', async () => {
    const w = effectScope().run(() => useWakeLock())!
    expect(w.isSupported).toBe(false)
    await w.request()
    expect(w.isActive.value).toBe(false)
  })

  it('acquires and releases the lock', async () => {
    const sentinel = fakeSentinel()
    installWakeLock(async () => sentinel)
    const w = effectScope().run(() => useWakeLock())!
    await w.request()
    expect(w.isActive.value).toBe(true)
    await w.release()
    expect(sentinel.release).toHaveBeenCalled()
    expect(w.isActive.value).toBe(false)
  })

  it('stays inactive when the browser denies the request', async () => {
    installWakeLock(async () => { throw new DOMException('denied', 'NotAllowedError') })
    const w = effectScope().run(() => useWakeLock())!
    await expect(w.request()).resolves.toBeUndefined()
    expect(w.isActive.value).toBe(false)
  })

  it('re-acquires when the tab becomes visible again', async () => {
    const request = vi.fn(async () => fakeSentinel())
    installWakeLock(request)
    const w = effectScope().run(() => useWakeLock())!
    await w.request()
    await request.mock.results[0]!.value.then((s: ReturnType<typeof fakeSentinel>) => s.release()) // browser drops it when hidden
    expect(w.isActive.value).toBe(false)
    document.dispatchEvent(new Event('visibilitychange'))
    await vi.waitFor(() => expect(w.isActive.value).toBe(true))
    expect(request).toHaveBeenCalledTimes(2)
  })

  it('releases when its scope is disposed', async () => {
    const sentinel = fakeSentinel()
    installWakeLock(async () => sentinel)
    const scope = effectScope()
    const w = scope.run(() => useWakeLock())!
    await w.request()
    scope.stop()
    await vi.waitFor(() => expect(sentinel.release).toHaveBeenCalled())
  })
})
