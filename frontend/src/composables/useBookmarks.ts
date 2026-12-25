import { readStored, writeStored } from '@/infrastructure/storage/localStore'

const KEY = 'bp:bookmarks'

/**
 * Saved recipes, kept in the browser. `useState` keeps one shared list per visitor (and never
 * shares it between visitors on the server); the stored list is loaded after the page is in the
 * browser (plugins/local-state.client.ts), so server and browser render the same first HTML.
 */
export function useBookmarks() {
  const ids = useState<string[]>('bookmarks', () => [])
  const isBookmarked = (id: string) => ids.value.includes(id)
  function toggle(id: string) {
    ids.value = isBookmarked(id) ? ids.value.filter((i) => i !== id) : [...ids.value, id]
    writeStored(KEY, ids.value)
  }
  return { ids, count: computed(() => ids.value.length), isBookmarked, toggle }
}

export const loadBookmarks = () => readStored<string[]>(KEY, [])
