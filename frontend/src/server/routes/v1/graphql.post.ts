// The browser talks to its own origin only (no CORS, and the refresh-token cookie that Hasura
// sets is first-party). This forwards GraphQL requests, including cookies in both directions,
// to Hasura. The target is runtime config: set NUXT_HASURA_URL.
export default defineEventHandler((event) => {
  const { hasuraUrl } = useRuntimeConfig(event)
  return proxyRequest(event, `${hasuraUrl}/v1/graphql`)
})
