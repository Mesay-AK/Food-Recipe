<script setup lang="ts">
import type { HTMLAttributes } from 'vue'
import { cva } from 'class-variance-authority'
import { cn } from '@/lib/utils'

const badge = cva('inline-flex items-center gap-1 rounded-full px-2.5 py-0.5 text-xs font-semibold', {
  variants: {
    variant: {
      default: 'bg-muted text-muted-foreground',
      sage: 'bg-sage-soft text-sage',
      primary: 'bg-primary text-primary-foreground',
    },
  },
  defaultVariants: { variant: 'default' },
})

const props = defineProps<{ variant?: 'default' | 'sage' | 'primary'; class?: HTMLAttributes['class'] }>()
</script>

<template>
  <span :class="cn(badge({ variant: props.variant }), props.class)"><slot /></span>
</template>
