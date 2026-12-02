import { computed, onScopeDispose, shallowRef } from 'vue'
import type { Session } from '@/domain/user'
import { useContainer } from './useContainer'

/** Reactive view of the signed-in session. */
export function useSession() {
  const { session: manager } = useContainer()
  const session = shallowRef<Session | null>(manager.current)
  const stop = manager.subscribe(() => (session.value = manager.current))
  onScopeDispose(stop)

  return {
    session,
    user: computed(() => session.value?.user ?? null),
    isAuthenticated: computed(() => session.value !== null),
    login: (email: string, password: string) => manager.login(email, password),
    register: (input: { name: string; email: string; password: string }) => manager.register(input),
    logout: () => manager.logout(),
  }
}
