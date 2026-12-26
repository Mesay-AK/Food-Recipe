<script setup lang="ts">
import { Trash2 } from 'lucide-vue-next'
import FormField from '@/components/shared/FormField.vue'
import SubmitButton from '@/components/shared/SubmitButton.vue'
import Alert from '@/components/ui/Alert.vue'
import Textarea from '@/components/ui/Textarea.vue'
import Button from '@/components/ui/button/Button.vue'
import { COMMENT_MAX, timeAgo, validateComment, type Comment } from '@/domain/social'

const props = defineProps<{
  comments: readonly Comment[] | undefined
  signedIn: boolean
  currentUserId: string | null
  /** Posts the comment; throws when it is refused, resolves false when the reader had to sign in first. */
  add: (body: string) => Promise<boolean>
}>()
const emit = defineEmits<{ remove: [id: string]; signIn: [] }>()

const { errors, formError, submitting, defineField, resetForm, onSubmit } = useAppForm({ body: validateComment }, { body: '' })
const [body, bodyAttrs] = defineField('body')

const submit = onSubmit(async (values) => {
  if (await props.add(values.body)) resetForm()
})
</script>

<template>
  <section class="space-y-6" aria-labelledby="comments-heading">
    <h2 id="comments-heading" class="font-serif text-2xl font-semibold">Comments <span v-if="comments" class="text-muted-foreground">({{ comments.length }})</span></h2>

    <form v-if="signedIn" class="space-y-3" novalidate @submit.prevent="submit">
      <Alert v-if="formError" variant="error">{{ formError }}</Alert>
      <FormField v-slot="{ id, invalid, describedBy }" label="Add a comment" :hint="`${(body ?? '').length} / ${COMMENT_MAX}`" :error="errors.body">
        <Textarea :id="id" v-model="body" v-bind="bodyAttrs" rows="3" placeholder="How did it turn out?" :aria-invalid="invalid" :aria-describedby="describedBy" />
      </FormField>
      <SubmitButton :loading="submitting">Post comment</SubmitButton>
    </form>
    <p v-else class="rounded-2xl border border-border bg-card p-4 text-sm text-muted-foreground">
      <button type="button" class="font-semibold text-primary hover:underline cursor-pointer" @click="emit('signIn')">Sign in</button>
      to leave a comment.
    </p>

    <ul v-if="comments?.length" class="space-y-4">
      <li v-for="c in comments" :key="c.id" class="rounded-2xl border border-border bg-card p-4 shadow-soft">
        <div class="flex items-center justify-between gap-3">
          <p class="text-sm">
            <NuxtLink :to="paths.creator(c.authorId)" class="font-semibold hover:underline">{{ c.authorName }}</NuxtLink>
            <span class="text-muted-foreground"> · {{ timeAgo(c.createdAt) }}</span>
          </p>
          <Button v-if="c.authorId === currentUserId" variant="ghost" size="sm" aria-label="Delete your comment" @click="emit('remove', c.id)"><Trash2 /> Delete</Button>
        </div>
        <!-- Rendered as text (never HTML); line breaks are kept. -->
        <p class="mt-2 whitespace-pre-line break-words text-[15px]">{{ c.body }}</p>
      </li>
    </ul>
    <p v-else-if="comments" class="text-sm text-muted-foreground">No comments yet. Be the first.</p>
  </section>
</template>
