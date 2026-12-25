<script setup lang="ts">
import { ref, shallowRef } from 'vue'
import { useRouter } from 'vue-router'
import ImagePicker from '@/components/recipe/ImagePicker.vue'
import FormField from '@/components/shared/FormField.vue'
import PageHeader from '@/components/shared/PageHeader.vue'
import SubmitButton from '@/components/shared/SubmitButton.vue'
import Alert from '@/components/ui/Alert.vue'
import Input from '@/components/ui/Input.vue'
import Textarea from '@/components/ui/Textarea.vue'
import { ValidationError } from '@/application/publishingService'
import { useContainer } from '@/composables/useContainer'
import { useForm } from '@/composables/useForm'
import { DESCRIPTION_MAX, TITLE_MAX } from '@/domain/rules'

const { publishing } = useContainer()
const router = useRouter()
const form = useForm(['title', 'description', 'images'])
const title = ref('')
const description = ref('')
const images = shallowRef<File[]>([]) // shallow: File objects must stay unproxied

function onSubmit() {
  const input = { title: title.value, description: description.value, images: images.value }
  const fields = publishing.check(input)
  if (!form.validate({ title: fields.title, description: fields.description, images: fields.images })) return
  void form.submit(
    async () => {
      const created = await publishing.publish(input)
      await router.push({ name: 'manage-recipe', params: { id: created.id }, query: { created: '1' } })
    },
    (e) => {
      if (e instanceof ValidationError) {
        Object.assign(form.errors, e.fields)
        return true
      }
      return false
    },
  )
}
</script>

<template>
  <div class="mx-auto max-w-2xl space-y-8">
    <PageHeader title="Share a recipe" description="Add a title, a short description and photos of the finished dish." />

    <form class="space-y-6" novalidate @submit.prevent="onSubmit">
      <Alert v-if="form.formError.value" variant="error">{{ form.formError.value }}</Alert>

      <FormField v-slot="{ id, invalid, describedBy }" label="Title" :error="form.errors.title">
        <Input :id="id" v-model="title" :maxlength="TITLE_MAX + 20" :aria-invalid="invalid" :aria-describedby="describedBy" />
      </FormField>

      <FormField v-slot="{ id, invalid, describedBy }" label="Description" :hint="`${description.length} / ${DESCRIPTION_MAX}`" :error="form.errors.description">
        <Textarea :id="id" v-model="description" :aria-invalid="invalid" :aria-describedby="describedBy" />
      </FormField>

      <FormField v-slot="{ id, invalid, describedBy }" label="Photos" :error="form.errors.images">
        <ImagePicker v-model="images" :input-id="id" :invalid="invalid" :described-by="describedBy" />
      </FormField>

      <Alert variant="info">
        Ingredients and method steps cannot be added here yet: the server currently stores a recipe's title,
        description and photos.
      </Alert>

      <SubmitButton size="lg" :loading="form.submitting.value">Publish recipe</SubmitButton>
    </form>
  </div>
</template>
