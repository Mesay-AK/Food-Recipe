<script setup lang="ts">
import { Star } from 'lucide-vue-next'

defineProps<{ modelValue: number | null }>()
defineEmits<{ 'update:modelValue': [stars: number] }>()
const hover = ref<number | null>(null)
</script>

<template>
  <div role="radiogroup" aria-label="Your rating" class="inline-flex items-center gap-0.5" @mouseleave="hover = null">
    <button
      v-for="n in 5"
      :key="n"
      type="button"
      role="radio"
      :aria-checked="modelValue === n"
      :aria-label="`${n} ${n === 1 ? 'star' : 'stars'}`"
      class="rounded-full p-1 transition hover:scale-110 cursor-pointer"
      @mouseenter="hover = n"
      @click="$emit('update:modelValue', n)"
    >
      <Star class="size-6" :class="n <= (hover ?? modelValue ?? 0) ? 'fill-amber-400 text-amber-400' : 'text-stone-300'" aria-hidden="true" />
    </button>
  </div>
</template>
