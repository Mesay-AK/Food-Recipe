<script setup lang="ts">
import Badge from '@/components/ui/Badge.vue'
import { isPremium } from '@/domain/recipe'

defineProps<{ price: number | null }>()
</script>

<template>
  <Badge v-if="isPremium({ price })" variant="primary">{{ price }} ETB</Badge>
</template>
