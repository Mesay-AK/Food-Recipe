<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { RouterLink, useRoute } from 'vue-router'
import { ReceiptText } from 'lucide-vue-next'
import AuthCard from '@/components/shared/AuthCard.vue'
import EmptyState from '@/components/shared/EmptyState.vue'
import Alert from '@/components/ui/Alert.vue'
import Spinner from '@/components/ui/Spinner.vue'
import Button from '@/components/ui/button/Button.vue'
import { useContainer } from '@/composables/useContainer'
import { messageFor } from '@/composables/useForm'
import type { PurchaseStatus } from '@/domain/recipe'

const route = useRoute()
const { checkout } = useContainer()

// Chapa appends its own reference to the return URL; fall back to what we remembered.
const providerRef = [route.query.tx_ref, route.query.trx_ref].find((v): v is string => typeof v === 'string') ?? null
const pending = checkout.returning(providerRef)

const status = ref<PurchaseStatus | 'checking' | 'error'>(pending ? 'checking' : 'error')
const errorMessage = ref('')

async function check() {
  if (!pending) return
  status.value = 'checking'
  try {
    status.value = await checkout.confirm(pending.txRef)
  } catch (e) {
    errorMessage.value = messageFor(e)
    status.value = 'error'
  }
}
onMounted(check)
</script>

<template>
  <EmptyState v-if="!pending" :icon="ReceiptText" title="No purchase to confirm" description="Start from a recipe page to buy a premium recipe.">
    <Button as-child variant="outline"><RouterLink :to="{ name: 'browse' }">Browse recipes</RouterLink></Button>
  </EmptyState>

  <AuthCard v-else title="Confirming your payment">
    <div class="space-y-4" aria-live="polite">
      <p v-if="status === 'checking'" class="flex items-center justify-center gap-2 text-muted-foreground"><Spinner /> Checking with the payment provider…</p>

      <template v-else-if="status === 'success'">
        <Alert variant="success">Payment received. The recipe is now yours.</Alert>
        <Button v-if="pending.recipeId" as-child class="w-full"><RouterLink :to="{ name: 'recipe', params: { id: pending.recipeId } }">Open the recipe</RouterLink></Button>
        <Button as-child variant="outline" class="w-full"><RouterLink :to="{ name: 'library' }">Go to your library</RouterLink></Button>
      </template>

      <template v-else-if="status === 'failed'">
        <Alert variant="error">The payment did not go through. You have not been charged.</Alert>
        <Button v-if="pending.recipeId" as-child class="w-full"><RouterLink :to="{ name: 'recipe', params: { id: pending.recipeId } }">Try again</RouterLink></Button>
      </template>

      <template v-else-if="status === 'pending'">
        <Alert variant="info">Your payment is still being processed. This can take a minute.</Alert>
        <Button class="w-full" @click="check">Check again</Button>
      </template>

      <template v-else>
        <Alert variant="error">{{ errorMessage || 'We could not confirm this payment.' }}</Alert>
        <Button class="w-full" variant="outline" @click="check">Try again</Button>
      </template>
    </div>
  </AuthCard>
</template>
