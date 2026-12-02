import { onScopeDispose, ref } from 'vue'

type WakeLockSentinelLike = { release(): Promise<void>; addEventListener(type: 'release', cb: () => void): void }
type WakeLockApi = { request(type: 'screen'): Promise<WakeLockSentinelLike> }

/**
 * Screen Wake Lock: keeps the screen on while cooking. Unsupported browsers (and denied
 * requests, e.g. low battery) degrade silently: `isActive` simply stays false.
 *
 * The browser drops the lock whenever the tab is hidden, so while it is wanted we ask
 * again when the tab becomes visible.
 */
export function useWakeLock() {
  const wakeLock = (typeof navigator !== 'undefined' ? (navigator as { wakeLock?: WakeLockApi }).wakeLock : undefined)
  const isSupported = wakeLock !== undefined
  const isActive = ref(false)
  let sentinel: WakeLockSentinelLike | null = null
  let wanted = false

  async function acquire() {
    if (!wakeLock || sentinel) return
    try {
      const s = await wakeLock.request('screen')
      if (!wanted) {
        await s.release() // released while the request was in flight
        return
      }
      sentinel = s
      isActive.value = true
      s.addEventListener('release', () => {
        if (sentinel === s) sentinel = null
        isActive.value = false
      })
    } catch {
      isActive.value = false
    }
  }

  async function request() {
    wanted = true
    await acquire()
  }

  async function release() {
    wanted = false
    const s = sentinel
    sentinel = null
    isActive.value = false
    if (s) await s.release().catch(() => undefined)
  }

  function onVisibility() {
    if (document.visibilityState === 'visible' && wanted) void acquire()
  }
  if (isSupported) document.addEventListener('visibilitychange', onVisibility)
  onScopeDispose(() => {
    document.removeEventListener('visibilitychange', onVisibility)
    void release()
  })

  return { isSupported, isActive, request, release }
}
