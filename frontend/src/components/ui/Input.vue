<script setup lang="ts">
import type { HTMLAttributes } from 'vue'
import { cn } from '@/lib/utils'

const props = defineProps<{ class?: HTMLAttributes['class'] }>()
const model = defineModel<string>()
</script>

<template>
  <input
    v-model="model"
    :class="
      cn(
        'h-10 w-full rounded-full border border-border bg-card px-4 text-sm text-foreground placeholder:text-muted-foreground transition-colors focus-visible:border-primary aria-[invalid=true]:border-red-600',
        props.class,
      )
    "
  />
</template>
