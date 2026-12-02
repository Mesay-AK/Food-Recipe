import { computed, ref } from 'vue'
import { filterFromSelection } from '@/domain/filters'
import { useAsyncData } from './useAsyncData'
import { useContainer } from './useContainer'

/** State of the home page: selected filter pills and the recipes they produce. */
export function useDiscovery() {
  const { recipes } = useContainer()
  const selected = ref<string[]>([])
  const filter = computed(() => filterFromSelection(selected.value))
  const result = useAsyncData(() => recipes.discover(filter.value), filter)

  function toggle(id: string) {
    selected.value = selected.value.includes(id)
      ? selected.value.filter((s) => s !== id)
      : [...selected.value, id]
  }
  const clear = () => (selected.value = [])

  return { ...result, selected, toggle, clear, isFiltered: computed(() => selected.value.length > 0) }
}
