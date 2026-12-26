// Every URL in the app, in one place (auto-imported). Pages and links use these instead of
// string literals, so renaming a route is a one-line change and a typo cannot create a dead link.
export const paths = {
  home: '/',
  browse: '/recipes',
  recipe: (id: string | number) => `/recipes/${id}`,
  edit: (id: string | number) => `/recipes/${id}/edit`,
  manage: (id: string | number) => `/recipes/${id}/manage`,
  category: (slug: string) => `/categories/${slug}`,
  creator: (id: string) => `/creators/${id}`,
  submit: '/submit',
  library: '/library',
  paymentReturn: '/payment/return',
  login: '/login',
  register: '/register',
  forgotPassword: '/forgot-password',
  resetPassword: '/reset-password',
  howItWorks: '/how-it-works',
  about: '/about',
  faq: '/faq',
  terms: '/terms',
  privacy: '/privacy',
} as const
