<script setup lang="ts">
import { DropdownMenuContent, DropdownMenuPortal } from 'reka-ui'
</script>

<template>
  <DropdownMenuPortal>
    <DropdownMenuContent
      align="end"
      :side-offset="8"
      class="z-50 min-w-56 rounded-2xl border border-border bg-card p-1.5 shadow-lift"
    >
      <slot />
    </DropdownMenuContent>
  </DropdownMenuPortal>
</template>
