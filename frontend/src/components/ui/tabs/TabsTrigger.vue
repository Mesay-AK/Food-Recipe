<script setup lang="ts">
import { TabsTrigger } from 'reka-ui'

defineProps<{ value: string }>()
</script>

<template>
  <TabsTrigger
    :value="value"
    class="shrink-0 rounded-full px-4 py-1.5 text-sm font-semibold text-muted-foreground transition cursor-pointer hover:text-foreground data-[state=active]:bg-foreground data-[state=active]:text-background"
  >
    <slot />
  </TabsTrigger>
</template>
