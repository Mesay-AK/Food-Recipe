// Bookmarks and the shopping list live in the browser's localStorage. Load them once the page
// is mounted, so the first client render matches the server's HTML exactly (no hydration
// mismatch) and the saved state appears right after.
export default defineNuxtPlugin((nuxtApp) => {
  nuxtApp.hook('app:mounted', () => {
    useBookmarks().ids.value = loadBookmarks()
    useShoppingList().items.value = loadShoppingList()
  })
})
