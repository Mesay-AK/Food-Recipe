// Resume a signed-in session from the refresh cookie as soon as the page is in the browser.
// Pages that need a session wait for `session.ready` (see middleware/auth.ts); public pages
// do not wait for anything.
export default defineNuxtPlugin(() => {
  void useContainer().session.restore()
})
