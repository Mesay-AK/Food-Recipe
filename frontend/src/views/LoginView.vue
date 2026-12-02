<script setup lang="ts">
import { ref } from 'vue'
import { RouterLink, useRoute, useRouter } from 'vue-router'
import AuthCard from '@/components/shared/AuthCard.vue'
import FormField from '@/components/shared/FormField.vue'
import SubmitButton from '@/components/shared/SubmitButton.vue'
import Alert from '@/components/ui/Alert.vue'
import Input from '@/components/ui/Input.vue'
import { useForm } from '@/composables/useForm'
import { useSession } from '@/composables/useSession'
import { safeRedirect, validateEmail } from '@/domain/rules'

const route = useRoute()
const router = useRouter()
const { login } = useSession()
const form = useForm(['email', 'password'])
const email = ref('')
const password = ref('')

function onSubmit() {
  const ok = form.validate({ email: validateEmail(email.value), password: password.value ? null : 'Enter your password' })
  if (!ok) return
  void form.submit(async () => {
    await login(email.value.trim(), password.value)
    await router.replace(safeRedirect(route.query.redirect))
  })
}
</script>

<template>
  <AuthCard title="Welcome back" subtitle="Sign in to save recipes, buy premium ones and share your own.">
    <form class="space-y-4" novalidate @submit.prevent="onSubmit">
      <Alert v-if="route.query.reset" variant="success">Password updated. Sign in with your new password.</Alert>
      <Alert v-if="form.formError.value" variant="error">{{ form.formError.value }}</Alert>
      <FormField v-slot="{ id, invalid, describedBy }" label="Email" :error="form.errors.email">
        <Input :id="id" v-model="email" type="email" autocomplete="email" :aria-invalid="invalid" :aria-describedby="describedBy" />
      </FormField>
      <FormField v-slot="{ id, invalid, describedBy }" label="Password" :error="form.errors.password">
        <Input :id="id" v-model="password" type="password" autocomplete="current-password" :aria-invalid="invalid" :aria-describedby="describedBy" />
      </FormField>
      <div class="text-right text-sm">
        <RouterLink :to="{ name: 'forgot-password' }" class="font-semibold text-primary hover:underline">Forgot password?</RouterLink>
      </div>
      <SubmitButton class="w-full" :loading="form.submitting.value">Sign in</SubmitButton>
    </form>
    <template #footer>
      New here?
      <RouterLink :to="{ name: 'register', query: route.query.redirect ? { redirect: String(route.query.redirect) } : {} }" class="font-semibold text-primary hover:underline">Create an account</RouterLink>
    </template>
  </AuthCard>
</template>
