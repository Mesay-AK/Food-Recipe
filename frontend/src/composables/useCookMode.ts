/** Shared so the layout can hide the navbar while cook mode is on. */
export function useCookMode() {
  const active = useState('cook-mode', () => false)
  return { active, set: (value: boolean) => (active.value = value) }
}
