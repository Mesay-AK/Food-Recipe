<script setup lang="ts">
import { Plus } from 'lucide-vue-next'
import Input from '@/components/ui/Input.vue'
import Button from '@/components/ui/button/Button.vue'
import { blankIngredient, MAX_INGREDIENTS, moveRow, type IngredientRow } from '@/domain/recipeDraft'
import RowControls from './RowControls.vue'

defineProps<{ errors: Record<string, string>; listError?: string }>()
const rows = defineModel<IngredientRow[]>({ required: true })

const add = () => rows.value.length < MAX_INGREDIENTS && rows.value.push(blankIngredient())
const remove = (i: number) => rows.value.length > 1 && rows.value.splice(i, 1)
</script>

<template>
  <div class="space-y-3">
    <ul class="space-y-3">
      <li v-for="(row, i) in rows" :key="row.key" class="space-y-1">
        <div class="flex items-start gap-2">
          <span class="mt-2.5 w-5 shrink-0 text-right text-sm text-muted-foreground" aria-hidden="true">{{ i + 1 }}</span>
          <div class="grid flex-1 grid-cols-[4.5rem_5.5rem_1fr] gap-2 sm:grid-cols-[5rem_6rem_1fr_1fr]">
            <Input v-model="row.quantity" inputmode="decimal" placeholder="Qty" :aria-label="`Ingredient ${i + 1} quantity`" :aria-invalid="!!errors[row.key]" />
            <Input v-model="row.unit" placeholder="Unit" :aria-label="`Ingredient ${i + 1} unit`" />
            <Input v-model="row.name" placeholder="Ingredient" class="col-span-1" :aria-label="`Ingredient ${i + 1} name`" :aria-invalid="!!errors[row.key]" />
            <Input v-model="row.note" placeholder="Note (optional)" class="col-span-3 sm:col-span-1" :aria-label="`Ingredient ${i + 1} note`" />
          </div>
          <RowControls :index="i" :count="rows.length" :label="`ingredient ${i + 1}`" @up="rows = moveRow(rows, i, i - 1)" @down="rows = moveRow(rows, i, i + 1)" @remove="remove(i)" />
        </div>
        <p v-if="errors[row.key]" class="pl-7 text-sm text-red-700" role="alert">{{ errors[row.key] }}</p>
      </li>
    </ul>
    <p v-if="listError" class="text-sm text-red-700" role="alert">{{ listError }}</p>
    <Button type="button" variant="outline" size="sm" :disabled="rows.length >= MAX_INGREDIENTS" @click="add"><Plus /> Add ingredient</Button>
  </div>
</template>
