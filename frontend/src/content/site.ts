export const SITE_NAME = 'Beautiful Plate'
export const TAGLINE = 'Recipes worth cooking.'

/** Shown on the About page when set (VITE_CONTACT_EMAIL). There is no contact form: nothing on the server would receive it. */
export const CONTACT_EMAIL: string | undefined = import.meta.env.VITE_CONTACT_EMAIL || undefined

/** Bump when the legal pages change. */
export const LEGAL_UPDATED = '2 December 2026'
