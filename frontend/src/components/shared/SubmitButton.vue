<script setup lang="ts">
import Button from '@/components/ui/button/Button.vue'
import Spinner from '@/components/ui/Spinner.vue'

defineProps<{ loading?: boolean; size?: 'default' | 'lg' | 'sm' }>()
</script>

<template>
  <Button type="submit" :size="size" :disabled="loading" :aria-busy="loading">
    <Spinner v-if="loading" />
    <slot />
  </Button>
</template>
