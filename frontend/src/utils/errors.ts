import { ApiError } from '@/infrastructure/graphql/apiError'

/** Friendly wording for the backend's stable error codes. Anything else shows the server's message. */
const MESSAGES: Record<string, string> = {
  invalid_credentials: 'That email and password do not match.',
  too_many_requests: 'Too many attempts. Please wait a moment and try again.',
  email_taken: 'An account with this email already exists.',
  invalid_reset_token: 'This reset link is invalid or has expired. Request a new one.',
  invalid_refresh_token: 'Your session has ended. Please sign in again.',
  payload_too_large: 'That upload is too large.',
  forbidden: 'You do not have permission to do that.',
  unauthorized: 'Please sign in to continue.',
  not_for_sale: 'This recipe is not for sale.',
  own_recipe: 'You cannot buy your own recipe.',
  already_purchased: 'You already own this recipe.',
}

/** What to tell a person about a failure. Never shows server internals. */
export function messageFor(error: unknown): string {
  if (error instanceof ApiError) {
    if (error.code === 'internal_error' || error.code === 'unknown' || error.code === 'unexpected') {
      return 'Something went wrong on our side. Please try again.'
    }
    return MESSAGES[error.code] ?? error.message
  }
  if (error instanceof TypeError) return 'Could not reach the server. Check your connection.'
  return 'Something went wrong. Please try again.'
}
