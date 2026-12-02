import type { Client } from '@urql/vue'
import type { InjectionKey } from 'vue'
import { CheckoutService } from '@/application/checkoutService'
import { PublishingService } from '@/application/publishingService'
import { RecipeService } from '@/application/recipeService'
import type { AuthGateway } from '@/application/ports'
import { SessionManager } from '@/application/sessionManager'
import { HttpAuthGateway } from '@/infrastructure/auth/httpAuthGateway'
import { createGraphqlClient } from '@/infrastructure/graphql/client'
import { HasuraRecipeRepository } from '@/infrastructure/graphql/hasuraRecipeRepository'
import { ApiClient } from '@/infrastructure/http/apiClient'
import { HttpPaymentGateway } from '@/infrastructure/http/httpPaymentGateway'
import { HttpRecipePublisher } from '@/infrastructure/http/httpRecipePublisher'
import { sessionCheckoutMemory } from '@/infrastructure/storage/sessionCheckoutMemory'

/** Everything the UI is allowed to reach. Built once, at startup, from the environment. */
export interface Container {
  graphql: Client
  /** Signed-out flows (forgot/reset password). Signed-in state goes through `session`. */
  auth: AuthGateway
  session: SessionManager
  recipes: RecipeService
  publishing: PublishingService
  checkout: CheckoutService
}

export const containerKey: InjectionKey<Container> = Symbol('container')

export function buildContainer(env: ImportMetaEnv = import.meta.env): Container {
  // The API client needs the session (for tokens) and the session needs the API client
  // (to talk to /auth). The callbacks only run later, after `session` exists, which
  // breaks the cycle.
  const http: ApiClient = new ApiClient({
    getToken: (): string | null => session.accessToken,
    refresh: () => session.refresh(),
  })
  const auth: AuthGateway = new HttpAuthGateway(http)
  const session: SessionManager = new SessionManager(auth)

  const graphql = createGraphqlClient({
    useMocks: env.VITE_USE_MOCKS !== 'false',
    url: env.VITE_GRAPHQL_URL,
    getToken: () => session.accessToken,
  })

  return {
    graphql,
    auth,
    session,
    recipes: new RecipeService(new HasuraRecipeRepository(graphql)),
    publishing: new PublishingService(new HttpRecipePublisher(http)),
    checkout: new CheckoutService(new HttpPaymentGateway(http), sessionCheckoutMemory),
  }
}
