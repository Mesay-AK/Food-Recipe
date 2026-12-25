import { mockNuxtImport, mountSuspended } from '@nuxt/test-utils/runtime'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import LoginPage from '~/pages/login.vue'
import type { Container } from '~/container/container'
import type { AuthGateway } from '@/application/ports'
import { SessionManager } from '@/application/sessionManager'
import type { Session } from '@/domain/user'
import { ApiError } from '@/infrastructure/graphql/apiError'

// The app boots (and runs its plugins) before any test, so the mocked container needs a harmless
// default: a session that is already "ready" and signed out.
const state = vi.hoisted(() => ({
  container: { session: { restore: () => Promise.resolve(), ready: Promise.resolve(), current: null } } as unknown,
  navigateTo: (() => undefined) as unknown,
}))
mockNuxtImport('useContainer', () => () => state.container)
mockNuxtImport('navigateTo', () => (...args: unknown[]) => (state.navigateTo as (...a: unknown[]) => unknown)(...args))

const session: Session = { accessToken: 't', expiresAt: Date.now() + 900_000, user: { id: 'u', name: 'Abe', email: 'a@b.co', role: 'user' } }

async function render(login: AuthGateway['login'], url = '/login') {
  const gateway = { login, refresh: vi.fn(async () => Promise.reject(new Error('no session'))) } as unknown as AuthGateway
  const manager = new SessionManager(gateway, { exclusive: (fn) => fn(), setTimer: () => 0, clearTimer: () => undefined })
  void manager.restore() // the app does this at start-up; the sign-in page waits for its answer
  state.container = { session: manager } as unknown as Container
  const navigate = vi.fn()
  state.navigateTo = navigate
  const wrapper = await mountSuspended(LoginPage, { route: url })
  return { wrapper, navigate, login }
}

async function fill(wrapper: Awaited<ReturnType<typeof render>>['wrapper'], email: string, password: string) {
  await wrapper.find('input[type=email]').setValue(email)
  await wrapper.find('input[type=password]').setValue(password)
  await wrapper.find('form').trigger('submit')
}

beforeEach(() => localStorage.clear())

describe('login page', () => {
  it('checks the form before calling the server', async () => {
    const { wrapper, login } = await render(vi.fn())
    await fill(wrapper, 'nope', '')
    // VeeValidate validates asynchronously, so wait for the messages to appear.
    await vi.waitFor(() => {
      expect(wrapper.text()).toContain('Enter a valid email address')
      expect(wrapper.text()).toContain('Enter your password')
    })
    expect(login).not.toHaveBeenCalled()
    expect(wrapper.find('input[type=email]').attributes('aria-invalid')).toBe('true')
  })

  it('signs in and returns to where the user was going', async () => {
    const { wrapper, navigate, login } = await render(vi.fn(async () => session), '/login?redirect=/library')
    await fill(wrapper, ' a@b.co ', 'longenough')
    await vi.waitFor(() => expect(navigate).toHaveBeenCalled())
    expect(login).toHaveBeenCalledWith('a@b.co', 'longenough')
    expect(navigate).toHaveBeenCalledWith('/library', { replace: true })
  })

  it('ignores an off-site redirect target', async () => {
    const { wrapper, navigate } = await render(vi.fn(async () => session), '/login?redirect=https://evil.example')
    await fill(wrapper, 'a@b.co', 'longenough')
    await vi.waitFor(() => expect(navigate).toHaveBeenCalled())
    expect(navigate).toHaveBeenCalledWith('/', { replace: true })
  })

  it('shows a friendly message for bad credentials and stays on the page', async () => {
    const { wrapper, navigate } = await render(
      vi.fn(async () => {
        throw new ApiError('invalid_credentials', 'Invalid email or password')
      }),
    )
    await fill(wrapper, 'a@b.co', 'wrong-password')
    await vi.waitFor(() => expect(wrapper.find('[role=alert]').exists()).toBe(true))
    expect(wrapper.find('[role=alert]').text()).toMatch(/do not match/)
    expect(navigate).not.toHaveBeenCalled()
  })
})
