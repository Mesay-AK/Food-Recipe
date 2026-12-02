<script setup lang="ts">
import type { HTMLAttributes } from 'vue'
import { cva } from 'class-variance-authority'
import { AlertCircle, CheckCircle2, Info } from 'lucide-vue-next'
import { cn } from '@/lib/utils'

const alert = cva('flex items-start gap-3 rounded-2xl border p-4 text-sm', {
  variants: {
    variant: {
      error: 'border-red-200 bg-red-50 text-red-900',
      success: 'border-sage/30 bg-sage-soft text-sage',
      info: 'border-border bg-card text-foreground',
    },
  },
  defaultVariants: { variant: 'info' },
})

const props = defineProps<{ variant?: 'error' | 'success' | 'info'; class?: HTMLAttributes['class'] }>()
const Icon = { error: AlertCircle, success: CheckCircle2, info: Info }
</script>

<template>
  <!-- Errors are announced immediately; the rest politely. -->
  <div :role="props.variant === 'error' ? 'alert' : 'status'" :class="cn(alert({ variant: props.variant }), props.class)">
    <component :is="Icon[props.variant ?? 'info']" class="mt-0.5 size-4 shrink-0" aria-hidden="true" />
    <div class="flex-1"><slot /></div>
  </div>
</template>
