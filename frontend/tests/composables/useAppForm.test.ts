import { describe, expect, it } from 'vitest'
import { useAppForm } from '~/composables/useAppForm'
import { messageFor } from '~/utils/errors'
import { ApiError } from '@/infrastructure/graphql/apiError'
import { validateEmail, validatePassword } from '@/domain/rules'

describe('messageFor', () => {
  it('uses friendly wording for known codes, the server message for others', () => {
    expect(messageFor(new ApiError('invalid_credentials', 'Invalid email or password'))).toMatch(/do not match/)
    expect(messageFor(new ApiError('invalid_input', 'password must be 8-72 characters'))).toBe('password must be 8-72 characters')
  })
  it('never shows server internals', () => {
    for (const code of ['internal_error', 'unknown', 'unexpected']) {
      expect(messageFor(new ApiError(code, 'pq: password authentication failed'))).not.toMatch(/pq:/)
    }
  })
  it('explains network failures', () => {
    expect(messageFor(new TypeError('Failed to fetch'))).toMatch(/reach the server/)
  })
})

describe('useAppForm', () => {
  const make = () => useAppForm({ email: validateEmail, password: validatePassword }, { email: '', password: '' })

  it('runs the action only when every rule passes, and reports the errors', async () => {
    const form = make()
    let called = 0
    await form.onSubmit(async () => void called++)()
    expect(called).toBe(0)
    expect(form.errors.value.email).toBe('Enter a valid email address')
    expect(form.errors.value.password).toMatch(/at least 8/)

    form.setValues({ email: 'a@b.co', password: 'longenough' })
    await form.onSubmit(async () => void called++)()
    expect(called).toBe(1)
    expect(form.errors.value.email).toBeUndefined()
  })

  it('turns failures into a form error and always clears the busy flag', async () => {
    const form = make()
    form.setValues({ email: 'a@b.co', password: 'longenough' })
    await form.onSubmit(async () => {
      throw new ApiError('email_taken', 'x')
    })()
    expect(form.formError.value).toMatch(/already exists/)
    expect(form.submitting.value).toBe(false)
  })

  it('lets a handler claim an error for a field', async () => {
    const form = make()
    form.setValues({ email: 'a@b.co', password: 'longenough' })
    await form.onSubmit(
      async () => {
        throw new ApiError('email_taken', 'x')
      },
      (e) => {
        if (e instanceof ApiError && e.code === 'email_taken') {
          form.setFieldError('email', 'taken')
          return true
        }
        return false
      },
    )()
    expect(form.errors.value.email).toBe('taken')
    expect(form.formError.value).toBe('')
  })

  it('ignores a second submit while one is running', async () => {
    const form = make()
    form.setValues({ email: 'a@b.co', password: 'longenough' })
    let calls = 0
    const slow = async () => {
      calls++
      await new Promise((r) => setTimeout(r, 10))
    }
    await Promise.all([form.onSubmit(slow)(), form.onSubmit(slow)()])
    expect(calls).toBe(1)
  })
})
