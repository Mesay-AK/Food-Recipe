// Input rules, mirroring the backend (see backend/api/openapi.yaml). The server is the
// authority and repeats every check; these exist so people get instant, specific
// feedback instead of a round trip.

export const NAME_MIN = 3
export const NAME_MAX = 50
export const PASSWORD_MIN = 8
export const PASSWORD_MAX_BYTES = 72 // bcrypt ignores everything beyond this
export const TITLE_MAX = 150
export const DESCRIPTION_MAX = 5000
export const MAX_IMAGES = 10
export const MAX_IMAGE_BYTES = 5 * 1024 * 1024
export const IMAGE_TYPES = ['image/jpeg', 'image/png', 'image/webp'] as const

/** Returns an error message, or null when the value is fine. */
export type Rule = string | null

export function validateName(name: string): Rule {
  const n = name.trim()
  return n.length >= NAME_MIN && n.length <= NAME_MAX ? null : `Name must be ${NAME_MIN}-${NAME_MAX} characters`
}

export function validateEmail(email: string): Rule {
  const e = email.trim()
  return e.length <= 254 && /^[^\s@]+@[^\s@]+\.[^\s@]+$/.test(e) ? null : 'Enter a valid email address'
}

export function validatePassword(password: string): Rule {
  if ([...password].length < PASSWORD_MIN) return `Password must be at least ${PASSWORD_MIN} characters`
  if (new TextEncoder().encode(password).length > PASSWORD_MAX_BYTES) return `Password is too long (max ${PASSWORD_MAX_BYTES} bytes)`
  return null
}

export function validateTitle(title: string): Rule {
  const t = title.trim()
  if (!t) return 'Give your recipe a title'
  return [...t].length <= TITLE_MAX ? null : `Title is too long (max ${TITLE_MAX} characters)`
}

export function validateDescription(description: string): Rule {
  return [...description.trim()].length <= DESCRIPTION_MAX ? null : `Description is too long (max ${DESCRIPTION_MAX} characters)`
}

export interface FileInfo {
  name: string
  type: string
  size: number
}

/** The server sniffs real content; this only catches the obvious mistakes early. */
export function validateImages(files: readonly FileInfo[]): Rule {
  if (files.length === 0) return 'Add at least one photo'
  if (files.length > MAX_IMAGES) return `At most ${MAX_IMAGES} photos`
  for (const f of files) {
    if (!(IMAGE_TYPES as readonly string[]).includes(f.type)) return `${f.name}: only JPEG, PNG and WebP photos are allowed`
    if (f.size > MAX_IMAGE_BYTES) return `${f.name}: larger than ${MAX_IMAGE_BYTES / 1024 / 1024} MB`
  }
  return null
}

/** Only same-site relative paths are acceptable post-login redirect targets. */
export function safeRedirect(target: unknown, fallback = '/'): string {
  return typeof target === 'string' && target.startsWith('/') && !target.startsWith('//') && !target.includes('\\')
    ? target
    : fallback
}
