import { inject } from 'vue'
import { containerKey, type Container } from '@/app/container'

export function useContainer(): Container {
  const container = inject(containerKey)
  if (!container) throw new Error('container not provided; install it in main.ts')
  return container
}
