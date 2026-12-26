import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { ActionsAuthGateway } from './actionsAuthGateway'
import { ActionsPaymentGateway } from './actionsPaymentGateway'
import { ActionsRecipePublisher, toBase64 } from './actionsRecipePublisher'
import type { RecipeInput } from '@/domain/recipeDraft'
import { ApiError } from './apiError'
import { createApolloClient } from './client'
import { messageFor } from '~/utils/errors'

// A stand-in for Hasura: each reply is a function of the request, so tests can answer like
// Hasura does (data, or GraphQL errors with extensions.code).
type Reply = { data?: unknown; errors?: Array<{ message: string; extensions?: { code: string } }> }
type Seen = { operation: string; variables: Record<string, unknown>; authorization: string | null }

let seen: Seen[]
let replies: Array<(req: Seen) => Reply>

beforeEach(() => {
  seen = []
  replies = []
  vi.stubGlobal(
    'fetch',
    vi.fn(async (_url: string, init: RequestInit) => {
      const body = JSON.parse(init.body as string)
      const headers = new Headers(init.headers)
      const req: Seen = { operation: body.operationName, variables: body.variables ?? {}, authorization: headers.get('authorization') }
      seen.push(req)
      const reply = replies.shift()?.(req) ?? { data: {} }
      return new Response(JSON.stringify(reply), { status: 200, headers: { 'Content-Type': 'application/json' } })
    }),
  )
})
afterEach(() => vi.unstubAllGlobals())

const token = (claims: object) => {
  const b64 = (o: unknown) => btoa(JSON.stringify(o)).replace(/=+$/, '')
  return `${b64({ alg: 'HS256' })}.${b64(claims)}.sig`
}
const jwt = token({ name: 'Abe', email: 'a@b.co', exp: Math.floor(Date.now() / 1000) + 900, 'https://hasura.io/jwt/claims': { 'x-hasura-user-id': 'u1', 'x-hasura-account-role': 'user' } })

const client = (extra: Partial<Parameters<typeof createApolloClient>[0]> = {}) => createApolloClient({ url: 'http://hasura.test/v1/graphql', ...extra })

describe('createApolloClient', () => {
  it('sends the access token', async () => {
    replies.push(() => ({ data: { recipes: [] } }))
    const gw = new ActionsPaymentGateway(client({ getToken: () => 'tok' }))
    replies.push(() => ({ data: { verify_payment: { status: 'success' } } }))
    await gw.verify('bp-1')
    expect(seen.at(-1)?.authorization).toBe('Bearer tok')
  })

  it('sends no token for the calls that obtain one, even when a stale token exists', async () => {
    replies.push(() => ({ data: { login: { access_token: jwt } } }))
    const auth = new ActionsAuthGateway(client({ getToken: () => 'EXPIRED' }))
    await auth.login('a@b.co', 'longenough')
    expect(seen[0]?.authorization).toBeNull() // an expired token would make Hasura refuse the login itself
  })

  it('refreshes once when Hasura says the token expired, then repeats the request with the new one', async () => {
    let current = 'old'
    const refresh = vi.fn(async () => {
      current = 'new'
      return true
    })
    replies.push(() => ({ errors: [{ message: 'JWTExpired', extensions: { code: 'invalid-jwt' } }] }))
    replies.push(() => ({ data: { verify_payment: { status: 'success' } } }))
    const gw = new ActionsPaymentGateway(client({ getToken: () => current, refresh }))
    expect(await gw.verify('bp-1')).toBe('success')
    expect(refresh).toHaveBeenCalledTimes(1)
    expect(seen.map((s) => s.authorization)).toEqual(['Bearer old', 'Bearer new'])
  })

  it('gives up (without looping) when the refresh fails or the token is still rejected', async () => {
    const expired = () => ({ errors: [{ message: 'JWTExpired', extensions: { code: 'invalid-jwt' } }] })
    replies.push(expired, expired, expired)
    const refresh = vi.fn(async () => false)
    const gw = new ActionsPaymentGateway(client({ getToken: () => 'old', refresh }))
    await expect(gw.verify('bp-1')).rejects.toMatchObject({ code: 'unauthorized' })
    expect(refresh).toHaveBeenCalledTimes(1)
    expect(seen).toHaveLength(1)

    seen.length = 0
    replies.push(expired, expired, expired)
    const again = vi.fn(async () => true)
    await expect(new ActionsPaymentGateway(client({ getToken: () => 'old', refresh: again })).verify('bp-1')).rejects.toBeInstanceOf(ApiError)
    expect(again).toHaveBeenCalledTimes(1) // never more than one retry
    expect(seen).toHaveLength(2)
  })
})

describe('error translation', () => {
  it('turns our action errors into ApiError with the stable code', async () => {
    replies.push(() => ({ errors: [{ message: 'Invalid email or password', extensions: { code: 'invalid_credentials' } }] }))
    const err = await new ActionsAuthGateway(client()).login('a@b.co', 'wrong-password').catch((e) => e)
    expect(err).toBeInstanceOf(ApiError)
    expect(err).toMatchObject({ code: 'invalid_credentials', message: 'Invalid email or password' })
    expect(messageFor(err)).toMatch(/do not match/)
  })

  it("translates Hasura's own codes into ours", async () => {
    replies.push(() => ({ errors: [{ message: "field 'upload_recipe_image' not found in type: 'mutation_root'", extensions: { code: 'validation-failed' } }] }))
    const err = await new ActionsRecipePublisher(client()).deleteImage('1', '2').catch((e) => e)
    expect(err).toMatchObject({ code: 'forbidden' })
    expect(err.message).not.toContain('mutation_root') // Hasura's internals are not shown
  })

  it('lets network failures through as they are, so the UI can say "could not reach the server"', async () => {
    vi.stubGlobal('fetch', vi.fn(async () => Promise.reject(new TypeError('Failed to fetch'))))
    const err = await new ActionsAuthGateway(client()).login('a@b.co', 'x').catch((e) => e)
    expect(err).toBeInstanceOf(Error)
    expect(messageFor(err)).toMatch(/reach the server|went wrong/)
  })
})

describe('ActionsAuthGateway', () => {
  it('returns a session built from the access token', async () => {
    replies.push(() => ({ data: { login: { access_token: jwt } } }))
    const session = await new ActionsAuthGateway(client()).login('a@b.co', 'longenough')
    expect(session.user).toMatchObject({ id: 'u1', name: 'Abe', email: 'a@b.co', role: 'user' })
    expect(session.accessToken).toBe(jwt)
    expect(seen[0]).toMatchObject({ operation: 'Login', variables: { email: 'a@b.co', password: 'longenough' } })
  })

  it('calls the right action for refresh, logout and password reset', async () => {
    replies.push(() => ({ data: { refresh_token: { access_token: jwt } } }), () => ({ data: { logout: { message: 'ok' } } }), () => ({ data: { forgot_password: { message: 'ok' } } }), () => ({ data: { reset_password: { message: 'ok' } } }))
    const gw = new ActionsAuthGateway(client())
    await gw.refresh()
    await gw.logout()
    await gw.forgotPassword('a@b.co')
    await gw.resetPassword('tok', 'brand-new-password')
    expect(seen.map((s) => s.operation)).toEqual(['RefreshToken', 'Logout', 'ForgotPassword', 'ResetPassword'])
    expect(seen.every((s) => s.authorization === null)).toBe(true)
  })
})

describe('ActionsRecipePublisher', () => {
  const file = (name: string, bytes = 'IMG') => new File([bytes], name, { type: 'image/jpeg' })
  const input: RecipeInput = {
    title: 'Doro Wat',
    description: 'Spicy',
    categoryId: 10,
    prepMinutes: 30,
    cookMinutes: 90,
    servings: 6,
    difficulty: 'hard',
    price: null,
    tags: ['spicy'],
    ingredients: [
      { name: 'Onions', quantity: 6, unit: null, note: null },
      { name: 'Salt', quantity: null, unit: null, note: 'to taste' },
    ],
    steps: [{ instruction: 'Cook the onions', durationMinutes: 60 }],
  }

  it('creates the recipe, then uploads each photo in order', async () => {
    replies.push(
      () => ({ data: { insert_recipes_one: { id: 9, title: 'Doro Wat' } } }),
      () => ({ data: { upload_recipe_image: { id: 1, image_url: 'https://x/a.jpg', is_featured: true } } }),
      () => ({ data: { upload_recipe_image: { id: 2, image_url: 'https://x/b.jpg', is_featured: false } } }),
    )
    const out = await new ActionsRecipePublisher(client({ getToken: () => 'tok' })).create(input, [file('a.jpg'), file('b.jpg')])
    expect(out).toEqual({ id: '9', title: 'Doro Wat' })
    expect(seen.map((s) => s.operation)).toEqual(['CreateRecipe', 'UploadRecipeImage', 'UploadRecipeImage'])
    // One nested mutation creates the recipe with its lists; positions are 1-based.
    expect(seen[0]?.variables).toEqual({
      object: {
        title: 'Doro Wat',
        description: 'Spicy',
        category_id: 10,
        prep_minutes: 30,
        cook_minutes: 90,
        servings: 6,
        difficulty: 'hard',
        price: null,
        recipe_ingredients: {
          data: [
            { position: 1, name: 'Onions', quantity: 6, unit: null, note: null },
            { position: 2, name: 'Salt', quantity: null, unit: null, note: 'to taste' },
          ],
        },
        recipe_steps: { data: [{ position: 1, instruction: 'Cook the onions', duration_minutes: 60 }] },
        recipe_tags: { data: [{ tag: 'spicy' }] },
      },
    })
    expect(seen[1]?.variables).toMatchObject({ recipeId: 9, filename: 'a.jpg', content: btoa('IMG') })
  })

  it('undoes everything, files included, when a photo fails', async () => {
    replies.push(
      () => ({ data: { insert_recipes_one: { id: 9, title: 'T' } } }),
      () => ({ data: { upload_recipe_image: { id: 1, image_url: 'https://x/a.jpg', is_featured: true } } }),
      () => ({ errors: [{ message: 'only JPEG, PNG and WebP images are allowed', extensions: { code: 'invalid_image' } }] }),
    )
    const err = await new ActionsRecipePublisher(client()).create(input, [file('a.jpg'), file('b.gif')]).catch((e) => e)
    expect(err).toMatchObject({ code: 'invalid_image' })
    // the photo that was stored is deleted, then the recipe
    expect(seen.map((s) => s.operation).slice(3)).toEqual(['DeleteRecipeImage', 'DeleteRecipe'])
    expect(seen[3]?.variables).toEqual({ recipeId: 9, imageId: 1 })
    expect(seen[4]?.variables).toEqual({ id: 9 })
  })

  it('replaces fields and lists in one mutation', async () => {
    replies.push(() => ({ data: { update_recipes_by_pk: { id: 9 } } }))
    await new ActionsRecipePublisher(client()).update('9', input)
    expect(seen).toHaveLength(1)
    expect(seen[0]?.operation).toBe('UpdateRecipe')
    expect(seen[0]?.variables).toMatchObject({
      id: 9,
      set: { title: 'Doro Wat', category_id: 10 },
      ingredients: [{ recipe_id: 9, position: 1, name: 'Onions' }, { recipe_id: 9, position: 2, name: 'Salt' }],
      steps: [{ recipe_id: 9, position: 1, instruction: 'Cook the onions' }],
      tags: [{ recipe_id: 9, tag: 'spicy' }],
    })
  })

  it('deletes a recipe through the action and surfaces its refusal', async () => {
    replies.push(() => ({ errors: [{ message: 'this recipe has been bought, so it cannot be deleted', extensions: { code: 'invalid_input' } }] }))
    const err = await new ActionsRecipePublisher(client()).remove('9').catch((e) => e)
    expect(seen[0]).toMatchObject({ operation: 'RemoveRecipe', variables: { id: 9 } })
    expect(err).toMatchObject({ code: 'invalid_input', message: expect.stringContaining('bought') })
  })

  it('chooses a cover by marking the photo featured', async () => {
    replies.push(() => ({ data: { update_recipe_images_by_pk: { id: 5 } } }))
    await new ActionsRecipePublisher(client()).setFeaturedImage('9', '5')
    expect(seen[0]).toMatchObject({ operation: 'SetFeaturedImage', variables: { imageId: 5 } })
  })

  it('encodes large files as base64 without blowing the call stack', async () => {
    const big = new Uint8Array(3 * 1024 * 1024).fill(65) // "AAAA..."
    const encoded = await toBase64(new Blob([big]))
    expect(encoded.length).toBe(Math.ceil(big.length / 3) * 4)
    expect(atob(encoded.slice(0, 8))).toBe('AAAAAA')
  })
})

describe('ActionsPaymentGateway', () => {
  it('starts a payment and returns where to go and what to verify', async () => {
    replies.push(() => ({ data: { initiate_payment: { checkout_url: 'https://chapa.test/pay/bp-1', tx_ref: 'bp-1' } } }))
    expect(await new ActionsPaymentGateway(client()).start('7')).toEqual({ checkoutUrl: 'https://chapa.test/pay/bp-1', txRef: 'bp-1' })
    expect(seen[0]?.variables).toEqual({ recipeId: 7 })
  })

  it('surfaces business rules as codes', async () => {
    replies.push(() => ({ errors: [{ message: 'recipe already purchased', extensions: { code: 'already_purchased' } }] }))
    await expect(new ActionsPaymentGateway(client()).start('7')).rejects.toMatchObject({ code: 'already_purchased' })
  })
})
