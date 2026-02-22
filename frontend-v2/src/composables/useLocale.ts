import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { setLocale as setI18nLocale, getLocale as getI18nLocale } from '../i18n'
import { zhCN, enUS, type NLocale } from 'naive-ui'

export function useLocale() {
  const { locale, t } = useI18n()

  const currentLocale = computed(() => locale.value)

  const naiveLocale = computed<NLocale>(() => {
    return locale.value === 'zh-CN' ? zhCN : enUS
  })

  function setLocale(newLocale: string) {
    setI18nLocale(newLocale)
  }

  function getLocale() {
    return getI18nLocale()
  }

  return {
    locale: currentLocale,
    naiveLocale,
    setLocale,
    getLocale,
    t,
  }
}
