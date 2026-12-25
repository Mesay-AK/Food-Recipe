import { flushPromises, mount } from '@vue/test-utils'
import { createMemoryHistory } from 'vue-router'
import { describe, expect, it, vi } from 'vitest'
import { containerKey, type Container } from '@/app/container'
import type { AuthGateway } from '@/application/ports'
import { SessionManager } from '@/application/sessionManager'
import { ApiError } from '@/infrastructure/http/apiClient'
import { createAppRouter } from '@/router'
import type { Session } from '@/domain/user'
import LoginView from './LoginView.vue'

const session: Session = { accessToken: 't', expiresAt: Date.now() + 900_000, user: { id: 'u', name: 'Abe', email: 'a@b.co', role: 'user' } }

async function render(login: AuthGateway['login'], url = '/login') {
  const gateway = { login, refresh: vi.fn(async () => { throw new Error('no session') }) } as unknown as AuthGateway
  const manager = new SessionManager(gateway, { exclusive: (fn) => fn(), setTimer: () => 0, clearTimer: () => undefined })
  void manager.restore()
  const router = createAppRouter(manager, createMemoryHistory())
  await router.push(url)
  await router.isReady()
  const wrapper = mount(LoginView, { global: { plugins: [router], provide: { [containerKey as symbol]: { session: manager } as unknown as Container } } })
  return { wrapper, router, login }
}

const fill = async (w: Awaited<ReturnType<typeof render>>['wrapper'], email: string, password: string) => {
  await w.find('input[type=email]').setValue(email)
  await w.find('input[type=password]').setValue(password)
  await w.find('form').trigger('submit')
  await flushPromises()
}

describe('LoginView', () => {
  it('checks the form before calling the server', async () => {
    const { wrapper, login } = await render(vi.fn())
    await fill(wrapper, 'nope', '')
    expect(login).not.toHaveBeenCalled()
    expect(wrapper.text()).toContain('Enter a valid email address')
    expect(wrapper.text()).toContain('Enter your password')
    expect(wrapper.find('input[type=email]').attributes('aria-invalid')).toBe('true')
  })

  it('signs in and returns to where the user was going', async () => {
    const { wrapper, router, login } = await render(vi.fn(async () => session), '/login?redirect=/library')
    await fill(wrapper, ' a@b.co ', 'longenough')
    expect(login).toHaveBeenCalledWith('a@b.co', 'longenough')
    await vi.waitFor(() => expect(router.currentRoute.value.fullPath).toBe('/library')) // lazy page loads
  })

  it('ignores an off-site redirect target', async () => {
    const { wrapper, router } = await render(vi.fn(async () => session), '/login?redirect=https://evil.example')
    await fill(wrapper, 'a@b.co', 'longenough')
    await vi.waitFor(() => expect(router.currentRoute.value.fullPath).toBe('/'))
  })

  it('shows a friendly message for bad credentials and stays on the page', async () => {
    const { wrapper, router } = await render(vi.fn(async () => { throw new ApiError(401, 'invalid_credentials', 'Invalid email or password') }))
    await fill(wrapper, 'a@b.co', 'wrong-password')
    expect(wrapper.find('[role=alert]').text()).toMatch(/do not match/)
    expect(router.currentRoute.value.name).toBe('login')
    expect(wrapper.find('button[type=submit]').attributes('disabled')).toBeUndefined() // usable again
  })
})
