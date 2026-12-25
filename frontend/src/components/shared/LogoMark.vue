<script setup lang="ts">
// The brand mark, inline so it needs no image request and is the same everywhere (navbar,
// footer; public/favicon.svg is the same drawing for the browser tab).
defineProps<{ class?: string }>()
</script>

<template>
  <svg viewBox="0 0 64 64" aria-hidden="true" :class="$props.class ?? 'size-8'">
    <rect width="64" height="64" rx="16" fill="#C2410C" />
    <circle cx="32" cy="32" r="16" fill="none" stroke="#FAF9F6" stroke-width="4" />
    <circle cx="32" cy="32" r="7" fill="#FAF9F6" />
  </svg>
</template>
