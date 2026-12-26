import { noSocial, type RecipeSocial } from '@/domain/social'

/**
 * Likes, rating and comments of one recipe, for the detail page. The counts are public; the
 * reader's own state depends on who is signed in, so it is fetched in the browser. Changes show
 * at once and are put back (with a message) if the server refuses.
 */
export function useRecipeSocial(recipeId: MaybeRefOrGetter<string>) {
  const { social } = useContainer()
  const { user } = useSession()
  const requireSignIn = useRequireSignIn()
  const notice = useNotice()
  const bookmarks = useBookmarks()

  const mine = ref<RecipeSocial>(noSocial())
  const query = useQueryState(() => `social-${toValue(recipeId)}`, () => social.state(toValue(recipeId)), {
    server: false,
    watch: [() => toValue(recipeId), () => user.value?.id],
  })
  watch(
    () => query.data.value,
    (s) => s && (mine.value = { ...s }),
    { immediate: true },
  )

  const comments = useQueryState(() => `comments-${toValue(recipeId)}`, () => social.comments(toValue(recipeId)), {
    watch: [() => toValue(recipeId)],
  })

  /** Applies `change` at once, then `save`; on failure restores the previous state. */
  async function optimistic(change: (s: RecipeSocial) => RecipeSocial, save: () => Promise<void>) {
    if (!(await requireSignIn())) return
    const before = mine.value
    mine.value = change(before)
    try {
      await save()
    } catch (e) {
      mine.value = before
      notice.show(messageFor(e))
    }
  }

  const toggleLike = () =>
    optimistic(
      (s) => ({ ...s, liked: !s.liked, likeCount: Math.max(0, s.likeCount + (s.liked ? -1 : 1)) }),
      () => social.setLiked(toValue(recipeId), !mine.value.liked),
    )

  const rate = (stars: number) =>
    optimistic(
      (s) => ({ ...s, myRating: stars }),
      () => social.rate(toValue(recipeId), stars),
    )

  /** Posts a comment; throws so the form can show the problem next to the box. */
  async function addComment(body: string) {
    if (!(await requireSignIn())) return false
    const created = await social.addComment(toValue(recipeId), body)
    comments.data.value = [created, ...(comments.data.value ?? [])]
    mine.value = { ...mine.value, commentCount: mine.value.commentCount + 1 }
    return true
  }

  async function deleteComment(id: string) {
    const before = comments.data.value ?? []
    comments.data.value = before.filter((c) => c.id !== id)
    try {
      await social.deleteComment(id)
      mine.value = { ...mine.value, commentCount: Math.max(0, mine.value.commentCount - 1) }
    } catch (e) {
      comments.data.value = before
      notice.show(messageFor(e))
    }
  }

  return {
    state: mine,
    comments,
    toggleLike,
    rate,
    addComment,
    deleteComment,
    bookmarked: computed(() => bookmarks.isBookmarked(toValue(recipeId))),
  }
}
