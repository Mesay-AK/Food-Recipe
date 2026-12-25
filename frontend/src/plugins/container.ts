import { DefaultApolloClient } from '@vue/apollo-composable'
import { buildContainer } from '~/container/container'

// Runs once per request on the server (so no state is shared between visitors) and once in
// the browser. It builds the object graph and makes the Apollo client the default one for
// Vue Apollo's composables.
export default defineNuxtPlugin((nuxtApp) => {
  const config = useRuntimeConfig()
  const container = buildContainer({
    // The browser uses the same-origin proxy; the server talks to Hasura directly.
    graphqlUrl: import.meta.server ? `${config.hasuraUrl}/v1/graphql` : '/v1/graphql',
    // An env var "true" arrives as the boolean true (Nitro parses it), a config value as text.
    useMocks: String(config.public.useMocks) === 'true',
    ssr: Boolean(import.meta.server),
  })
  nuxtApp.vueApp.provide(DefaultApolloClient, container.apollo)
  return { provide: { container } }
})
