<script setup lang="ts">
defineProps<{ title: string; description?: string }>()
</script>

<template>
  <section class="rounded-3xl bg-foreground px-6 py-12 text-center text-background md:px-12">
    <h2 class="mx-auto max-w-2xl font-serif text-3xl font-semibold md:text-4xl">{{ title }}</h2>
    <p v-if="description" class="mx-auto mt-3 max-w-xl text-stone-300">{{ description }}</p>
    <div class="mt-6 flex flex-wrap justify-center gap-3"><slot /></div>
  </section>
</template>
