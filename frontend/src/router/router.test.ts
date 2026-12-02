import { createMemoryHistory } from 'vue-router'
import { describe, expect, it } from 'vitest'
import { createAppRouter } from './index'
import type { Session } from '@/domain/user'

const signedIn: Session = { accessToken: 't', expiresAt: 1, user: { id: 'u', name: 'A', email: 'a@b.co', role: 'user' } }

function setup(current: Session | null) {
  let release!: () => void
  const ready = new Promise<void>((r) => (release = r))
  const router = createAppRouter({ ready, current }, createMemoryHistory())
  return { router, release }
}

describe('route guards', () => {
  it('sends signed-out visitors to sign-in and remembers where they were going', async () => {
    const { router, release } = setup(null)
    release()
    await router.push('/library?tab=mine')
    expect(router.currentRoute.value.name).toBe('login')
    expect(router.currentRoute.value.query.redirect).toBe('/library?tab=mine')
  })

  it('lets signed-in users through', async () => {
    const { router, release } = setup(signedIn)
    release()
    await router.push('/submit')
    expect(router.currentRoute.value.name).toBe('submit')
  })

  it('keeps signed-in users away from sign-in and sign-up', async () => {
    const { router, release } = setup(signedIn)
    release()
    for (const path of ['/login', '/register']) {
      await router.push(path)
      expect(router.currentRoute.value.name).toBe('home')
    }
  })

  it('waits for the initial session check before deciding', async () => {
    const { router, release } = setup(signedIn)
    let done = false
    const nav = router.push('/library').then(() => (done = true))
    await new Promise((r) => setTimeout(r, 10))
    expect(done).toBe(false)
    release()
    await nav
    expect(router.currentRoute.value.name).toBe('library')
  })

  it('does not block public pages on the session check', async () => {
    const { router } = setup(null) // never released
    await router.push('/recipes/1')
    expect(router.currentRoute.value.name).toBe('recipe')
    await router.push('/forgot-password')
    expect(router.currentRoute.value.name).toBe('forgot-password')
  })

  it('opens the password-reset link from the email', async () => {
    const { router } = setup(null)
    await router.push('/reset-password?token=abc')
    expect(router.currentRoute.value.name).toBe('reset-password')
    expect(router.currentRoute.value.query.token).toBe('abc')
  })
})
