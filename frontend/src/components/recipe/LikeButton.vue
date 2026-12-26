<script setup lang="ts">
import { Heart } from 'lucide-vue-next'
import { cn } from '@/lib/utils'

defineProps<{ liked: boolean; count: number }>()
defineEmits<{ toggle: [] }>()
</script>

<template>
  <button
    type="button"
    :aria-pressed="liked"
    :aria-label="liked ? `Unlike (${count} likes)` : `Like (${count} likes)`"
    :class="
      cn(
        'inline-flex h-10 items-center gap-2 rounded-full border border-border bg-card px-4 text-sm font-semibold shadow-soft transition hover:border-stone-400 cursor-pointer',
        liked && 'border-primary/40 text-primary',
      )
    "
    @click="$emit('toggle')"
  >
    <Heart class="size-4" :class="liked && 'fill-primary'" aria-hidden="true" />
    <span>{{ count }}</span>
  </button>
</template>
