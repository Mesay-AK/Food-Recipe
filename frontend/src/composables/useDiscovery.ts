import { filterFromSelection } from '@/domain/filters'

const asString = (v: unknown) => (typeof v === 'string' ? v : '')

/**
 * State of the browse page: filter pills, "ready in", ingredient and category, and the recipes
 * they produce. The choices live in the address (?time=30&ingredient=lentil&category=salads),
 * so a filtered view can be shared and survives a reload.
 */
export function useDiscovery() {
  const { recipes } = useContainer()
  const route = useRoute()
  const router = useRouter()

  const selected = ref<string[]>(asString(route.query.tags).split(',').filter(Boolean))
  const time = ref<number | null>(Number(route.query.time) > 0 ? Number(route.query.time) : null)
  const ingredient = ref(asString(route.query.ingredient))
  const category = ref<string | null>(asString(route.query.category) || null)

  // Typing in the ingredient box should not fire a request per keystroke.
  const debouncedIngredient = ref(ingredient.value)
  let timer: ReturnType<typeof setTimeout> | undefined
  watch(ingredient, (v) => {
    clearTimeout(timer)
    timer = setTimeout(() => (debouncedIngredient.value = v), 300)
  })
  onScopeDispose(() => clearTimeout(timer))

  const filter = computed(() =>
    filterFromSelection(selected.value, '', { maxMinutes: time.value, ingredient: debouncedIngredient.value, categorySlug: category.value }),
  )
  const result = useQueryState('discovery', () => recipes.discover(filter.value), { watch: [filter] })

  watch(filter, () => {
    const query: Record<string, string> = {}
    if (selected.value.length) query.tags = selected.value.join(',')
    if (time.value) query.time = String(time.value)
    if (debouncedIngredient.value.trim()) query.ingredient = debouncedIngredient.value.trim()
    if (category.value) query.category = category.value
    void router.replace({ query })
  })

  function toggle(id: string) {
    selected.value = selected.value.includes(id) ? selected.value.filter((s) => s !== id) : [...selected.value, id]
  }
  function clear() {
    selected.value = []
    time.value = null
    ingredient.value = ''
    debouncedIngredient.value = ''
    category.value = null
  }

  return {
    ...result,
    selected,
    time,
    ingredient,
    category,
    toggle,
    clear,
    isFiltered: computed(() => !!(selected.value.length || time.value || debouncedIngredient.value.trim() || category.value)),
  }
}
