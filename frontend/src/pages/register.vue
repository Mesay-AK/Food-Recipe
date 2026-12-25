<script setup lang="ts">
import AuthCard from '@/components/shared/AuthCard.vue'
import FormField from '@/components/shared/FormField.vue'
import SubmitButton from '@/components/shared/SubmitButton.vue'
import Alert from '@/components/ui/Alert.vue'
import Input from '@/components/ui/Input.vue'
import { safeRedirect, validateEmail, validateName, validatePassword } from '@/domain/rules'
import { ApiError } from '@/infrastructure/graphql/apiError'

definePageMeta({ middleware: 'guest' })
useSeoMeta({ title: 'Create account', robots: 'noindex' })

const route = useRoute()
const { register } = useSession()

const { errors, formError, submitting, defineField, setFieldError, onSubmit } = useAppForm(
  { name: validateName, email: validateEmail, password: validatePassword },
  { name: '', email: '', password: '' },
)
const [name, nameAttrs] = defineField('name')
const [email, emailAttrs] = defineField('email')
const [password, passwordAttrs] = defineField('password')

const redirect = computed(() => (route.query.redirect ? { redirect: String(route.query.redirect) } : {}))
const submit = onSubmit(
  async (values) => {
    await register({ name: values.name.trim(), email: values.email.trim(), password: values.password })
    await navigateTo(safeRedirect(route.query.redirect), { replace: true })
  },
  (e) => {
    if (e instanceof ApiError && e.code === 'email_taken') {
      setFieldError('email', 'An account with this email already exists.')
      return true
    }
    return false
  },
)
</script>

<template>
  <AuthCard title="Create your account" subtitle="Join Beautiful Plate to share and collect recipes.">
    <form class="space-y-4" novalidate @submit.prevent="submit">
      <Alert v-if="formError" variant="error">{{ formError }}</Alert>
      <FormField v-slot="{ id, invalid, describedBy }" label="Name" :error="errors.name">
        <Input :id="id" v-model="name" v-bind="nameAttrs" autocomplete="name" :aria-invalid="invalid" :aria-describedby="describedBy" />
      </FormField>
      <FormField v-slot="{ id, invalid, describedBy }" label="Email" :error="errors.email">
        <Input :id="id" v-model="email" v-bind="emailAttrs" type="email" autocomplete="email" :aria-invalid="invalid" :aria-describedby="describedBy" />
      </FormField>
      <FormField v-slot="{ id, invalid, describedBy }" label="Password" hint="At least 8 characters." :error="errors.password">
        <Input :id="id" v-model="password" v-bind="passwordAttrs" type="password" autocomplete="new-password" :aria-invalid="invalid" :aria-describedby="describedBy" />
      </FormField>
      <SubmitButton class="w-full" :loading="submitting">Create account</SubmitButton>
    </form>
    <template #footer>
      Already have an account?
      <NuxtLink :to="{ path: paths.login, query: redirect }" class="font-semibold text-primary hover:underline">Sign in</NuxtLink>
    </template>
  </AuthCard>
</template>
