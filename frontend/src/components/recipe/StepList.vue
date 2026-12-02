<script setup lang="ts">
import { Check, Timer } from 'lucide-vue-next'
import type { Step } from '@/domain/recipe'
import { cn } from '@/lib/utils'

defineProps<{ steps: readonly Step[]; active: number; large?: boolean }>()
defineEmits<{ select: [index: number] }>()
</script>

<template>
  <section aria-labelledby="steps-heading">
    <h2 id="steps-heading" class="mb-4 text-xl font-semibold">Method</h2>
    <ol class="space-y-3">
      <li v-for="(step, i) in steps" :key="step.position">
        <button
          type="button"
          :aria-current="i === active ? 'step' : undefined"
          :class="
            cn(
              'flex w-full gap-4 rounded-2xl border p-4 text-left transition cursor-pointer',
              i === active ? 'border-primary bg-card shadow-lift' : 'border-border bg-card/60 hover:bg-card',
              i < active && 'opacity-50',
            )
          "
          @click="$emit('select', i)"
        >
          <span
            :class="
              cn(
                'grid size-9 shrink-0 place-content-center rounded-full text-sm font-bold',
                i < active ? 'bg-sage text-white' : i === active ? 'bg-primary text-primary-foreground' : 'bg-muted text-muted-foreground',
              )
            "
          >
            <Check v-if="i < active" class="size-4" :stroke-width="3" />
            <template v-else>{{ i + 1 }}</template>
          </span>
          <span class="flex-1 space-y-1">
            <span :class="cn('block leading-relaxed', large ? 'text-xl md:text-2xl' : 'text-base', i < active && 'line-through')">
              {{ step.instruction }}
            </span>
            <span v-if="step.durationMinutes" class="inline-flex items-center gap-1 text-sm text-muted-foreground">
              <Timer class="size-4" aria-hidden="true" /> {{ step.durationMinutes }} min
            </span>
          </span>
        </button>
      </li>
    </ol>
  </section>
</template>
