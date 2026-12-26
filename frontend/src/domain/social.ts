import type { Rule } from './rules'

export const COMMENT_MAX = 2000

export interface Comment {
  id: string
  body: string
  /** ISO timestamp. */
  createdAt: string
  authorId: string
  authorName: string
}

/** Everything the signed-in reader's relationship to one recipe consists of. */
export interface RecipeSocial {
  likeCount: number
  commentCount: number
  liked: boolean
  bookmarked: boolean
  /** The reader's own 1-5 rating, or null. */
  myRating: number | null
}

export const noSocial = (): RecipeSocial => ({ likeCount: 0, commentCount: 0, liked: false, bookmarked: false, myRating: null })

export function validateComment(body: string): Rule {
  const b = body.trim()
  if (!b) return 'Write something first'
  return [...b].length <= COMMENT_MAX ? null : `Comment is too long (max ${COMMENT_MAX} characters)`
}

export const isStars = (n: number) => Number.isInteger(n) && n >= 1 && n <= 5

/** "just now", "5 minutes ago", "3 days ago", then a date. */
export function timeAgo(iso: string, now: number = Date.now()): string {
  const seconds = Math.max(0, Math.round((now - new Date(iso).getTime()) / 1000))
  if (seconds < 60) return 'just now'
  const minutes = Math.floor(seconds / 60)
  if (minutes < 60) return `${minutes} ${minutes === 1 ? 'minute' : 'minutes'} ago`
  const hours = Math.floor(minutes / 60)
  if (hours < 24) return `${hours} ${hours === 1 ? 'hour' : 'hours'} ago`
  const days = Math.floor(hours / 24)
  if (days < 30) return `${days} ${days === 1 ? 'day' : 'days'} ago`
  return new Date(iso).toLocaleDateString('en', { year: 'numeric', month: 'short', day: 'numeric' })
}
