import type { Ingredient } from '@/domain/recipe'
import { ingredientAmount } from '@/domain/scaling'
import { readStored, writeStored } from '@/infrastructure/storage/localStore'

export interface ShoppingItem {
  /** `${recipeId}:${ingredientId}`: adding the same ingredient twice is a no-op. */
  key: string
  text: string
  recipeTitle: string
  checked: boolean
}

const KEY = 'bp:shopping-list'

/** The shopping list, kept in the browser (see useBookmarks for why it is `useState`). */
export function useShoppingList() {
  const items = useState<ShoppingItem[]>('shopping-list', () => [])
  const save = () => writeStored(KEY, items.value)

  function addIngredients(recipe: { id: string; title: string }, ingredients: readonly Ingredient[]) {
    const known = new Set(items.value.map((i) => i.key))
    for (const ing of ingredients) {
      const key = `${recipe.id}:${ing.id}`
      if (known.has(key)) continue
      const amount = ingredientAmount(ing)
      items.value.push({ key, text: [amount, ing.name].filter(Boolean).join(' '), recipeTitle: recipe.title, checked: false })
    }
    save()
  }
  function toggle(key: string) {
    const item = items.value.find((i) => i.key === key)
    if (item) item.checked = !item.checked
    save()
  }
  function remove(key: string) {
    items.value = items.value.filter((i) => i.key !== key)
    save()
  }
  function clearChecked() {
    items.value = items.value.filter((i) => !i.checked)
    save()
  }
  const hasIngredientsOf = (recipeId: string) => items.value.some((i) => i.key.startsWith(`${recipeId}:`))

  return { items, count: computed(() => items.value.length), addIngredients, toggle, remove, clearChecked, hasIngredientsOf }
}

export const loadShoppingList = () => readStored<ShoppingItem[]>(KEY, [])
