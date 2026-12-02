<script setup lang="ts">
import { onMounted, onUnmounted, ref } from 'vue'
import { useRouter } from 'vue-router'
import { Search } from 'lucide-vue-next'
import Input from '@/components/ui/Input.vue'
import { useRecipeSearch } from '@/composables/useRecipeSearch'
import { formatMinutes } from '@/domain/recipe'

const { query, results, loading } = useRecipeSearch()
const router = useRouter()
const root = ref<HTMLElement | null>(null)
const open = ref(false)

function go(id: string) {
  open.value = false
  query.value = ''
  void router.push({ name: 'recipe', params: { id } })
}

// Ctrl/Cmd+K focuses the search from anywhere; clicking elsewhere closes the results.
function onKey(e: KeyboardEvent) {
  if ((e.metaKey || e.ctrlKey) && e.key.toLowerCase() === 'k') {
    e.preventDefault()
    root.value?.querySelector('input')?.focus()
  }
}
function onPointer(e: PointerEvent) {
  if (root.value && !root.value.contains(e.target as Node)) open.value = false
}
onMounted(() => {
  document.addEventListener('keydown', onKey)
  document.addEventListener('pointerdown', onPointer)
})
onUnmounted(() => {
  document.removeEventListener('keydown', onKey)
  document.removeEventListener('pointerdown', onPointer)
})
</script>

<template>
  <div ref="root" class="relative w-full max-w-md" role="search">
    <Search class="pointer-events-none absolute left-4 top-1/2 size-4 -translate-y-1/2 text-muted-foreground" aria-hidden="true" />
    <Input
      v-model="query"
      type="search"
      class="pl-10 pr-16"
      placeholder="Search recipes"
      aria-label="Search recipes"
      autocomplete="off"
      @focus="open = true"
      @keydown.esc="open = false"
    />
    <kbd class="pointer-events-none absolute right-3 top-1/2 hidden -translate-y-1/2 rounded-md border border-border bg-muted px-1.5 py-0.5 text-[0.7rem] font-semibold text-muted-foreground sm:block">Ctrl K</kbd>

    <div
      v-if="open && query.trim().length >= 2"
      class="absolute left-0 right-0 top-full z-40 mt-2 overflow-hidden rounded-2xl border border-border bg-card shadow-lift"
    >
      <p v-if="loading" class="px-4 py-3 text-sm text-muted-foreground">Searching…</p>
      <p v-else-if="!results.length" class="px-4 py-3 text-sm text-muted-foreground">No recipes match “{{ query }}”.</p>
      <ul v-else>
        <li v-for="r in results" :key="r.id">
          <button type="button" class="flex w-full items-center gap-3 px-3 py-2 text-left hover:bg-muted cursor-pointer" @click="go(r.id)">
            <img :src="r.imageUrl" alt="" class="size-12 rounded-xl object-cover" />
            <span class="min-w-0 flex-1">
              <span class="block truncate text-sm font-semibold">{{ r.title }}</span>
              <span class="text-xs text-muted-foreground">{{ formatMinutes(r.totalMinutes) }} · {{ r.difficulty }}</span>
            </span>
          </button>
        </li>
      </ul>
    </div>
  </div>
</template>
