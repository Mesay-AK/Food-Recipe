import type { ApolloClient } from '@apollo/client/core'
import { CheckoutService } from '@/application/checkoutService'
import type { AuthGateway } from '@/application/ports'
import { PublishingService } from '@/application/publishingService'
import { RecipeService } from '@/application/recipeService'
import { SocialService } from '@/application/socialService'
import { SessionManager } from '@/application/sessionManager'
import { ActionsAuthGateway } from '@/infrastructure/graphql/actionsAuthGateway'
import { ActionsPaymentGateway } from '@/infrastructure/graphql/actionsPaymentGateway'
import { ActionsRecipePublisher } from '@/infrastructure/graphql/actionsRecipePublisher'
import { createApolloClient } from '@/infrastructure/graphql/client'
import { HasuraRecipeRepository } from '@/infrastructure/graphql/hasuraRecipeRepository'
import { HasuraSocialRepository } from '@/infrastructure/graphql/hasuraSocialRepository'
import { sessionCheckoutMemory } from '@/infrastructure/storage/sessionCheckoutMemory'

/** Everything the UI is allowed to reach. Built by the Nuxt plugin, once per request on the server. */
export interface Container {
  apollo: ApolloClient<unknown>
  /** Signed-out flows (forgot/reset password). Signed-in state goes through `session`. */
  auth: AuthGateway
  session: SessionManager
  recipes: RecipeService
  publishing: PublishingService
  social: SocialService
  checkout: CheckoutService
}

export interface ContainerOptions {
  /** Hasura's GraphQL endpoint: `/v1/graphql` in the browser, absolute on the server. */
  graphqlUrl: string
  useMocks: boolean
  /** True while rendering on the server. */
  ssr: boolean
}

export function buildContainer(options: ContainerOptions): Container {
  // The GraphQL client needs the session (for the token and to refresh it) and the session
  // needs the GraphQL client (to talk to the account actions). The callbacks only run later,
  // after `session` exists, which breaks the cycle.
  const apollo: ApolloClient<unknown> = createApolloClient({
    url: options.graphqlUrl,
    useMocks: options.useMocks,
    ssr: options.ssr,
    getToken: (): string | null => session.accessToken,
    refresh: () => session.refresh(),
  })
  const auth: AuthGateway = new ActionsAuthGateway(apollo)
  const session: SessionManager = new SessionManager(auth)

  return {
    apollo,
    auth,
    session,
    recipes: new RecipeService(new HasuraRecipeRepository(apollo)),
    social: new SocialService(new HasuraSocialRepository(apollo)),
    publishing: new PublishingService(new ActionsRecipePublisher(apollo)),
    checkout: new CheckoutService(new ActionsPaymentGateway(apollo), sessionCheckoutMemory),
  }
}
