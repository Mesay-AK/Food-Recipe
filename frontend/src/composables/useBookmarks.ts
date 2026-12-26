/**
 * The signed-in user's bookmarks, stored in the database. `useState` keeps one shared list per
 * visitor (never shared between visitors on the server); plugins/social.client.ts fills it when
 * a session starts and empties it when the session ends. Toggling updates the list at once and
 * puts it back if the server refuses.
 */
export function useBookmarks() {
  const { social } = useContainer()
  const ids = useState<string[]>('bookmarks', () => [])
  const requireSignIn = useRequireSignIn()
  const notice = useNotice()

  const isBookmarked = (id: string) => ids.value.includes(id)
  async function toggle(id: string) {
    if (!(await requireSignIn())) return
    const before = ids.value
    const on = !isBookmarked(id)
    ids.value = on ? [id, ...before] : before.filter((i) => i !== id)
    try {
      await social.setBookmarked(id, on)
    } catch (e) {
      ids.value = before
      notice.show(messageFor(e))
    }
  }
  return { ids, count: computed(() => ids.value.length), isBookmarked, toggle }
}
