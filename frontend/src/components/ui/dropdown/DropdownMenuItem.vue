<script setup lang="ts">
import { DropdownMenuItem } from 'reka-ui'
</script>

<template>
  <DropdownMenuItem
    class="flex cursor-pointer items-center gap-2 rounded-xl px-3 py-2 text-sm font-medium outline-none data-[highlighted]:bg-muted [&_svg]:size-4"
  >
    <slot />
  </DropdownMenuItem>
</template>
