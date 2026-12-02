import type { CheckoutMemory, PendingCheckout } from '@/application/checkoutService'

const KEY = 'bp:checkout'

/** Remembers the in-flight checkout for this tab across the trip to the payment provider. */
export const sessionCheckoutMemory: CheckoutMemory = {
  save(checkout: PendingCheckout) {
    try {
      sessionStorage.setItem(KEY, JSON.stringify(checkout))
    } catch {
      // Without it the buyer can still return with the provider's own reference.
    }
  },
  load() {
    try {
      const raw = sessionStorage.getItem(KEY)
      const parsed = raw ? (JSON.parse(raw) as Partial<PendingCheckout>) : null
      return parsed?.txRef ? { txRef: parsed.txRef, recipeId: parsed.recipeId ?? '' } : null
    } catch {
      return null
    }
  },
  clear() {
    try {
      sessionStorage.removeItem(KEY)
    } catch {
      // nothing to do
    }
  },
}
