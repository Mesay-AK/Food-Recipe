import type { PurchaseStatus } from '@/domain/recipe'
import type { PaymentGateway } from './ports'

export interface PendingCheckout {
  txRef: string
  recipeId: string
}

/** Where the in-flight checkout is remembered while the buyer is away at the provider. */
export interface CheckoutMemory {
  save(checkout: PendingCheckout): void
  load(): PendingCheckout | null
  clear(): void
}

export interface CheckoutServiceOptions {
  /** Navigates the browser to the provider's page. Injected so it can be tested. */
  redirect?: (url: string) => void
  sleep?: (ms: number) => Promise<void>
}

const POLL_ATTEMPTS = 5
const POLL_INTERVAL_MS = 2000

/** Buying a premium recipe: start, hand off to the provider, then confirm on return. */
export class CheckoutService {
  private readonly redirect: (url: string) => void
  private readonly sleep: (ms: number) => Promise<void>

  constructor(
    private readonly payments: PaymentGateway,
    private readonly memory: CheckoutMemory,
    options: CheckoutServiceOptions = {},
  ) {
    this.redirect = options.redirect ?? ((url) => window.location.assign(url))
    this.sleep = options.sleep ?? ((ms) => new Promise((r) => setTimeout(r, ms)))
  }

  /** Starts the purchase and sends the buyer to the provider. */
  async buy(recipeId: string): Promise<void> {
    const { checkoutUrl, txRef } = await this.payments.start(recipeId)
    this.memory.save({ txRef, recipeId })
    this.redirect(checkoutUrl)
  }

  /** The purchase the buyer is returning from, if known. The provider's own reference wins. */
  returning(providerRef?: string | null): PendingCheckout | null {
    const saved = this.memory.load()
    if (providerRef) return { txRef: providerRef, recipeId: saved?.txRef === providerRef ? saved.recipeId : '' }
    return saved
  }

  /**
   * Asks the server to confirm the purchase, retrying while the provider still says
   * "pending" (the buyer can land here a moment before the payment settles).
   */
  async confirm(txRef: string): Promise<PurchaseStatus> {
    let status: PurchaseStatus = 'pending'
    for (let attempt = 0; attempt < POLL_ATTEMPTS; attempt++) {
      status = await this.payments.verify(txRef)
      if (status !== 'pending') break
      if (attempt < POLL_ATTEMPTS - 1) await this.sleep(POLL_INTERVAL_MS)
    }
    if (status !== 'pending') this.memory.clear()
    return status
  }
}
