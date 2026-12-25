import type { RouteLocationRaw } from 'vue-router'

/**
 * Who may open a page. `auth` pages need a signed-in user (others are sent to sign-in and
 * brought back afterwards); `guest` pages (sign-in, sign-up) are for people who are not.
 * Returns where to redirect, or null to allow.
 */
export function accessRedirect(rule: 'auth' | 'guest', signedIn: boolean, fullPath: string): RouteLocationRaw | null {
  if (rule === 'auth' && !signedIn) return { path: paths.login, query: { redirect: fullPath } }
  if (rule === 'guest' && signedIn) return { path: paths.home }
  return null
}
