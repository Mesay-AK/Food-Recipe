/** One short message for the whole app ("Could not save your like"), shown by the layout and cleared after a few seconds. */
export function useNotice() {
  const message = useState<string>('notice', () => '')
  let timer: ReturnType<typeof setTimeout> | undefined
  function show(text: string) {
    message.value = text
    if (import.meta.client) {
      clearTimeout(timer)
      timer = setTimeout(() => (message.value = ''), 6000)
    }
  }
  return { message, show, clear: () => (message.value = '') }
}
