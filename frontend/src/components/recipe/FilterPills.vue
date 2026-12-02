<script setup lang="ts">
import { FILTER_OPTIONS } from '@/domain/filters'
import { cn } from '@/lib/utils'

defineProps<{ selected: readonly string[] }>()
defineEmits<{ toggle: [id: string]; clear: [] }>()
</script>

<template>
  <div class="relative">
    <ul class="no-scrollbar -mx-4 flex gap-2 overflow-x-auto px-4 py-1 sm:mx-0 sm:px-0" aria-label="Filter recipes">
      <li v-for="option in FILTER_OPTIONS" :key="option.id" class="shrink-0">
        <button
          type="button"
          :aria-pressed="selected.includes(option.id)"
          :class="
            cn(
              'rounded-full border px-4 py-2 text-sm font-semibold transition cursor-pointer',
              selected.includes(option.id)
                ? 'border-primary bg-primary text-primary-foreground shadow-soft'
                : 'border-border bg-card text-foreground hover:border-stone-400',
            )
          "
          @click="$emit('toggle', option.id)"
        >
          {{ option.label }}
        </button>
      </li>
      <li v-if="selected.length" class="shrink-0">
        <button type="button" class="rounded-full px-3 py-2 text-sm font-semibold text-primary underline-offset-4 hover:underline cursor-pointer" @click="$emit('clear')">
          Clear all
        </button>
      </li>
    </ul>
  </div>
</template>
