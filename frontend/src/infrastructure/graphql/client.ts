import { cacheExchange, createClient, fetchExchange, type Client } from '@urql/vue'
import { mockExchange } from './mockExchange'

export interface GraphqlClientOptions {
  useMocks: boolean
  /** Same-origin by default: Vite (dev) and nginx (prod) both proxy it to Hasura. */
  url?: string
  /** Called per request; returns the access token or null for anonymous. */
  getToken?: () => string | null
}

export function createGraphqlClient(options: GraphqlClientOptions): Client {
  return createClient({
    url: options.url ?? '/v1/graphql',
    exchanges: options.useMocks ? [mockExchange()] : [cacheExchange, fetchExchange],
    fetchOptions: () => {
      const token = options.getToken?.()
      return token ? { headers: { Authorization: `Bearer ${token}` } } : {}
    },
  })
}
