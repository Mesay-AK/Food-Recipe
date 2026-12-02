<script setup lang="ts">
defineProps<{ title: string; subtitle?: string }>()
</script>

<template>
  <section class="mx-auto w-full max-w-md py-8 md:py-14">
    <div class="space-y-6 rounded-3xl border border-border bg-card p-6 shadow-soft md:p-8">
      <div class="space-y-1.5 text-center">
        <h1 class="font-serif text-3xl font-semibold">{{ title }}</h1>
        <p v-if="subtitle" class="text-sm text-muted-foreground">{{ subtitle }}</p>
      </div>
      <slot />
    </div>
    <p v-if="$slots.footer" class="mt-5 text-center text-sm text-muted-foreground"><slot name="footer" /></p>
  </section>
</template>
