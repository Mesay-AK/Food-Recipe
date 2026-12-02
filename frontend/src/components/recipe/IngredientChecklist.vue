<script setup lang="ts">
import { ListPlus } from 'lucide-vue-next'
import Checkbox from '@/components/ui/Checkbox.vue'
import Button from '@/components/ui/button/Button.vue'
import type { Ingredient } from '@/domain/recipe'
import { ingredientAmount } from '@/domain/scaling'
import { cn } from '@/lib/utils'

defineProps<{ ingredients: readonly Ingredient[]; checked: ReadonlySet<string>; large?: boolean; inShoppingList?: boolean }>()
defineEmits<{ toggle: [id: string]; addAll: [] }>()
</script>

<template>
  <section aria-labelledby="ingredients-heading" class="rounded-2xl border border-border bg-card p-5 shadow-soft">
    <div class="mb-3 flex items-center justify-between gap-2">
      <h2 id="ingredients-heading" class="text-xl font-semibold">Ingredients</h2>
      <Button variant="ghost" size="sm" :disabled="inShoppingList" @click="$emit('addAll')">
        <ListPlus /> {{ inShoppingList ? 'In your list' : 'Add to list' }}
      </Button>
    </div>
    <ul class="divide-y divide-border">
      <li v-for="ing in ingredients" :key="ing.id" class="flex items-start gap-3 py-2.5">
        <Checkbox
          :id="`ing-${ing.id}`"
          :model-value="checked.has(ing.id)"
          class="mt-0.5"
          @update:model-value="$emit('toggle', ing.id)"
        />
        <label
          :for="`ing-${ing.id}`"
          :class="cn('flex-1 cursor-pointer leading-snug', large ? 'text-lg' : 'text-[0.95rem]', checked.has(ing.id) && 'text-muted-foreground line-through')"
        >
          <span v-if="ingredientAmount(ing)" class="font-semibold">{{ ingredientAmount(ing) }}</span>
          {{ ing.name }}
          <span v-if="ing.note" class="text-muted-foreground">({{ ing.note }})</span>
        </label>
      </li>
    </ul>
  </section>
</template>
