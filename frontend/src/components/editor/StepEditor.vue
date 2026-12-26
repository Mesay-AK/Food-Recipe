<script setup lang="ts">
import { Plus } from 'lucide-vue-next'
import Input from '@/components/ui/Input.vue'
import Textarea from '@/components/ui/Textarea.vue'
import Button from '@/components/ui/button/Button.vue'
import { blankStep, MAX_STEPS, moveRow, type StepRow } from '@/domain/recipeDraft'
import RowControls from './RowControls.vue'

defineProps<{ errors: Record<string, string>; listError?: string }>()
const rows = defineModel<StepRow[]>({ required: true })

const add = () => rows.value.length < MAX_STEPS && rows.value.push(blankStep())
const remove = (i: number) => rows.value.length > 1 && rows.value.splice(i, 1)
</script>

<template>
  <div class="space-y-3">
    <ol class="space-y-4">
      <li v-for="(row, i) in rows" :key="row.key" class="space-y-1">
        <div class="flex items-start gap-2">
          <span class="mt-1.5 flex size-7 shrink-0 items-center justify-center rounded-full bg-primary/10 text-sm font-semibold text-primary" aria-hidden="true">{{ i + 1 }}</span>
          <div class="flex-1 space-y-2">
            <Textarea v-model="row.instruction" rows="2" placeholder="Describe this step" :aria-label="`Step ${i + 1} instructions`" :aria-invalid="!!errors[row.key]" />
            <div class="flex items-center gap-2 text-sm text-muted-foreground">
              <Input v-model="row.minutes" inputmode="numeric" placeholder="0" class="w-20" :aria-label="`Step ${i + 1} minutes`" />
              <span>minutes (optional, shows a timer hint)</span>
            </div>
          </div>
          <RowControls :index="i" :count="rows.length" :label="`step ${i + 1}`" @up="rows = moveRow(rows, i, i - 1)" @down="rows = moveRow(rows, i, i + 1)" @remove="remove(i)" />
        </div>
        <p v-if="errors[row.key]" class="pl-9 text-sm text-red-700" role="alert">{{ errors[row.key] }}</p>
      </li>
    </ol>
    <p v-if="listError" class="text-sm text-red-700" role="alert">{{ listError }}</p>
    <Button type="button" variant="outline" size="sm" :disabled="rows.length >= MAX_STEPS" @click="add"><Plus /> Add step</Button>
  </div>
</template>
