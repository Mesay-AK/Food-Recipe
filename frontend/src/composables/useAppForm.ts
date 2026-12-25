import { useForm } from 'vee-validate'
import type { Rule } from '@/domain/rules'

/**
 * A field rule: an error message, or null when the value is fine. Most are the shared ones from
 * domain/rules.ts; a rule can also look at the other fields (e.g. "passwords match").
 */
type FieldRule<V, T> = (value: V, values: T) => Rule

/**
 * Forms for every page: VeeValidate decides when to validate and keeps the errors, the rules
 * themselves are the shared ones in domain/rules.ts (the same ones the server enforces).
 * On top of that: one busy flag that stops double submits, and one form-level error for
 * failures that belong to no field (wrong password, server down).
 */
export function useAppForm<T extends Record<string, unknown>>(rules: { [K in keyof T]?: FieldRule<T[K], T> }, initialValues: T) {
  const validationSchema = Object.fromEntries(
    Object.entries(rules).map(([field, rule]) => [
      field,
      (value: unknown, ctx: { form: unknown }) => (rule as FieldRule<unknown, T>)(value, ctx.form as T) ?? true,
    ]),
  )
  const form = useForm<T>({ validationSchema: validationSchema as never, initialValues: initialValues as never })

  const formError = ref('')
  const submitting = ref(false)

  /**
   * The submit handler: runs `action` only when every rule passes. If it throws, `onError` may
   * claim the error (return true, e.g. after pointing it at a field with setFieldError);
   * otherwise it becomes `formError`.
   */
  function onSubmit(action: (values: T) => Promise<void>, onError?: (error: unknown) => boolean) {
    return form.handleSubmit(async (values) => {
      if (submitting.value) return
      formError.value = ''
      submitting.value = true
      try {
        await action(values as T)
      } catch (e) {
        if (!onError?.(e)) formError.value = messageFor(e)
      } finally {
        submitting.value = false
      }
    })
  }

  return { ...form, formError, submitting, onSubmit }
}
