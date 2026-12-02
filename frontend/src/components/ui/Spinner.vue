<script setup lang="ts">
import { Loader2 } from 'lucide-vue-next'
import { cn } from '@/lib/utils'
import type { HTMLAttributes } from 'vue'

const props = defineProps<{ class?: HTMLAttributes['class']; label?: string }>()
</script>

<template>
  <span role="status" class="inline-flex items-center gap-2">
    <Loader2 :class="cn('size-4 animate-spin', props.class)" aria-hidden="true" />
    <span class="sr-only">{{ label ?? 'Loading' }}</span>
  </span>
</template>
