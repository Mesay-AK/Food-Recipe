import { createRouter, createWebHistory, type RouterHistory } from 'vue-router'
import type { SessionManager } from '@/application/sessionManager'

declare module 'vue-router' {
  interface RouteMeta {
    title?: string
    /** Redirects to sign-in (and back afterwards) when signed out. */
    requiresAuth?: boolean
    /** Redirects home when already signed in (sign-in and sign-up pages). */
    guestOnly?: boolean
  }
}

export function createAppRouter(
  session: Pick<SessionManager, 'ready' | 'current'>,
  history: RouterHistory = createWebHistory(),
) {
  const router = createRouter({
    history,
    routes: [
      { path: '/', name: 'home', component: () => import('@/views/LandingView.vue') },
      { path: '/recipes', name: 'browse', component: () => import('@/views/BrowseView.vue'), meta: { title: 'Browse recipes' } },
      { path: '/recipes/:id', name: 'recipe', component: () => import('@/views/RecipeDetailView.vue'), props: true },
      { path: '/recipes/:id/manage', name: 'manage-recipe', component: () => import('@/views/ManageRecipeView.vue'), props: true, meta: { requiresAuth: true, title: 'Manage recipe' } },
      { path: '/submit', name: 'submit', component: () => import('@/views/SubmitRecipeView.vue'), meta: { requiresAuth: true, title: 'Share a recipe' } },
      { path: '/library', name: 'library', component: () => import('@/views/LibraryView.vue'), meta: { requiresAuth: true, title: 'Your library' } },
      { path: '/payment/return', name: 'payment-return', component: () => import('@/views/PaymentReturnView.vue'), meta: { requiresAuth: true, title: 'Payment' } },
      { path: '/login', name: 'login', component: () => import('@/views/LoginView.vue'), meta: { guestOnly: true, title: 'Sign in' } },
      { path: '/register', name: 'register', component: () => import('@/views/RegisterView.vue'), meta: { guestOnly: true, title: 'Create account' } },
      { path: '/forgot-password', name: 'forgot-password', component: () => import('@/views/ForgotPasswordView.vue'), meta: { title: 'Reset password' } },
      // The link in the password-reset email points here (see the backend mailer).
      { path: '/reset-password', name: 'reset-password', component: () => import('@/views/ResetPasswordView.vue'), meta: { title: 'New password' } },
      { path: '/how-it-works', name: 'how-it-works', component: () => import('@/views/HowItWorksView.vue'), meta: { title: 'How it works' } },
      { path: '/about', name: 'about', component: () => import('@/views/AboutView.vue'), meta: { title: 'About' } },
      { path: '/faq', name: 'faq', component: () => import('@/views/FaqView.vue'), meta: { title: 'FAQ' } },
      { path: '/terms', name: 'terms', component: () => import('@/views/TermsView.vue'), meta: { title: 'Terms of use' } },
      { path: '/privacy', name: 'privacy', component: () => import('@/views/PrivacyView.vue'), meta: { title: 'Privacy policy' } },
      { path: '/:pathMatch(.*)*', name: 'not-found', component: () => import('@/views/NotFoundView.vue'), meta: { title: 'Not found' } },
    ],
    scrollBehavior: (_to, _from, saved) => saved ?? { top: 0 },
  })

  router.beforeEach(async (to) => {
    if (!to.meta.requiresAuth && !to.meta.guestOnly) return true
    await session.ready // the first navigation waits for "am I signed in?"
    const signedIn = session.current !== null
    if (to.meta.requiresAuth && !signedIn) return { name: 'login', query: { redirect: to.fullPath } }
    if (to.meta.guestOnly && signedIn) return { name: 'home' }
    return true
  })

  router.afterEach((to) => {
    const title = to.meta.title
    document.title = title ? `${title} · Beautiful Plate` : 'Beautiful Plate'
  })

  return router
}
