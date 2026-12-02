import { toValue, type MaybeRefOrGetter } from 'vue'
import { useAsyncData } from './useAsyncData'
import { useContainer } from './useContainer'

export function useRecipeDetail(id: MaybeRefOrGetter<string>) {
  const { recipes } = useContainer()
  return useAsyncData(() => recipes.getRecipe(toValue(id)), () => toValue(id))
}
