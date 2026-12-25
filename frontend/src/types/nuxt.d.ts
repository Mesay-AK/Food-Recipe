import type { Container } from '~/container/container'

declare module '#app' {
  interface NuxtApp {
    /** The application's object graph, built by plugins/container.ts. */
    $container: Container
  }
}

export {}
