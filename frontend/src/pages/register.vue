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
import { safeRedirect, validateEmail, validateName, validatePassword } from '@/domain/rules'
import { ApiError } from '@/infrastructure/http/apiClient'

const route = useRoute()
const router = useRouter()
const { register } = useSession()
const form = useForm(['name', 'email', 'password'])
const name = ref('')
const email = ref('')
const password = ref('')

function onSubmit() {
  const ok = form.validate({
    name: validateName(name.value),
    email: validateEmail(email.value),
    password: validatePassword(password.value),
  })
  if (!ok) return
  void form.submit(
    async () => {
      await register({ name: name.value.trim(), email: email.value.trim(), password: password.value })
      await router.replace(safeRedirect(route.query.redirect))
    },
    (e) => {
      if (e instanceof ApiError && e.code === 'email_taken') {
        form.errors.email = 'An account with this email already exists.'
        return true
      }
      return false
    },
  )
}
</script>

<template>
  <AuthCard title="Create your account" subtitle="Join Beautiful Plate to share and collect recipes.">
    <form class="space-y-4" novalidate @submit.prevent="onSubmit">
      <Alert v-if="form.formError.value" variant="error">{{ form.formError.value }}</Alert>
      <FormField v-slot="{ id, invalid, describedBy }" label="Name" :error="form.errors.name">
        <Input :id="id" v-model="name" autocomplete="name" :aria-invalid="invalid" :aria-describedby="describedBy" />
      </FormField>
      <FormField v-slot="{ id, invalid, describedBy }" label="Email" :error="form.errors.email">
        <Input :id="id" v-model="email" type="email" autocomplete="email" :aria-invalid="invalid" :aria-describedby="describedBy" />
      </FormField>
      <FormField v-slot="{ id, invalid, describedBy }" label="Password" hint="At least 8 characters." :error="form.errors.password">
        <Input :id="id" v-model="password" type="password" autocomplete="new-password" :aria-invalid="invalid" :aria-describedby="describedBy" />
      </FormField>
      <SubmitButton class="w-full" :loading="form.submitting.value">Create account</SubmitButton>
    </form>
    <template #footer>
      Already have an account?
      <RouterLink :to="{ name: 'login', query: route.query.redirect ? { redirect: String(route.query.redirect) } : {} }" class="font-semibold text-primary hover:underline">Sign in</RouterLink>
    </template>
  </AuthCard>
</template>
