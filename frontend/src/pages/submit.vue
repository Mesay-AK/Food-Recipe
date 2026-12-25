<script setup lang="ts">
import ImagePicker from '@/components/recipe/ImagePicker.vue'
import FormField from '@/components/shared/FormField.vue'
import PageHeader from '@/components/shared/PageHeader.vue'
import SubmitButton from '@/components/shared/SubmitButton.vue'
import Alert from '@/components/ui/Alert.vue'
import Input from '@/components/ui/Input.vue'
import Textarea from '@/components/ui/Textarea.vue'
import { ValidationError } from '@/application/publishingService'
import { DESCRIPTION_MAX, TITLE_MAX, validateDescription, validateImages, validateTitle } from '@/domain/rules'

definePageMeta({ middleware: 'auth' })
useSeoMeta({ title: 'Share a recipe', robots: 'noindex' })

const { publishing } = useContainer()

const { errors, formError, submitting, defineField, setFieldError, onSubmit } = useAppForm(
  { title: validateTitle, description: validateDescription },
  { title: '', description: '' },
)
const [title, titleAttrs] = defineField('title')
const [description, descriptionAttrs] = defineField('description')

// Photos are not form text: keep the File objects out of reactive proxies (browsers reject
// a proxied File in FormData, createObjectURL and friends) and validate them on submit.
const images = shallowRef<File[]>([])
const imagesError = ref('')

const submit = onSubmit(
  async (values) => {
    imagesError.value = validateImages(images.value) ?? ''
    if (imagesError.value) return
    const created = await publishing.publish({ title: values.title, description: values.description, images: images.value })
    await navigateTo({ path: paths.manage(created.id), query: { created: '1' } })
  },
  (e) => {
    if (e instanceof ValidationError) {
      if (e.fields.title) setFieldError('title', e.fields.title)
      if (e.fields.description) setFieldError('description', e.fields.description)
      imagesError.value = e.fields.images ?? ''
      return true
    }
    return false
  },
)
</script>

<template>
  <div class="mx-auto max-w-2xl space-y-8">
    <PageHeader title="Share a recipe" description="Add a title, a short description and photos of the finished dish." />

    <form class="space-y-6" novalidate @submit.prevent="submit">
      <Alert v-if="formError" variant="error">{{ formError }}</Alert>

      <FormField v-slot="{ id, invalid, describedBy }" label="Title" :error="errors.title">
        <Input :id="id" v-model="title" v-bind="titleAttrs" :maxlength="TITLE_MAX + 20" :aria-invalid="invalid" :aria-describedby="describedBy" />
      </FormField>

      <FormField v-slot="{ id, invalid, describedBy }" label="Description" :hint="`${(description ?? '').length} / ${DESCRIPTION_MAX}`" :error="errors.description">
        <Textarea :id="id" v-model="description" v-bind="descriptionAttrs" :aria-invalid="invalid" :aria-describedby="describedBy" />
      </FormField>

      <FormField v-slot="{ id, invalid, describedBy }" label="Photos" :error="imagesError">
        <ImagePicker v-model="images" :input-id="id" :invalid="invalid" :described-by="describedBy" />
      </FormField>

      <Alert variant="info">
        Ingredients and method steps cannot be added here yet; this form saves a recipe's title,
        description and photos. (The database already has tables for them.)
      </Alert>

      <SubmitButton size="lg" :loading="submitting">Publish recipe</SubmitButton>
    </form>
  </div>
</template>
