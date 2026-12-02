<script setup lang="ts">
import {
  AlertDialogAction, AlertDialogCancel, AlertDialogContent, AlertDialogDescription,
  AlertDialogOverlay, AlertDialogPortal, AlertDialogRoot, AlertDialogTitle,
} from 'reka-ui'
import { buttonVariants } from '@/components/ui/button'

withDefaults(defineProps<{ title: string; description: string; confirmLabel?: string; destructive?: boolean }>(), {
  confirmLabel: 'Confirm',
})
const open = defineModel<boolean>('open', { default: false })
defineEmits<{ confirm: [] }>()
</script>

<template>
  <AlertDialogRoot v-model:open="open">
    <AlertDialogPortal>
      <AlertDialogOverlay class="fixed inset-0 z-50 bg-foreground/40 backdrop-blur-[2px]" />
      <AlertDialogContent class="fixed left-1/2 top-1/2 z-50 w-[calc(100%-2rem)] max-w-md -translate-x-1/2 -translate-y-1/2 space-y-4 rounded-3xl border border-border bg-card p-6 shadow-lift">
        <AlertDialogTitle class="font-serif text-2xl font-semibold">{{ title }}</AlertDialogTitle>
        <AlertDialogDescription class="text-sm text-muted-foreground">{{ description }}</AlertDialogDescription>
        <div class="flex justify-end gap-2 pt-2">
          <AlertDialogCancel :class="buttonVariants({ variant: 'outline' })">Cancel</AlertDialogCancel>
          <AlertDialogAction
            :class="buttonVariants({ variant: 'default' }) + (destructive ? ' !bg-red-700 hover:!bg-red-800' : '')"
            @click="$emit('confirm')"
          >
            {{ confirmLabel }}
          </AlertDialogAction>
        </div>
      </AlertDialogContent>
    </AlertDialogPortal>
  </AlertDialogRoot>
</template>
