import type { ApolloClient } from '@apollo/client/core'
import type { PaymentGateway, StartedPayment } from '@/application/ports'
import type { PurchaseStatus } from '@/domain/recipe'
import { InitiatePaymentDocument, VerifyPaymentDocument } from '@/gql/graphql'
import { run } from './apiError'

export class ActionsPaymentGateway implements PaymentGateway {
  constructor(private readonly client: ApolloClient<unknown>) {}

  async start(recipeId: string): Promise<StartedPayment> {
    const { data } = await run(() =>
      this.client.mutate({ mutation: InitiatePaymentDocument, variables: { recipeId: Number(recipeId) } }),
    )
    const started = data?.initiate_payment
    if (!started) throw new Error('the server did not start the payment')
    return { checkoutUrl: started.checkout_url, txRef: started.tx_ref }
  }

  async verify(txRef: string): Promise<PurchaseStatus> {
    const { data } = await run(() => this.client.mutate({ mutation: VerifyPaymentDocument, variables: { txRef } }))
    return (data?.verify_payment?.status ?? 'pending') as PurchaseStatus
  }
}
