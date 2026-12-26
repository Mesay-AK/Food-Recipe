import { describe, expect, it, vi } from 'vitest'
import type { SocialRepository } from './ports'
import { SocialInputError, SocialService } from './socialService'

function service() {
  const repo = {
    rate: vi.fn(async () => undefined),
    addComment: vi.fn(async (_id: string, body: string) => ({ id: '1', body, createdAt: '', authorId: 'u', authorName: 'A' })),
  } as unknown as SocialRepository
  return { repo, svc: new SocialService(repo) }
}

describe('SocialService', () => {
  it('only accepts 1 to 5 whole stars', async () => {
    const { repo, svc } = service()
    for (const bad of [0, 6, 2.5]) await expect(svc.rate('1', bad)).rejects.toBeInstanceOf(SocialInputError)
    expect(repo.rate).not.toHaveBeenCalled()
    await svc.rate('1', 4)
    expect(repo.rate).toHaveBeenCalledWith('1', 4)
  })

  it('trims comments and refuses empty ones', async () => {
    const { repo, svc } = service()
    await expect(svc.addComment('1', '   ')).rejects.toBeInstanceOf(SocialInputError)
    await svc.addComment('1', '  Delicious  ')
    expect(repo.addComment).toHaveBeenCalledWith('1', 'Delicious')
  })
})
