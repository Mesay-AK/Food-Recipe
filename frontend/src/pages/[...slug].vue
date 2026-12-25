<script setup lang="ts">
import { RouterLink } from 'vue-router'
import EmptyState from '@/components/shared/EmptyState.vue'
import Button from '@/components/ui/button/Button.vue'
</script>

<template>
  <EmptyState title="This page isn’t on the menu" description="The link may be broken, or the page may have moved.">
    <Button as-child><RouterLink :to="{ name: 'browse' }">Back to recipes</RouterLink></Button>
  </EmptyState>
</template>
