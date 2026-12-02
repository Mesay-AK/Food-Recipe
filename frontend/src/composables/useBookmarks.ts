import { computed, ref } from 'vue'
import { readStored, writeStored } from '@/infrastructure/storage/localStore'

const KEY = 'bp:bookmarks'
// Module-level: one shared list for every component, persisted across reloads.
const ids = ref<string[]>(readStored<string[]>(KEY, []))

export function useBookmarks() {
  const isBookmarked = (id: string) => ids.value.includes(id)
  function toggle(id: string) {
    ids.value = isBookmarked(id) ? ids.value.filter((i) => i !== id) : [...ids.value, id]
    writeStored(KEY, ids.value)
  }
  return { ids, count: computed(() => ids.value.length), isBookmarked, toggle }
}
