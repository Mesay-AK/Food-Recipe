import type { Container } from '~/container/container'

/** The application's object graph (see plugins/container.ts). */
export const useContainer = (): Container => useNuxtApp().$container
