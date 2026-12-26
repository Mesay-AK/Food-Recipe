// The shopping list lives in the browser's localStorage. Load it once the page
// is mounted, so the first client render matches the server's HTML exactly (no hydration
// mismatch) and the saved state appears right after.
export default defineNuxtPlugin((nuxtApp) => {
  nuxtApp.hook('app:mounted', () => {
    useShoppingList().items.value = loadShoppingList()
  })
})
