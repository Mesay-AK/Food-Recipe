import { ApolloClient, ApolloLink, HttpLink, InMemoryCache, Observable, type FetchResult } from '@apollo/client/core'
import { setContext } from '@apollo/client/link/context'
import { onError } from '@apollo/client/link/error'
import { fromPromise } from '@apollo/client/link/utils'
import { mockLink } from './mockLink'

export interface GraphqlClientOptions {
  /** Hasura's GraphQL endpoint. Same-origin in the browser (/v1/graphql), absolute on the server. */
  url: string
  /** Answer queries from built-in sample recipes instead of the network. */
  useMocks?: boolean
  /** The current access token, or null when signed out. */
  getToken?: () => string | null
  /** Called once when Hasura rejects the token as expired; true means a new token is available. */
  refresh?: () => Promise<boolean>
  /** True while rendering on the server: no cache sharing, no polling. */
  ssr?: boolean
}

/** Operations that must never carry an Authorization header (see below). */
export const anonymous = { context: { anonymous: true } } as const

export function createApolloClient(options: GraphqlClientOptions): ApolloClient<unknown> {
  // An expired token makes Hasura reject even the calls that need none, so the operations
  // that obtain a token (login, refresh, ...) are marked `anonymous` and sent without one.
  const authLink = setContext((_, { headers, anonymous: skip }) => {
    const token = skip ? null : options.getToken?.()
    return { headers: { ...headers, ...(token ? { Authorization: `Bearer ${token}` } : {}) } }
  })

  // When the token has just expired, refresh it once and replay the request.
  const refreshLink = onError(({ graphQLErrors, operation, forward }) => {
    const expired = graphQLErrors?.some((e) => e.extensions?.code === 'invalid-jwt')
    if (!expired || !options.refresh || operation.getContext().refreshed) return undefined
    operation.setContext({ refreshed: true })
    const failed: FetchResult = { data: null, errors: graphQLErrors }
    return fromPromise(options.refresh().catch(() => false)).flatMap((ok) =>
      ok ? forward(operation) : new Observable<FetchResult>((o) => (o.next(failed), o.complete())),
    )
  })

  const links = [refreshLink, authLink, options.useMocks ? mockLink() : undefined, new HttpLink({ uri: options.url })]

  return new ApolloClient({
    link: ApolloLink.from(links.filter((l): l is ApolloLink => l !== undefined)),
    // The default cache adds __typename to every query. It must: fragments (`...RecipeSummaryFields`)
    // only match by __typename, and without it their fields silently disappear from results.
    cache: new InMemoryCache(),
    ssrMode: options.ssr ?? false,
    // Data here is per-user and changes under our feet (purchases, likes): always ask the server.
    defaultOptions: {
      query: { fetchPolicy: 'network-only', errorPolicy: 'none' },
      mutate: { errorPolicy: 'none' },
    },
  })
}
