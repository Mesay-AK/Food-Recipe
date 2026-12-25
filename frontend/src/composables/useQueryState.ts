import type { AsyncDataOptions } from '#app'

export interface QueryState<T> {
  data: Ref<T | undefined>
  error: Ref<Error | null>
  /** True until the first result (or error) has arrived, and during every refetch. */
  loading: ComputedRef<boolean>
  reload: () => Promise<void>
  /** Resolves when the first load has finished (success or failure). */
  ready: Promise<void>
}

/**
 * Nuxt's useAsyncData with a smaller, friendlier surface. On public pages the result is
 * produced during server rendering and shipped in the HTML, so the browser does not fetch it
 * again. Pass `{ server: false }` for data that depends on who is signed in: the server does
 * not know that, so it is fetched in the browser instead.
 */
export function useQueryState<T>(
  key: MaybeRefOrGetter<string>,
  load: () => Promise<T>,
  options: AsyncDataOptions<T> = {},
): QueryState<T> {
  // Nuxt hides the cause of a failed server render behind a generic 500; say what happened.
  const logged = async () => {
    try {
      return await load()
    } catch (e) {
      if (import.meta.server) console.error(`[query] ${toValue(key)} failed:`, e instanceof Error ? (e.cause ?? e) : e)
      throw e
    }
  }
  const result = useAsyncData(key, logged, options as never)
  return {
    data: result.data as Ref<T | undefined>,
    error: result.error as Ref<Error | null>,
    loading: computed(() => result.status.value === 'pending' || result.status.value === 'idle'),
    reload: async () => {
      await result.refresh()
    },
    ready: Promise.resolve(result).then(() => undefined),
  }
}
