/** An error response from the Go API, in its standard envelope. */
export class ApiError extends Error {
  constructor(
    readonly status: number,
    /** Stable machine-readable code, e.g. "email_taken". See backend/api/openapi.yaml. */
    readonly code: string,
    message: string,
    readonly requestId?: string,
  ) {
    super(message)
    this.name = 'ApiError'
  }

  get isUnauthorized() {
    return this.status === 401
  }
}

export interface ApiClientOptions {
  baseUrl?: string
  getToken: () => string | null
  /** Called once when a request is rejected with 401; resolves true if a new token is available. */
  refresh?: () => Promise<boolean>
  fetchImpl?: typeof fetch
}

export interface RequestOptions {
  json?: unknown
  form?: FormData
  /** Send the access token (default true). */
  auth?: boolean
}

/**
 * Thin fetch wrapper for the Go API: same-origin, cookies included (the refresh token),
 * bearer auth, one transparent retry after a token refresh, and errors normalised to
 * ApiError whatever the server (or a proxy in front of it) answered.
 */
export class ApiClient {
  private readonly baseUrl: string
  private readonly doFetch: typeof fetch

  constructor(private readonly options: ApiClientOptions) {
    this.baseUrl = options.baseUrl ?? '/api/v1'
    this.doFetch = options.fetchImpl ?? ((...args) => fetch(...args))
  }

  async request<T = void>(method: string, path: string, opts: RequestOptions = {}): Promise<T> {
    const useAuth = opts.auth !== false
    let response = await this.send(method, path, opts, useAuth)

    if (response.status === 401 && useAuth && this.options.refresh && (await this.options.refresh())) {
      response = await this.send(method, path, opts, useAuth)
    }
    if (!response.ok) throw await toApiError(response)
    if (response.status === 204) return undefined as T
    return (await response.json().catch(() => undefined)) as T
  }

  private send(method: string, path: string, opts: RequestOptions, useAuth: boolean): Promise<Response> {
    const headers: Record<string, string> = { Accept: 'application/json' }
    let body: BodyInit | undefined
    if (opts.form) body = opts.form // the browser sets the multipart boundary
    else if (opts.json !== undefined) {
      headers['Content-Type'] = 'application/json'
      body = JSON.stringify(opts.json)
    }
    const token = useAuth ? this.options.getToken() : null
    if (token) headers.Authorization = `Bearer ${token}`
    return this.doFetch(this.baseUrl + path, { method, headers, body, credentials: 'include' })
  }
}

async function toApiError(response: Response): Promise<ApiError> {
  try {
    const body = (await response.json()) as { error?: { code?: string; message?: string; request_id?: string } }
    if (body.error?.code) {
      return new ApiError(response.status, body.error.code, body.error.message ?? response.statusText, body.error.request_id)
    }
  } catch {
    // Not JSON (e.g. a gateway error page); fall through.
  }
  return new ApiError(response.status, response.status >= 500 ? 'internal_error' : 'unknown', response.statusText || 'Request failed')
}
