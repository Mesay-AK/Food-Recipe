<script setup lang="ts">
import { AccordionHeader, AccordionTrigger } from 'reka-ui'
import { ChevronDown } from 'lucide-vue-next'
</script>

<template>
  <AccordionHeader class="flex">
    <AccordionTrigger
      class="group flex flex-1 items-center justify-between gap-4 px-5 py-4 text-left text-base font-semibold cursor-pointer"
    >
      <slot />
      <ChevronDown class="size-5 shrink-0 text-muted-foreground transition-transform group-data-[state=open]:rotate-180" aria-hidden="true" />
    </AccordionTrigger>
  </AccordionHeader>
</template>
