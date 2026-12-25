<script setup lang="ts">
import { Library, LogOut, Plus } from 'lucide-vue-next'
import { DropdownMenu, DropdownMenuContent, DropdownMenuItem, DropdownMenuLabel, DropdownMenuSeparator, DropdownMenuTrigger } from '@/components/ui/dropdown'
import Button from '@/components/ui/button/Button.vue'

const { user, isAuthenticated, logout } = useSession()

async function signOut() {
  try {
    await logout()
  } finally {
    await navigateTo(paths.home)
  }
}
const initial = () => (user.value?.name || user.value?.email || '?').trim().charAt(0).toUpperCase()
</script>

<template>
  <DropdownMenu v-if="isAuthenticated && user">
    <DropdownMenuTrigger as-child>
      <Button variant="outline" size="icon" aria-label="Account menu"><span class="font-semibold">{{ initial() }}</span></Button>
    </DropdownMenuTrigger>
    <DropdownMenuContent>
      <DropdownMenuLabel>
        <span class="block font-semibold text-foreground">{{ user.name }}</span>
        {{ user.email }}
      </DropdownMenuLabel>
      <DropdownMenuSeparator class="my-1 h-px bg-border" />
      <DropdownMenuItem as-child><NuxtLink :to="paths.library"><Library /> Your library</NuxtLink></DropdownMenuItem>
      <DropdownMenuItem as-child><NuxtLink :to="paths.submit"><Plus /> Share a recipe</NuxtLink></DropdownMenuItem>
      <DropdownMenuSeparator class="my-1 h-px bg-border" />
      <DropdownMenuItem @select="signOut"><LogOut /> Sign out</DropdownMenuItem>
    </DropdownMenuContent>
  </DropdownMenu>
  <Button v-else as-child variant="outline"><NuxtLink :to="paths.login">Sign in</NuxtLink></Button>
</template>
