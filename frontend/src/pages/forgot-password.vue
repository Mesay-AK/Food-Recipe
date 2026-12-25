<script setup lang="ts">
import AuthCard from '@/components/shared/AuthCard.vue'
import FormField from '@/components/shared/FormField.vue'
import SubmitButton from '@/components/shared/SubmitButton.vue'
import Alert from '@/components/ui/Alert.vue'
import Input from '@/components/ui/Input.vue'
import { validateEmail } from '@/domain/rules'

useSeoMeta({ title: 'Reset password', robots: 'noindex' })

const { auth } = useContainer()
const sent = ref(false)

const { errors, formError, submitting, defineField, onSubmit } = useAppForm({ email: validateEmail }, { email: '' })
const [email, emailAttrs] = defineField('email')
const submit = onSubmit(async (values) => {
  await auth.forgotPassword(values.email.trim())
  sent.value = true // the server answers the same whether or not the account exists
})
</script>

<template>
  <AuthCard title="Reset your password" subtitle="We will email you a link that works once, for one hour.">
    <Alert v-if="sent" variant="success">If that email is registered, a reset link is on its way. Check your inbox.</Alert>
    <form v-else class="space-y-4" novalidate @submit.prevent="submit">
      <Alert v-if="formError" variant="error">{{ formError }}</Alert>
      <FormField v-slot="{ id, invalid, describedBy }" label="Email" :error="errors.email">
        <Input :id="id" v-model="email" v-bind="emailAttrs" type="email" autocomplete="email" :aria-invalid="invalid" :aria-describedby="describedBy" />
      </FormField>
      <SubmitButton class="w-full" :loading="submitting">Send reset link</SubmitButton>
    </form>
    <template #footer><NuxtLink :to="paths.login" class="font-semibold text-primary hover:underline">Back to sign in</NuxtLink></template>
  </AuthCard>
</template>
