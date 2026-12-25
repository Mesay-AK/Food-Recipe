<script setup lang="ts">
import AuthCard from '@/components/shared/AuthCard.vue'
import FormField from '@/components/shared/FormField.vue'
import SubmitButton from '@/components/shared/SubmitButton.vue'
import Alert from '@/components/ui/Alert.vue'
import Input from '@/components/ui/Input.vue'
import { validatePassword } from '@/domain/rules'
import { ApiError } from '@/infrastructure/graphql/apiError'

useSeoMeta({ title: 'New password', robots: 'noindex' })

const route = useRoute()
const { auth } = useContainer()
// The link in the password-reset email is /reset-password?token=... (see the backend mailer).
const token = typeof route.query.token === 'string' ? route.query.token : ''
const linkInvalid = ref(!token)

const { errors, formError, submitting, defineField, onSubmit } = useAppForm(
  {
    password: validatePassword,
    confirm: (v: string, values) => (v === values.password ? null : 'Passwords do not match'),
  },
  { password: '', confirm: '' },
)
const [password, passwordAttrs] = defineField('password')
const [confirm, confirmAttrs] = defineField('confirm')

const submit = onSubmit(
  async (values) => {
    await auth.resetPassword(token, values.password)
    await navigateTo({ path: paths.login, query: { reset: '1' } }, { replace: true })
  },
  (e) => {
    if (e instanceof ApiError && e.code === 'invalid_reset_token') {
      linkInvalid.value = true
      return true
    }
    return false
  },
)
</script>

<template>
  <AuthCard title="Choose a new password">
    <div v-if="linkInvalid" class="space-y-4">
      <Alert variant="error">This reset link is invalid or has expired.</Alert>
      <NuxtLink :to="paths.forgotPassword" class="block text-center text-sm font-semibold text-primary hover:underline">Request a new link</NuxtLink>
    </div>
    <form v-else class="space-y-4" novalidate @submit.prevent="submit">
      <Alert v-if="formError" variant="error">{{ formError }}</Alert>
      <FormField v-slot="{ id, invalid, describedBy }" label="New password" hint="At least 8 characters." :error="errors.password">
        <Input :id="id" v-model="password" v-bind="passwordAttrs" type="password" autocomplete="new-password" :aria-invalid="invalid" :aria-describedby="describedBy" />
      </FormField>
      <FormField v-slot="{ id, invalid, describedBy }" label="Confirm new password" :error="errors.confirm">
        <Input :id="id" v-model="confirm" v-bind="confirmAttrs" type="password" autocomplete="new-password" :aria-invalid="invalid" :aria-describedby="describedBy" />
      </FormField>
      <SubmitButton class="w-full" :loading="submitting">Update password</SubmitButton>
    </form>
  </AuthCard>
</template>
