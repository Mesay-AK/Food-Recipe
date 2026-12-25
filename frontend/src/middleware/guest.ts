// Sign-in and sign-up are for people who are not signed in.
export default defineNuxtRouteMiddleware(async (to) => {
  if (import.meta.server) return
  const { session } = useContainer()
  await session.ready
  return accessRedirect('guest', session.current !== null, to.fullPath) ?? undefined
})
