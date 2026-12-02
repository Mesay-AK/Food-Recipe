<script setup lang="ts">
import { Star } from 'lucide-vue-next'

defineProps<{ rating: number | null; count?: number }>()
</script>

<template>
  <span v-if="rating !== null" class="inline-flex items-center gap-1 text-sm font-semibold">
    <Star class="size-4 fill-amber-400 text-amber-400" aria-hidden="true" />
    <span>{{ rating.toFixed(1) }}</span>
    <span v-if="count !== undefined" class="font-normal text-muted-foreground">({{ count }})</span>
    <span class="sr-only">out of 5 stars</span>
  </span>
  <span v-else class="text-sm text-muted-foreground">No ratings yet</span>
</template>
