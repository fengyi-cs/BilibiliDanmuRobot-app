import { ref, computed, watch } from 'vue'
import { darkTheme } from 'naive-ui'
import { lightThemeOverrides } from '../theme/light'
import { darkThemeOverrides } from '../theme/dark'

const THEME_STORAGE_KEY = 'theme-mode'

const storedTheme = localStorage.getItem(THEME_STORAGE_KEY)
const isDark = ref(storedTheme === 'dark')

watch(isDark, (newValue) => {
  localStorage.setItem(THEME_STORAGE_KEY, newValue ? 'dark' : 'light')
  document.documentElement.dataset.theme = newValue ? 'dark' : 'light'
})

document.documentElement.dataset.theme = isDark.value ? 'dark' : 'light'

export function useTheme() {
  const toggleTheme = () => {
    isDark.value = !isDark.value
  }

  const theme = computed(() => (isDark.value ? darkTheme : null))
  const themeOverrides = computed(() => (isDark.value ? darkThemeOverrides : lightThemeOverrides))

  return {
    isDark,
    toggleTheme,
    theme,
    themeOverrides
  }
}
