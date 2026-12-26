import { randomBytes } from 'node:crypto'
import { securityHeaders } from '../utils/securityHeaders'

export default defineEventHandler((event) => {
  // In development Vite injects inline scripts and a websocket that a strict policy would block.
  const nonce = import.meta.dev ? null : randomBytes(16).toString('base64')
  if (nonce) event.context.cspNonce = nonce
  setResponseHeaders(event, securityHeaders(nonce))
})
