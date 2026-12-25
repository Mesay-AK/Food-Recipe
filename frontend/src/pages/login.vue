<script setup lang="ts">
import AuthCard from '@/components/shared/AuthCard.vue'
import FormField from '@/components/shared/FormField.vue'
import SubmitButton from '@/components/shared/SubmitButton.vue'
import Alert from '@/components/ui/Alert.vue'
import Input from '@/components/ui/Input.vue'
import { safeRedirect, validateEmail } from '@/domain/rules'

definePageMeta({ middleware: 'guest' })
useSeoMeta({ title: 'Sign in', robots: 'noindex' })

const route = useRoute()
const { login } = useSession()

const { errors, formError, submitting, defineField, onSubmit } = useAppForm(
  { email: validateEmail, password: (v: string) => (v ? null : 'Enter your password') },
  { email: '', password: '' },
)
const [email, emailAttrs] = defineField('email')
const [password, passwordAttrs] = defineField('password')

const redirect = computed(() => (route.query.redirect ? { redirect: String(route.query.redirect) } : {}))
const submit = onSubmit(async (values) => {
  await login(values.email.trim(), values.password)
  await navigateTo(safeRedirect(route.query.redirect), { replace: true })
})
</script>

<template>
  <AuthCard title="Welcome back" subtitle="Sign in to save recipes, buy premium ones and share your own.">
    <form class="space-y-4" novalidate @submit.prevent="submit">
      <Alert v-if="route.query.reset" variant="success">Password updated. Sign in with your new password.</Alert>
      <Alert v-if="formError" variant="error">{{ formError }}</Alert>
      <FormField v-slot="{ id, invalid, describedBy }" label="Email" :error="errors.email">
        <Input :id="id" v-model="email" v-bind="emailAttrs" type="email" autocomplete="email" :aria-invalid="invalid" :aria-describedby="describedBy" />
      </FormField>
      <FormField v-slot="{ id, invalid, describedBy }" label="Password" :error="errors.password">
        <Input :id="id" v-model="password" v-bind="passwordAttrs" type="password" autocomplete="current-password" :aria-invalid="invalid" :aria-describedby="describedBy" />
      </FormField>
      <div class="text-right text-sm">
        <NuxtLink :to="paths.forgotPassword" class="font-semibold text-primary hover:underline">Forgot password?</NuxtLink>
      </div>
      <SubmitButton class="w-full" :loading="submitting">Sign in</SubmitButton>
    </form>
    <template #footer>
      New here?
      <NuxtLink :to="{ path: paths.register, query: redirect }" class="font-semibold text-primary hover:underline">Create an account</NuxtLink>
    </template>
  </AuthCard>
</template>
