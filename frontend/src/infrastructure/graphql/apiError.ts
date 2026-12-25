import { ApolloError } from '@apollo/client/core'

/**
 * A failure reported by the backend, in a form the UI can branch on. `code` is stable: either
 * one of our own (invalid_credentials, email_taken, forbidden, invalid_image, ... see
 * docs/hasura.md) or one Hasura raised itself.
 */
export class ApiError extends Error {
  constructor(
    readonly code: string,
    message: string,
  ) {
    super(message)
    this.name = 'ApiError'
  }
}

// Hasura's own codes, translated to ours so the UI deals with one vocabulary.
const HASURA_CODES: Record<string, [code: string, message: string]> = {
  'invalid-jwt': ['unauthorized', 'Your session has expired. Please sign in again.'],
  'jwt-missing': ['unauthorized', 'You must be signed in.'],
  'access-denied': ['forbidden', 'You do not have permission to do that.'],
  'validation-failed': ['forbidden', 'You do not have permission to do that.'],
  'permission-error': ['forbidden', 'You do not have permission to do that.'],
  'constraint-violation': ['invalid_input', 'That change is not allowed.'],
  'data-exception': ['invalid_input', 'Some of that information is not valid.'],
}

/**
 * Turns whatever Apollo threw into an ApiError (a GraphQL error from Hasura or from one of
 * our actions). Network failures are returned as they are (a TypeError) so the UI can say
 * "could not reach the server"; anything else is returned untouched.
 */
export function toApiError(error: unknown): unknown {
  if (error instanceof ApiError) return error
  if (error instanceof ApolloError) {
    const first = error.graphQLErrors[0]
    if (first) {
      const code = typeof first.extensions?.code === 'string' ? first.extensions.code : 'unknown'
      const mapped = HASURA_CODES[code]
      return mapped ? new ApiError(mapped[0], mapped[1]) : new ApiError(code, first.message)
    }
    if (error.networkError) return error.networkError
  }
  return error
}

/** Runs an Apollo call, throwing ApiError instead of ApolloError. */
export async function run<T>(call: () => Promise<T>): Promise<T> {
  try {
    return await call()
  } catch (e) {
    throw toApiError(e)
  }
}
