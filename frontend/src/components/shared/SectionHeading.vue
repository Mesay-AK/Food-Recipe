<script setup lang="ts">
defineOptions({ inheritAttrs: false })
defineProps<{ title: string; eyebrow?: string; description?: string; center?: boolean }>()
</script>

<template>
  <div :class="['space-y-2', center && 'mx-auto max-w-2xl text-center']">
    <p v-if="eyebrow" class="text-xs font-semibold uppercase tracking-widest text-primary">{{ eyebrow }}</p>
    <h2 :id="$attrs.id as string | undefined" class="font-serif text-3xl font-semibold tracking-tight md:text-4xl">{{ title }}</h2>
    <p v-if="description" class="text-lg text-muted-foreground">{{ description }}</p>
  </div>
</template>
