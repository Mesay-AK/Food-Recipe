<script setup lang="ts">
import type { HTMLAttributes } from 'vue'
import { CheckboxIndicator, CheckboxRoot } from 'reka-ui'
import { Check } from 'lucide-vue-next'
import { cn } from '@/lib/utils'

const props = defineProps<{ class?: HTMLAttributes['class']; id?: string }>()
const model = defineModel<boolean>({ default: false })
</script>

<template>
  <CheckboxRoot
    :id="props.id"
    v-model="model"
    :class="
      cn(
        'grid size-6 shrink-0 place-content-center rounded-full border border-stone-400 bg-card transition-colors cursor-pointer data-[state=checked]:border-sage data-[state=checked]:bg-sage data-[state=checked]:text-white',
        props.class,
      )
    "
  >
    <CheckboxIndicator><Check class="size-3.5" :stroke-width="3" /></CheckboxIndicator>
  </CheckboxRoot>
</template>
