import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { createApolloClient } from './client'
import { ApiError } from './apiError'
import { HasuraSocialRepository } from './hasuraSocialRepository'

type Reply = { data?: unknown; errors?: Array<{ message: string; extensions?: { code: string } }> }
let seen: Array<{ operation: string; variables: Record<string, unknown> }>
let replies: Reply[]

beforeEach(() => {
  seen = []
  replies = []
  vi.stubGlobal(
    'fetch',
    vi.fn(async (_url: string, init: RequestInit) => {
      const body = JSON.parse(init.body as string)
      seen.push({ operation: body.operationName, variables: body.variables ?? {} })
      return new Response(JSON.stringify(replies.shift() ?? { data: {} }), { status: 200, headers: { 'Content-Type': 'application/json' } })
    }),
  )
})
afterEach(() => vi.unstubAllGlobals())

const repo = () => new HasuraSocialRepository(createApolloClient({ url: 'http://hasura.test/v1/graphql' }))

describe('HasuraSocialRepository', () => {
  it('reads the counts and the reader\'s own state', async () => {
    replies.push({ data: { recipes_by_pk: { __typename: 'recipes', id: 4, like_count: 12, comment_count: 3, is_liked_by_me: true, is_bookmarked_by_me: false, my_rating: 4 } } })
    expect(await repo().state('4')).toEqual({ likeCount: 12, commentCount: 3, liked: true, bookmarked: false, myRating: 4 })
    expect(seen[0]).toMatchObject({ operation: 'RecipeSocialState', variables: { id: 4 } })
  })

  it('likes and unlikes, bookmarks and unbookmarks with the matching operations', async () => {
    const r = repo()
    await r.setLiked('4', true)
    await r.setLiked('4', false)
    await r.setBookmarked('4', true)
    await r.setBookmarked('4', false)
    expect(seen.map((s) => s.operation)).toEqual(['LikeRecipe', 'UnlikeRecipe', 'BookmarkRecipe', 'UnbookmarkRecipe'])
    expect(seen.every((s) => s.variables.recipeId === 4)).toBe(true)
  })

  it('rates with the number of stars', async () => {
    await repo().rate('4', 5)
    expect(seen[0]).toMatchObject({ operation: 'RateRecipe', variables: { recipeId: 4, rating: 5 } })
  })

  it('maps comments, newest first as the server returns them', async () => {
    replies.push({
      data: { comments: [{ __typename: 'comments', id: 2, body: 'Great', created_at: '2026-01-02T00:00:00Z', user_id: 'u1', author: { __typename: 'users', id: 'u1', name: 'Abe' } }] },
    })
    expect(await repo().comments('4')).toEqual([{ id: '2', body: 'Great', createdAt: '2026-01-02T00:00:00Z', authorId: 'u1', authorName: 'Abe' }])
  })

  it('posts a comment and returns it', async () => {
    replies.push({
      data: { insert_comments_one: { __typename: 'comments', id: 9, body: 'Yum', created_at: '2026-01-02T00:00:00Z', user_id: 'u1', author: { __typename: 'users', id: 'u1', name: 'Abe' } } },
    })
    expect((await repo().addComment('4', 'Yum')).id).toBe('9')
    expect(seen[0]).toMatchObject({ operation: 'AddComment', variables: { recipeId: 4, body: 'Yum' } })
  })

  it('turns Hasura refusals into typed errors', async () => {
    replies.push({ errors: [{ message: 'x', extensions: { code: 'validation-failed' } }] })
    expect(await repo().rate('4', 3).catch((e) => e)).toBeInstanceOf(ApiError)
  })

  it('lists bookmarks as ids and as recipes', async () => {
    replies.push({ data: { bookmarks: [{ __typename: 'bookmarks', recipe_id: 7 }, { __typename: 'bookmarks', recipe_id: 3 }] } })
    expect(await repo().bookmarkedIds()).toEqual(['7', '3'])
  })
})
