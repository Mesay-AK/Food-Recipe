<script setup lang="ts">
import { RouterLink, useRouter } from 'vue-router'
import { Library, LogOut, Plus } from 'lucide-vue-next'
import { DropdownMenu, DropdownMenuContent, DropdownMenuItem, DropdownMenuLabel, DropdownMenuSeparator, DropdownMenuTrigger } from '@/components/ui/dropdown'
import Button from '@/components/ui/button/Button.vue'
import { useSession } from '@/composables/useSession'

const { user, isAuthenticated, logout } = useSession()
const router = useRouter()

async function signOut() {
  try {
    await logout()
  } finally {
    await router.push('/')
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
      <DropdownMenuItem as-child><RouterLink :to="{ name: 'library' }"><Library /> Your library</RouterLink></DropdownMenuItem>
      <DropdownMenuItem as-child><RouterLink :to="{ name: 'submit' }"><Plus /> Share a recipe</RouterLink></DropdownMenuItem>
      <DropdownMenuSeparator class="my-1 h-px bg-border" />
      <DropdownMenuItem @select="signOut"><LogOut /> Sign out</DropdownMenuItem>
    </DropdownMenuContent>
  </DropdownMenu>
  <Button v-else as-child variant="outline"><RouterLink :to="{ name: 'login' }">Sign in</RouterLink></Button>
</template>
