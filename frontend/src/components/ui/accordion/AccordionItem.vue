<script setup lang="ts">
import { AccordionItem } from 'reka-ui'

defineProps<{ value: string }>()
</script>

<template>
  <AccordionItem :value="value" class="overflow-hidden rounded-2xl border border-border bg-card shadow-soft">
    <slot />
  </AccordionItem>
</template>
