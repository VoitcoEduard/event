import { createI18n } from 'vue-i18n'
import en from './locales/en.json'
import { registerI18n, setLocale, initLocale, loadLocaleMessages, SUPPORTED_LOCALES } from './locale.js'

const i18n = createI18n({
  legacy: false,
  locale: 'en',
  fallbackLocale: 'en',
  messages: { en }
})

registerI18n(i18n)

export { setLocale, initLocale, loadLocaleMessages, SUPPORTED_LOCALES }
export default i18n
