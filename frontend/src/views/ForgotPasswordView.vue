<script setup lang="ts">
import { ref } from 'vue'
import { RouterLink } from 'vue-router'
import AuthCard from '@/components/shared/AuthCard.vue'
import FormField from '@/components/shared/FormField.vue'
import SubmitButton from '@/components/shared/SubmitButton.vue'
import Alert from '@/components/ui/Alert.vue'
import Input from '@/components/ui/Input.vue'
import { useContainer } from '@/composables/useContainer'
import { useForm } from '@/composables/useForm'
import { validateEmail } from '@/domain/rules'

const { auth } = useContainer()
const form = useForm(['email'])
const email = ref('')
const sent = ref(false)

function onSubmit() {
  if (!form.validate({ email: validateEmail(email.value) })) return
  void form.submit(async () => {
    await auth.forgotPassword(email.value.trim())
    sent.value = true // the server answers the same whether or not the account exists
  })
}
</script>

<template>
  <AuthCard title="Reset your password" subtitle="We will email you a link that works once, for one hour.">
    <Alert v-if="sent" variant="success">If that email is registered, a reset link is on its way. Check your inbox.</Alert>
    <form v-else class="space-y-4" novalidate @submit.prevent="onSubmit">
      <Alert v-if="form.formError.value" variant="error">{{ form.formError.value }}</Alert>
      <FormField v-slot="{ id, invalid, describedBy }" label="Email" :error="form.errors.email">
        <Input :id="id" v-model="email" type="email" autocomplete="email" :aria-invalid="invalid" :aria-describedby="describedBy" />
      </FormField>
      <SubmitButton class="w-full" :loading="form.submitting.value">Send reset link</SubmitButton>
    </form>
    <template #footer><RouterLink :to="{ name: 'login' }" class="font-semibold text-primary hover:underline">Back to sign in</RouterLink></template>
  </AuthCard>
</template>
