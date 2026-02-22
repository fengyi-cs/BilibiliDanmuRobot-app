import { ref, computed } from 'vue'

const ONBOARDING_KEY = 'bdr_onboarding_completed'

// Global state so it's shared across components
const isCompleted = ref(localStorage.getItem(ONBOARDING_KEY) === 'true')

export function useOnboarding() {
  const showOnboarding = computed(() => !isCompleted.value)

  function startOnboarding() {
    isCompleted.value = false
    localStorage.setItem(ONBOARDING_KEY, 'false')
  }

  function skipOnboarding() {
    isCompleted.value = true
    localStorage.setItem(ONBOARDING_KEY, 'true')
  }

  function resetOnboarding() {
    startOnboarding()
  }

  return {
    showOnboarding,
    startOnboarding,
    skipOnboarding,
    resetOnboarding
  }
}
