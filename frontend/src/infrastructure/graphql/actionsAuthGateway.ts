import type { ApolloClient } from '@apollo/client/core'
import type { AuthGateway } from '@/application/ports'
import {
  ForgotPasswordDocument,
  LoginDocument,
  LogoutDocument,
  RefreshTokenDocument,
  RegisterDocument,
  ResetPasswordDocument,
} from '@/gql/graphql'
import { sessionFromAccessToken } from '@/infrastructure/auth/jwt'
import type { Session } from '@/domain/user'
import { anonymous } from './client'
import { run } from './apiError'

/**
 * AuthGateway over Hasura actions. Every call is sent without an Authorization header
 * (`anonymous`): these are the calls that obtain a token, and an expired one would make
 * Hasura refuse them. The refresh token travels only as an HttpOnly cookie that Hasura
 * forwards from, and to, the Go service.
 */
export class ActionsAuthGateway implements AuthGateway {
  constructor(private readonly client: ApolloClient<unknown>) {}

  async register(input: { name: string; email: string; password: string }): Promise<void> {
    await run(() => this.client.mutate({ mutation: RegisterDocument, variables: input, ...anonymous }))
  }

  async login(email: string, password: string): Promise<Session> {
    const { data } = await run(() => this.client.mutate({ mutation: LoginDocument, variables: { email, password }, ...anonymous }))
    return sessionFromAccessToken(required(data?.login?.access_token))
  }

  async refresh(): Promise<Session> {
    const { data } = await run(() => this.client.mutate({ mutation: RefreshTokenDocument, ...anonymous }))
    return sessionFromAccessToken(required(data?.refresh_token?.access_token))
  }

  async logout(): Promise<void> {
    await run(() => this.client.mutate({ mutation: LogoutDocument, ...anonymous }))
  }

  async forgotPassword(email: string): Promise<void> {
    await run(() => this.client.mutate({ mutation: ForgotPasswordDocument, variables: { email }, ...anonymous }))
  }

  async resetPassword(token: string, password: string): Promise<void> {
    await run(() => this.client.mutate({ mutation: ResetPasswordDocument, variables: { token, password }, ...anonymous }))
  }
}

function required(token: string | undefined): string {
  if (!token) throw new Error('the server did not return an access token')
  return token
}
