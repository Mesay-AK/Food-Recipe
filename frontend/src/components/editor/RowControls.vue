<script setup lang="ts">
import { ArrowDown, ArrowUp, Trash2 } from 'lucide-vue-next'
import Button from '@/components/ui/button/Button.vue'

defineProps<{ index: number; count: number; label: string }>()
defineEmits<{ up: []; down: []; remove: [] }>()
</script>

<template>
  <div class="flex shrink-0 items-center gap-0.5">
    <Button type="button" variant="ghost" size="icon" class="size-8" :disabled="index === 0" :aria-label="`Move ${label} up`" @click="$emit('up')"><ArrowUp /></Button>
    <Button type="button" variant="ghost" size="icon" class="size-8" :disabled="index === count - 1" :aria-label="`Move ${label} down`" @click="$emit('down')"><ArrowDown /></Button>
    <Button type="button" variant="ghost" size="icon" class="size-8" :disabled="count === 1" :aria-label="`Remove ${label}`" @click="$emit('remove')"><Trash2 /></Button>
  </div>
</template>
