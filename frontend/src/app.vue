<script setup lang="ts">
// "Page · Beautiful Plate", or just "Beautiful Plate" on pages without their own title.
useHead({ titleTemplate: (title) => (title ? `${title} · Beautiful Plate` : 'Beautiful Plate') })
</script>

<template>
  <NuxtLoadingIndicator color="#C2410C" :height="3" />
  <NuxtLayout>
    <NuxtPage />
  </NuxtLayout>
</template>
