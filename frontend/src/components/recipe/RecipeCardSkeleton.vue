<script setup lang="ts">
import Skeleton from '@/components/ui/Skeleton.vue'
</script>

<template>
  <div class="overflow-hidden rounded-2xl border border-border bg-card">
    <Skeleton class="aspect-[4/3] rounded-none" />
    <div class="space-y-3 p-4">
      <Skeleton class="h-5 w-3/4" />
      <Skeleton class="h-4 w-full" />
      <Skeleton class="h-4 w-1/2" />
    </div>
  </div>
</template>
