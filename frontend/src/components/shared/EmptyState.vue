<script setup lang="ts">
import type { Component } from 'vue'

defineProps<{ title: string; description?: string; icon?: Component }>()
</script>

<template>
  <div class="flex flex-col items-center gap-3 rounded-3xl border border-dashed border-border p-10 text-center">
    <component :is="icon" v-if="icon" class="size-8 text-muted-foreground" aria-hidden="true" />
    <p class="font-serif text-xl font-semibold">{{ title }}</p>
    <p v-if="description" class="max-w-md text-sm text-muted-foreground">{{ description }}</p>
    <div v-if="$slots.default" class="pt-1"><slot /></div>
  </div>
</template>
