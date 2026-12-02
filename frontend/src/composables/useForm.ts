import { reactive, ref } from 'vue'
import { ApiError } from '@/infrastructure/http/apiClient'

/** Friendly wording for the API's stable error codes. Anything else shows the server's message. */
const MESSAGES: Record<string, string> = {
  invalid_credentials: 'That email and password do not match.',
  too_many_requests: 'Too many attempts. Please wait a moment and try again.',
  email_taken: 'An account with this email already exists.',
  invalid_reset_token: 'This reset link is invalid or has expired. Request a new one.',
  payload_too_large: 'That upload is too large.',
  forbidden: 'You do not have permission to do that.',
  not_for_sale: 'This recipe is not for sale.',
  own_recipe: 'You cannot buy your own recipe.',
  already_purchased: 'You already own this recipe.',
}

export function messageFor(error: unknown): string {
  if (error instanceof ApiError) {
    if (error.code === 'internal_error' || error.code === 'unknown') return 'Something went wrong on our side. Please try again.'
    return MESSAGES[error.code] ?? error.message
  }
  if (error instanceof TypeError) return 'Could not reach the server. Check your connection.'
  return 'Something went wrong. Please try again.'
}

/**
 * Shared state for every form: per-field errors, one form-level error, and a busy flag
 * that prevents double submits.
 */
export function useForm<K extends string>(fields: readonly K[]) {
  const errors = reactive(Object.fromEntries(fields.map((f) => [f, ''])) as Record<K, string>) as Record<K, string>
  const formError = ref('')
  const submitting = ref(false)

  function clear() {
    for (const f of fields) errors[f] = ''
    formError.value = ''
  }

  /** Runs `action` once at a time; failures become `formError` unless `onError` handles them. */
  async function submit(action: () => Promise<void>, onError?: (e: unknown) => boolean) {
    if (submitting.value) return
    clear()
    submitting.value = true
    try {
      await action()
    } catch (e) {
      if (!onError?.(e)) formError.value = messageFor(e)
    } finally {
      submitting.value = false
    }
  }

  /** Records field errors; returns true when there were none. */
  function validate(rules: Partial<Record<K, string | null>>): boolean {
    clear()
    let ok = true
    for (const [field, message] of Object.entries(rules) as Array<[K, string | null]>) {
      if (message) {
        errors[field] = message
        ok = false
      }
    }
    return ok
  }

  return { errors, formError, submitting, submit, validate, clear }
}
