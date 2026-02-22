import { createI18n } from 'vue-i18n'
import zhCN from './zh-CN'
import enUS from './en-US'

const LOCALE_KEY = 'bdr-locale'

function getStoredLocale(): string {
  try {
    return localStorage.getItem(LOCALE_KEY) || 'zh-CN'
  } catch {
    return 'zh-CN'
  }
}

export const i18n = createI18n({
  legacy: false,
  locale: getStoredLocale(),
  fallbackLocale: 'zh-CN',
  messages: {
    'zh-CN': zhCN,
    'en-US': enUS,
  },
})

export function setLocale(locale: string) {
  i18n.global.locale.value = locale as 'zh-CN' | 'en-US'
  try {
    localStorage.setItem(LOCALE_KEY, locale)
  } catch {}
}

export function getLocale(): string {
  return i18n.global.locale.value
}
