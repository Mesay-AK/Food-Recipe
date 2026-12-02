<script setup lang="ts">
import { ref } from 'vue'
import { RouterLink, useRoute } from 'vue-router'
import { Lock } from 'lucide-vue-next'
import Alert from '@/components/ui/Alert.vue'
import Button from '@/components/ui/button/Button.vue'
import Spinner from '@/components/ui/Spinner.vue'
import { useContainer } from '@/composables/useContainer'
import { messageFor } from '@/composables/useForm'

const props = defineProps<{ recipeId: string; price: number; signedIn: boolean }>()
const { checkout } = useContainer()
const route = useRoute()
const starting = ref(false)
const error = ref('')

async function buy() {
  if (starting.value) return
  starting.value = true
  error.value = ''
  try {
    await checkout.buy(props.recipeId) // navigates away on success
  } catch (e) {
    error.value = messageFor(e)
    starting.value = false
  }
}
</script>

<template>
  <section class="mx-auto max-w-xl space-y-4 rounded-3xl border border-border bg-card p-8 text-center shadow-soft">
    <Lock class="mx-auto size-8 text-primary" aria-hidden="true" />
    <h2 class="font-serif text-2xl font-semibold">This is a premium recipe</h2>
    <p class="text-muted-foreground">Unlock the full ingredient list and step-by-step method, and keep it in your library.</p>
    <Alert v-if="error" variant="error" class="text-left">{{ error }}</Alert>
    <Button v-if="signedIn" size="lg" :disabled="starting" @click="buy">
      <Spinner v-if="starting" /> Buy for {{ price }} ETB
    </Button>
    <Button v-else as-child size="lg">
      <RouterLink :to="{ name: 'login', query: { redirect: route.fullPath } }">Sign in to buy · {{ price }} ETB</RouterLink>
    </Button>
    <p class="text-xs text-muted-foreground">You pay securely with Chapa. The server confirms every payment before unlocking.</p>
  </section>
</template>
