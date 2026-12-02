import { ref } from 'vue'

/** Shared so App.vue can hide the navbar while the cook-mode view is active. */
const active = ref(false)

export function useCookMode() {
  return { active, set: (value: boolean) => (active.value = value) }
}
