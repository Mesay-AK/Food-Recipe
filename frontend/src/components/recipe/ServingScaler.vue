<script setup lang="ts">
import { cn } from '@/lib/utils'

defineProps<{ options: readonly number[]; modelValue: number }>()
defineEmits<{ 'update:modelValue': [value: number] }>()

const label = (m: number) => `${m}×`
</script>

<template>
  <div role="radiogroup" aria-label="Serving multiplier" class="inline-flex rounded-full border border-border bg-card p-1">
    <button
      v-for="m in options"
      :key="m"
      type="button"
      role="radio"
      :aria-checked="modelValue === m"
      :class="
        cn(
          'min-w-12 rounded-full px-3 py-1.5 text-sm font-semibold transition cursor-pointer',
          modelValue === m ? 'bg-foreground text-background' : 'text-muted-foreground hover:text-foreground',
        )
      "
      @click="$emit('update:modelValue', m)"
    >
      {{ label(m) }}
    </button>
  </div>
</template>
