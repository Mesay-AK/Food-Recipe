// Pages for signed-in users. They render in the browser only (see routeRules in nuxt.config.ts),
// because the session lives in the browser; the first navigation waits for "am I signed in?".
export default defineNuxtRouteMiddleware(async (to) => {
  if (import.meta.server) return
  const { session } = useContainer()
  await session.ready
  return accessRedirect('auth', session.current !== null, to.fullPath) ?? undefined
})
