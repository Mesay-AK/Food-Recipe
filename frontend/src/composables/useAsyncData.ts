import { onScopeDispose, ref, shallowRef, watch, type Ref, type WatchSource } from 'vue'

export interface AsyncData<T> {
  data: Ref<T | undefined>
  error: Ref<Error | null>
  loading: Ref<boolean>
  reload: () => Promise<void>
}

/**
 * Runs `load` now and whenever `source` changes. Only the most recent call may write the
 * result, so a slow earlier request can never overwrite a newer one. The previous data
 * stays visible while the next load runs (no flash of empty content).
 */
export function useAsyncData<T>(load: () => Promise<T>, source?: WatchSource): AsyncData<T> {
  const data = shallowRef<T>()
  const error = ref<Error | null>(null)
  const loading = ref(true)
  let latest = 0
  let alive = true
  onScopeDispose(() => (alive = false))

  async function reload() {
    const mine = ++latest
    loading.value = true
    try {
      const result = await load()
      if (alive && mine === latest) {
        data.value = result
        error.value = null
      }
    } catch (e) {
      if (alive && mine === latest) error.value = e instanceof Error ? e : new Error(String(e))
    } finally {
      if (alive && mine === latest) loading.value = false
    }
  }

  if (source) watch(source, reload, { immediate: true })
  else void reload()

  return { data, error, loading, reload }
}
