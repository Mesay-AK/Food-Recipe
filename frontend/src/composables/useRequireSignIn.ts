/**
 * Likes, bookmarks, ratings and comments need an account. Returns a function that resolves to
 * true when someone is signed in; otherwise it sends them to sign-in (and back afterwards) and
 * resolves to false, so callers simply `if (!(await requireSignIn())) return`.
 */
export function useRequireSignIn() {
  const { isAuthenticated } = useSession()
  const route = useRoute()
  return async () => {
    if (isAuthenticated.value) return true
    await navigateTo(accessRedirect('auth', false, route.fullPath)!)
    return false
  }
}
