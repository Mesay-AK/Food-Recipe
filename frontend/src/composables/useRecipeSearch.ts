import { onScopeDispose, ref, watch } from 'vue'
import type { RecipeSummary } from '@/domain/recipe'
import { useContainer } from './useContainer'

const DEBOUNCE_MS = 200

/** Debounced as-you-type search for the navbar. */
export function useRecipeSearch() {
  const { recipes } = useContainer()
  const query = ref('')
  const results = ref<RecipeSummary[]>([])
  const loading = ref(false)
  let timer: ReturnType<typeof setTimeout> | undefined
  let latest = 0

  watch(query, (q) => {
    clearTimeout(timer)
    const mine = ++latest
    if (q.trim().length < 2) {
      results.value = []
      loading.value = false
      return
    }
    loading.value = true
    timer = setTimeout(async () => {
      try {
        const found = await recipes.search(q)
        if (mine === latest) results.value = found
      } catch {
        if (mine === latest) results.value = []
      } finally {
        if (mine === latest) loading.value = false
      }
    }, DEBOUNCE_MS)
  })
  onScopeDispose(() => clearTimeout(timer))

  return { query, results, loading }
}
