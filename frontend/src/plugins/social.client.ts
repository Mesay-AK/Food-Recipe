// Bookmarks live in the database, so they are loaded when someone signs in (or a session is
// resumed from the cookie) and cleared when they sign out.
export default defineNuxtPlugin(() => {
  const { session, social } = useContainer()
  const bookmarks = useBookmarks()
  let userId: string | null = null

  const sync = async () => {
    const next = session.current?.user.id ?? null
    if (next === userId) return // a token refresh, not a different person
    userId = next
    if (!next) {
      bookmarks.ids.value = []
      return
    }
    try {
      const ids = await social.bookmarkedIds()
      if (session.current?.user.id === next) bookmarks.ids.value = ids
    } catch {
      // Not essential: the bookmark buttons simply start out empty.
    }
  }
  session.subscribe(() => void sync())
  void sync()
})
