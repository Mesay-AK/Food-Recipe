<script setup lang="ts">
import { ref } from 'vue'
import { RouterLink, useRoute, useRouter } from 'vue-router'
import AuthCard from '@/components/shared/AuthCard.vue'
import FormField from '@/components/shared/FormField.vue'
import SubmitButton from '@/components/shared/SubmitButton.vue'
import Alert from '@/components/ui/Alert.vue'
import Input from '@/components/ui/Input.vue'
import { useContainer } from '@/composables/useContainer'
import { useForm } from '@/composables/useForm'
import { validatePassword } from '@/domain/rules'
import { ApiError } from '@/infrastructure/http/apiClient'

const route = useRoute()
const router = useRouter()
const { auth } = useContainer()
const token = typeof route.query.token === 'string' ? route.query.token : ''
const form = useForm(['password', 'confirm'])
const password = ref('')
const confirm = ref('')
const linkInvalid = ref(!token)

function onSubmit() {
  const ok = form.validate({
    password: validatePassword(password.value),
    confirm: confirm.value === password.value ? null : 'Passwords do not match',
  })
  if (!ok) return
  void form.submit(
    async () => {
      await auth.resetPassword(token, password.value)
      await router.replace({ name: 'login', query: { reset: '1' } })
    },
    (e) => {
      if (e instanceof ApiError && e.code === 'invalid_reset_token') {
        linkInvalid.value = true
        return true
      }
      return false
    },
  )
}
</script>

<template>
  <AuthCard title="Choose a new password">
    <div v-if="linkInvalid" class="space-y-4">
      <Alert variant="error">This reset link is invalid or has expired.</Alert>
      <RouterLink :to="{ name: 'forgot-password' }" class="block text-center text-sm font-semibold text-primary hover:underline">Request a new link</RouterLink>
    </div>
    <form v-else class="space-y-4" novalidate @submit.prevent="onSubmit">
      <Alert v-if="form.formError.value" variant="error">{{ form.formError.value }}</Alert>
      <FormField v-slot="{ id, invalid, describedBy }" label="New password" hint="At least 8 characters." :error="form.errors.password">
        <Input :id="id" v-model="password" type="password" autocomplete="new-password" :aria-invalid="invalid" :aria-describedby="describedBy" />
      </FormField>
      <FormField v-slot="{ id, invalid, describedBy }" label="Confirm new password" :error="form.errors.confirm">
        <Input :id="id" v-model="confirm" type="password" autocomplete="new-password" :aria-invalid="invalid" :aria-describedby="describedBy" />
      </FormField>
      <SubmitButton class="w-full" :loading="form.submitting.value">Update password</SubmitButton>
    </form>
  </AuthCard>
</template>
