export function useRecipeDetail(id: MaybeRefOrGetter<string>) {
  const { recipes } = useContainer()
  return useQueryState(() => `recipe-${toValue(id)}`, () => recipes.getRecipe(toValue(id)), { watch: [() => toValue(id)] })
}
