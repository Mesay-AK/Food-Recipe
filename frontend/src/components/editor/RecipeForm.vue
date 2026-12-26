<script setup lang="ts">
import ImagePicker from '@/components/recipe/ImagePicker.vue'
import FormField from '@/components/shared/FormField.vue'
import SubmitButton from '@/components/shared/SubmitButton.vue'
import Alert from '@/components/ui/Alert.vue'
import Input from '@/components/ui/Input.vue'
import Textarea from '@/components/ui/Textarea.vue'
import { ValidationError } from '@/application/publishingService'
import type { Category } from '@/domain/catalogue'
import {
  DESCRIPTION_MAX,
  DIFFICULTIES,
  TITLE_MAX,
  validateMinutes,
  validatePrice,
  validateServings,
  validateTags,
  type DraftErrors,
  type RecipeDraft,
} from '@/domain/recipeDraft'
import { validateDescription, validateTitle } from '@/domain/rules'
import IngredientEditor from './IngredientEditor.vue'
import StepEditor from './StepEditor.vue'

/**
 * The create/edit form. The text fields use VeeValidate like every other form; the two lists
 * (ingredients, steps) are validated by the domain, because their errors belong to rows.
 * `action` does the saving (publish or update) and may throw; the form shows what went wrong.
 */
const props = defineProps<{
  initial: RecipeDraft
  categories: readonly Category[]
  submitLabel: string
  /** Show the photo picker (creating only; photos of an existing recipe are managed on their own page). */
  withPhotos?: boolean
  action: (draft: RecipeDraft, images: File[]) => Promise<void>
}>()

const { errors, formError, submitting, defineField, setFieldError, onSubmit } = useAppForm(
  {
    title: validateTitle,
    description: validateDescription,
    prepMinutes: (v: string) => validateMinutes('Prep time', v),
    cookMinutes: (v: string) => validateMinutes('Cook time', v),
    servings: validateServings,
    price: validatePrice,
    tags: validateTags,
  },
  {
    title: props.initial.title,
    description: props.initial.description,
    categoryId: props.initial.categoryId,
    prepMinutes: props.initial.prepMinutes,
    cookMinutes: props.initial.cookMinutes,
    servings: props.initial.servings,
    difficulty: props.initial.difficulty,
    price: props.initial.price,
    tags: props.initial.tags,
  },
)
const [title, titleAttrs] = defineField('title')
const [description, descriptionAttrs] = defineField('description')
const [categoryId] = defineField('categoryId')
const [prepMinutes, prepAttrs] = defineField('prepMinutes')
const [cookMinutes, cookAttrs] = defineField('cookMinutes')
const [servings, servingsAttrs] = defineField('servings')
const [difficulty] = defineField('difficulty')
const [price, priceAttrs] = defineField('price')
const [tags, tagsAttrs] = defineField('tags')

const ingredients = ref(props.initial.ingredients)
const steps = ref(props.initial.steps)
const rowErrors = ref<DraftErrors>({ fields: {}, ingredients: {}, steps: {} })
// Photos are File objects: keep them out of reactive proxies (see ImagePicker).
const images = shallowRef<File[]>([])
const imagesError = ref('')

const selectClass =
  'h-10 w-full rounded-full border border-border bg-card px-4 text-sm text-foreground transition-colors focus-visible:border-primary'

const submit = onSubmit(
  async (values) => {
    rowErrors.value = { fields: {}, ingredients: {}, steps: {} }
    imagesError.value = ''
    await props.action({ ...values, ingredients: ingredients.value, steps: steps.value }, images.value)
  },
  (e) => {
    if (!(e instanceof ValidationError)) return false
    rowErrors.value = e.errors
    imagesError.value = e.images
    for (const [field, message] of Object.entries(e.errors.fields)) setFieldError(field as 'title', message)
    return true
  },
)
</script>

<template>
  <form class="space-y-10" novalidate @submit.prevent="submit">
    <Alert v-if="formError" variant="error">{{ formError }}</Alert>

    <section class="space-y-5" aria-labelledby="basics">
      <h2 id="basics" class="font-serif text-2xl font-semibold">The basics</h2>
      <FormField v-slot="{ id, invalid, describedBy }" label="Title" :error="errors.title">
        <Input :id="id" v-model="title" v-bind="titleAttrs" :maxlength="TITLE_MAX + 20" :aria-invalid="invalid" :aria-describedby="describedBy" />
      </FormField>
      <FormField v-slot="{ id, invalid, describedBy }" label="Description" :hint="`${(description ?? '').length} / ${DESCRIPTION_MAX}`" :error="errors.description">
        <Textarea :id="id" v-model="description" v-bind="descriptionAttrs" rows="4" :aria-invalid="invalid" :aria-describedby="describedBy" />
      </FormField>
      <div class="grid gap-5 sm:grid-cols-2">
        <FormField v-slot="{ id }" label="Category">
          <select :id="id" v-model="categoryId" :class="selectClass">
            <option value="">No category</option>
            <option v-for="c in categories" :key="c.id" :value="c.id">{{ c.name }}</option>
          </select>
        </FormField>
        <FormField v-slot="{ id }" label="Difficulty">
          <select :id="id" v-model="difficulty" :class="[selectClass, 'capitalize']">
            <option v-for="d in DIFFICULTIES" :key="d" :value="d">{{ d }}</option>
          </select>
        </FormField>
      </div>
      <div class="grid gap-5 sm:grid-cols-3">
        <FormField v-slot="{ id, invalid, describedBy }" label="Prep time (min)" :error="errors.prepMinutes">
          <Input :id="id" v-model="prepMinutes" v-bind="prepAttrs" inputmode="numeric" :aria-invalid="invalid" :aria-describedby="describedBy" />
        </FormField>
        <FormField v-slot="{ id, invalid, describedBy }" label="Cook time (min)" :error="errors.cookMinutes">
          <Input :id="id" v-model="cookMinutes" v-bind="cookAttrs" inputmode="numeric" :aria-invalid="invalid" :aria-describedby="describedBy" />
        </FormField>
        <FormField v-slot="{ id, invalid, describedBy }" label="Servings" :error="errors.servings">
          <Input :id="id" v-model="servings" v-bind="servingsAttrs" inputmode="numeric" :aria-invalid="invalid" :aria-describedby="describedBy" />
        </FormField>
      </div>
      <div class="grid gap-5 sm:grid-cols-2">
        <FormField v-slot="{ id, invalid, describedBy }" label="Tags" hint="Separate with commas, e.g. vegan, spicy" :error="errors.tags">
          <Input :id="id" v-model="tags" v-bind="tagsAttrs" :aria-invalid="invalid" :aria-describedby="describedBy" />
        </FormField>
        <FormField v-slot="{ id, invalid, describedBy }" label="Price (ETB)" hint="Leave empty to share it for free" :error="errors.price">
          <Input :id="id" v-model="price" v-bind="priceAttrs" inputmode="decimal" :aria-invalid="invalid" :aria-describedby="describedBy" />
        </FormField>
      </div>
    </section>

    <section v-if="withPhotos" class="space-y-3" aria-labelledby="photos">
      <h2 id="photos" class="font-serif text-2xl font-semibold">Photos</h2>
      <FormField v-slot="{ id, invalid, describedBy }" label="Photos (the first is the cover)" :error="imagesError">
        <ImagePicker v-model="images" :input-id="id" :invalid="invalid" :described-by="describedBy" />
      </FormField>
    </section>

    <section class="space-y-3" aria-labelledby="ingredients">
      <h2 id="ingredients" class="font-serif text-2xl font-semibold">Ingredients</h2>
      <p class="text-sm text-muted-foreground">Leave the quantity empty for “to taste”. Quantities scale with the serving selector.</p>
      <IngredientEditor v-model="ingredients" :errors="rowErrors.ingredients" :list-error="rowErrors.ingredientList" />
    </section>

    <section class="space-y-3" aria-labelledby="steps">
      <h2 id="steps" class="font-serif text-2xl font-semibold">Method</h2>
      <StepEditor v-model="steps" :errors="rowErrors.steps" :list-error="rowErrors.stepList" />
    </section>

    <SubmitButton size="lg" :loading="submitting">{{ submitLabel }}</SubmitButton>
  </form>
</template>
