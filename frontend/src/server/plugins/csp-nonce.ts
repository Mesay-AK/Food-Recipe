import { addNonce } from '../utils/securityHeaders'

// Gives the page's own inline scripts the nonce that the Content-Security-Policy header allows.
export default defineNitroPlugin((nitroApp) => {
  nitroApp.hooks.hook('render:html', (html, { event }) => {
    const nonce = event.context.cspNonce as string | undefined
    if (!nonce) return
    const apply = (parts: string[]) => parts.map((p) => addNonce(p, nonce))
    html.head = apply(html.head)
    html.bodyPrepend = apply(html.bodyPrepend)
    html.body = apply(html.body)
    html.bodyAppend = apply(html.bodyAppend)
  })
})
