<script setup lang="ts">
import { Search } from 'lucide-vue-next'
import Input from '@/components/ui/Input.vue'
import Label from '@/components/ui/Label.vue'
import type { Category } from '@/domain/catalogue'
import { TIME_OPTIONS } from '@/domain/filters'

defineProps<{ categories: readonly Category[] }>()
const time = defineModel<number | null>('time', { required: true })
const ingredient = defineModel<string>('ingredient', { required: true })
const category = defineModel<string | null>('category', { required: true })

const selectClass =
  'h-10 w-full rounded-full border border-border bg-card px-4 text-sm text-foreground transition-colors focus-visible:border-primary'
</script>

<template>
  <div class="grid gap-3 sm:grid-cols-3">
    <div class="space-y-1.5">
      <Label for="filter-category">Category</Label>
      <select id="filter-category" v-model="category" :class="selectClass">
        <option :value="null">All categories</option>
        <option v-for="c in categories" :key="c.id" :value="c.slug">{{ c.name }}</option>
      </select>
    </div>
    <div class="space-y-1.5">
      <Label for="filter-time">Ready in</Label>
      <select id="filter-time" v-model="time" :class="selectClass">
        <option v-for="o in TIME_OPTIONS" :key="String(o.value)" :value="o.value">{{ o.label }}</option>
      </select>
    </div>
    <div class="space-y-1.5">
      <Label for="filter-ingredient">Has ingredient</Label>
      <div class="relative">
        <Search class="pointer-events-none absolute left-3.5 top-1/2 size-4 -translate-y-1/2 text-muted-foreground" aria-hidden="true" />
        <Input id="filter-ingredient" v-model="ingredient" type="search" placeholder="e.g. lentils" autocomplete="off" class="pl-10" />
      </div>
    </div>
  </div>
</template>
