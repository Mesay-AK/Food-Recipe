<script setup lang="ts">
import { RouterLink } from 'vue-router'
import { Plus } from 'lucide-vue-next'
import { PRIMARY_NAV } from '@/app/navigation'
import Button from '@/components/ui/button/Button.vue'
import SearchBox from './SearchBox.vue'
import ShoppingListSheet from './ShoppingListSheet.vue'
import UserMenu from './UserMenu.vue'
</script>

<template>
  <header class="sticky top-0 z-30 border-b border-border bg-background/90 backdrop-blur">
    <div class="mx-auto flex h-16 max-w-7xl items-center gap-3 px-4 sm:gap-5">
      <RouterLink to="/" class="flex shrink-0 items-center gap-2" aria-label="Beautiful Plate home">
        <img src="/favicon.svg" alt="" class="size-8" />
        <span class="hidden font-serif text-xl font-semibold sm:inline">Beautiful Plate</span>
      </RouterLink>
      <nav aria-label="Primary" class="hidden items-center gap-1 lg:flex">
        <RouterLink
          v-for="link in PRIMARY_NAV"
          :key="link.to"
          :to="{ name: link.to }"
          class="rounded-full px-3 py-1.5 text-sm font-semibold text-muted-foreground hover:bg-muted hover:text-foreground"
          active-class="!text-foreground"
        >
          {{ link.label }}
        </RouterLink>
      </nav>
      <div class="flex flex-1 justify-center"><SearchBox /></div>
      <ShoppingListSheet />
      <UserMenu />
      <Button as-child class="hidden md:inline-flex">
        <RouterLink to="/submit"><Plus /> Share a recipe</RouterLink>
      </Button>
      <Button as-child size="icon" class="md:hidden" aria-label="Share a recipe">
        <RouterLink to="/submit"><Plus /></RouterLink>
      </Button>
    </div>
  </header>
</template>
