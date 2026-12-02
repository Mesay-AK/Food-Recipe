import type { AuthGateway } from '@/application/ports'
import type { Session } from '@/domain/user'
import type { ApiClient } from '@/infrastructure/http/apiClient'
import { sessionFromAccessToken } from './jwt'

interface TokenResponse {
  access_token: string
}

export class HttpAuthGateway implements AuthGateway {
  constructor(private readonly http: ApiClient) {}

  register(input: { name: string; email: string; password: string }): Promise<void> {
    return this.http.request('POST', '/auth/register', { json: input, auth: false })
  }

  async login(email: string, password: string): Promise<Session> {
    const res = await this.http.request<TokenResponse>('POST', '/auth/login', { json: { email, password }, auth: false })
    return sessionFromAccessToken(res.access_token)
  }

  async refresh(): Promise<Session> {
    const res = await this.http.request<TokenResponse>('POST', '/auth/refresh', { auth: false })
    return sessionFromAccessToken(res.access_token)
  }

  logout(): Promise<void> {
    return this.http.request('POST', '/auth/logout', { auth: false })
  }

  forgotPassword(email: string): Promise<void> {
    return this.http.request('POST', '/auth/forgot-password', { json: { email }, auth: false })
  }

  resetPassword(token: string, password: string): Promise<void> {
    return this.http.request('POST', '/auth/reset-password', { json: { token, password }, auth: false })
  }
}
