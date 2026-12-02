<script setup lang="ts">
import { computed } from 'vue'
import { Bookmark } from 'lucide-vue-next'
import { useBookmarks } from '@/composables/useBookmarks'
import { cn } from '@/lib/utils'

const props = defineProps<{ recipeId: string; title: string }>()
const { isBookmarked, toggle } = useBookmarks()
const active = computed(() => isBookmarked(props.recipeId))
</script>

<template>
  <button
    type="button"
    :aria-pressed="active"
    :aria-label="active ? `Remove ${title} from bookmarks` : `Bookmark ${title}`"
    :class="
      cn(
        'grid size-10 place-content-center rounded-full bg-card/90 shadow-soft backdrop-blur transition hover:scale-105 cursor-pointer',
        active ? 'text-primary' : 'text-foreground',
      )
    "
    @click.stop.prevent="toggle(recipeId)"
  >
    <Bookmark class="size-5" :class="active && 'fill-primary'" />
  </button>
</template>
