import { safeLocalGet, safeLocalSet } from './utils/storage.js'

export const SUPPORTED_LOCALES = ['en', 'ru', 'ro']

const localeLoaders = {
  ru: () => import('./locales/ru.json'),
  ro: () => import('./locales/ro.json')
}

const loadedLocales = new Set(['en'])
const pendingLoads = new Map()
let i18nInstance = null
let activeSwitchToken = 0

export function registerI18n(instance) {
  i18nInstance = instance
}

function resolveLocale(lang) {
  return SUPPORTED_LOCALES.includes(lang) ? lang : 'en'
}

export function detectInitialLocale() {
  const browserLang = typeof navigator !== 'undefined' && navigator.language
    ? navigator.language.split('-')[0]
    : 'en'
  return resolveLocale(safeLocalGet('userLanguage') || browserLang)
}

const initialLocale = detectInitialLocale()

export async function loadLocaleMessages(lang) {
  const target = resolveLocale(lang)
  if (loadedLocales.has(target)) return target
  if (!pendingLoads.has(target)) {
    const loader = localeLoaders[target]
    const promise = loader()
      .then((mod) => {
        if (i18nInstance) {
          i18nInstance.global.setLocaleMessage(target, mod.default || mod)
        }
        loadedLocales.add(target)
        return target
      })
      .finally(() => {
        pendingLoads.delete(target)
      })
    pendingLoads.set(target, promise)
  }
  return pendingLoads.get(target)
}

export async function setLocale(lang, { persist = true } = {}) {
  const target = resolveLocale(lang)
  const token = ++activeSwitchToken
  try {
    await loadLocaleMessages(target)
  } catch {
    return i18nInstance ? i18nInstance.global.locale.value : target
  }
  if (token !== activeSwitchToken) {
    return i18nInstance ? i18nInstance.global.locale.value : target
  }
  if (i18nInstance) {
    i18nInstance.global.locale.value = target
  }
  if (typeof document !== 'undefined') {
    document.documentElement.lang = target
    const titles = {
      en: 'QuizTime! — Game Studio',
      ru: 'QuizTime! — Студия игр',
      ro: 'QuizTime! — Studiou de jocuri'
    }
    document.title = titles[target] || titles.en
  }
  if (persist) {
    safeLocalSet('userLanguage', target)
  }
  return target
}

export async function initLocale() {
  return setLocale(initialLocale, { persist: false })
}
