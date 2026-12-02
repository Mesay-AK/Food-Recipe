<script setup lang="ts">
import { ShoppingBasket } from 'lucide-vue-next'
import Button from '@/components/ui/button/Button.vue'
import Checkbox from '@/components/ui/Checkbox.vue'
import { Sheet, SheetContent, SheetDescription, SheetTitle, SheetTrigger } from '@/components/ui/sheet'
import { useShoppingList } from '@/composables/useShoppingList'
import { cn } from '@/lib/utils'

const { items, count, toggle, remove, clearChecked } = useShoppingList()
</script>

<template>
  <Sheet>
    <SheetTrigger as-child>
      <Button variant="outline" size="icon" class="relative" aria-label="Shopping list">
        <ShoppingBasket />
        <span
          v-if="count"
          class="absolute -right-1 -top-1 grid min-w-5 place-content-center rounded-full bg-primary px-1 text-[0.7rem] font-bold text-primary-foreground"
        >{{ count }}</span>
      </Button>
    </SheetTrigger>
    <SheetContent>
      <div>
        <SheetTitle>Shopping list</SheetTitle>
        <SheetDescription>Ingredients you have added from recipes.</SheetDescription>
      </div>
      <p v-if="!items.length" class="rounded-2xl border border-dashed border-border p-6 text-center text-sm text-muted-foreground">
        Nothing here yet. Open a recipe and choose “Add to list”.
      </p>
      <ul v-else class="-mx-2 flex-1 space-y-1 overflow-y-auto px-2">
        <li v-for="item in items" :key="item.key" class="flex items-start gap-3 rounded-xl px-2 py-2 hover:bg-muted">
          <Checkbox :id="`shop-${item.key}`" :model-value="item.checked" class="mt-0.5" @update:model-value="toggle(item.key)" />
          <label :for="`shop-${item.key}`" class="flex-1 cursor-pointer leading-snug">
            <span :class="cn('block text-sm', item.checked && 'text-muted-foreground line-through')">{{ item.text }}</span>
            <span class="text-xs text-muted-foreground">{{ item.recipeTitle }}</span>
          </label>
          <button type="button" class="text-xs text-muted-foreground hover:text-primary cursor-pointer" :aria-label="`Remove ${item.text}`" @click="remove(item.key)">Remove</button>
        </li>
      </ul>
      <Button v-if="items.some((i) => i.checked)" variant="secondary" @click="clearChecked">Clear checked items</Button>
    </SheetContent>
  </Sheet>
</template>
