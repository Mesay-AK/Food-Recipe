import { describe, expect, it, vi } from 'vitest'
import { CheckoutService, type CheckoutMemory, type PendingCheckout } from './checkoutService'
import type { PaymentGateway } from './ports'
import type { PurchaseStatus } from '@/domain/recipe'

function setup(statuses: PurchaseStatus[]) {
  let saved: PendingCheckout | null = null
  const memory: CheckoutMemory = { save: (c) => (saved = c), load: () => saved, clear: () => (saved = null) }
  const queue = [...statuses]
  const payments: PaymentGateway = {
    start: vi.fn(async () => ({ checkoutUrl: 'https://chapa.test/pay/1', txRef: 'bp-1' })),
    verify: vi.fn(async () => queue.shift() ?? 'pending'),
  }
  const redirect = vi.fn()
  const sleep = vi.fn(async () => undefined)
  return { service: new CheckoutService(payments, memory, { redirect, sleep }), payments, redirect, sleep, memory: () => saved }
}

describe('CheckoutService', () => {
  it('remembers the purchase, then sends the buyer to the provider', async () => {
    const { service, redirect, memory } = setup([])
    await service.buy('7')
    expect(memory()).toEqual({ txRef: 'bp-1', recipeId: '7' })
    expect(redirect).toHaveBeenCalledWith('https://chapa.test/pay/1')
  })

  it('does not redirect when starting fails', async () => {
    const { service, payments, redirect } = setup([])
    vi.mocked(payments.start).mockRejectedValueOnce(new Error('409'))
    await expect(service.buy('7')).rejects.toThrow('409')
    expect(redirect).not.toHaveBeenCalled()
  })

  it('confirms immediately when the purchase is already settled, and forgets it', async () => {
    const { service, sleep, memory } = setup(['success'])
    await service.buy('7')
    expect(await service.confirm('bp-1')).toBe('success')
    expect(sleep).not.toHaveBeenCalled()
    expect(memory()).toBeNull()
  })

  it('keeps asking while the provider says pending', async () => {
    const { service, payments, sleep } = setup(['pending', 'pending', 'success'])
    expect(await service.confirm('bp-1')).toBe('success')
    expect(payments.verify).toHaveBeenCalledTimes(3)
    expect(sleep).toHaveBeenCalledTimes(2)
  })

  it('gives up after a few attempts and keeps the purchase so the buyer can retry', async () => {
    const { service, payments, memory } = setup([])
    await service.buy('7')
    expect(await service.confirm('bp-1')).toBe('pending')
    expect(payments.verify).toHaveBeenCalledTimes(5)
    expect(memory()).not.toBeNull()
  })

  it('reports failures', async () => {
    const { service } = setup(['failed'])
    expect(await service.confirm('bp-1')).toBe('failed')
  })

  it('prefers the provider reference when returning, falling back to what it remembered', async () => {
    const { service } = setup([])
    await service.buy('7')
    expect(service.returning()).toEqual({ txRef: 'bp-1', recipeId: '7' })
    expect(service.returning('bp-1')).toEqual({ txRef: 'bp-1', recipeId: '7' })
    expect(service.returning('bp-other')).toEqual({ txRef: 'bp-other', recipeId: '' })
  })
})
