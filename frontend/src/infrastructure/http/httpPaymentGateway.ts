import type { PaymentGateway, StartedPayment } from '@/application/ports'
import type { PurchaseStatus } from '@/domain/recipe'
import type { ApiClient } from './apiClient'

export class HttpPaymentGateway implements PaymentGateway {
  constructor(private readonly http: ApiClient) {}

  async start(recipeId: string): Promise<StartedPayment> {
    const res = await this.http.request<{ checkout_url: string; tx_ref: string }>('POST', '/payments', {
      json: { recipe_id: Number(recipeId) },
    })
    return { checkoutUrl: res.checkout_url, txRef: res.tx_ref }
  }

  async verify(txRef: string): Promise<PurchaseStatus> {
    const res = await this.http.request<{ status: PurchaseStatus }>('POST', `/payments/${encodeURIComponent(txRef)}/verify`)
    return res.status
  }
}
